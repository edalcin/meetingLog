package store

import (
	"database/sql"
	"embed"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/edalcin/meetinglog/internal/security"
	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schemaFS embed.FS

// Open opens the SQLite database at dbPath, applies required PRAGMAs, runs
// the embedded idempotent schema.sql, and performs any startup data migrations.
//
// The "file::memory:?cache=shared&mode=memory" URI is accepted for tests.
func Open(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("store.Open: %w", err)
	}

	// Single writer — prevents "database is locked" under WAL.
	db.SetMaxOpenConns(1)

	isMemory := strings.Contains(dbPath, ":memory:") || strings.Contains(dbPath, "mode=memory")
	if !isMemory {
		if _, err := db.Exec("PRAGMA journal_mode = WAL"); err != nil {
			// SQLITE_CORRUPT (11) at WAL pragma usually means the -wal/-shm
			// sidecar files are inconsistent with the main DB (e.g. the
			// container was killed mid-checkpoint). Delete them and retry once;
			// any unsynced WAL pages are lost but the checkpointed data is intact.
			db.Close()
			walRemoved := tryRemoveWALSidecars(dbPath)
			log.Printf("store.Open: WAL pragma failed (%v); sidecar removal attempted (removed=%v), retrying", err, walRemoved)

			db, err = sql.Open("sqlite", dbPath)
			if err != nil {
				return nil, fmt.Errorf("store.Open (retry): %w", err)
			}
			db.SetMaxOpenConns(1)
			if _, err := db.Exec("PRAGMA journal_mode = WAL"); err != nil {
				db.Close()
				return nil, fmt.Errorf("store.Open pragma journal_mode: %w (database may be permanently corrupted — restore from backup)", err)
			}
		}
		if _, err := db.Exec("PRAGMA synchronous = NORMAL"); err != nil {
			db.Close()
			return nil, fmt.Errorf("store.Open pragma synchronous: %w", err)
		}
	}

	for _, p := range []string{
		"PRAGMA foreign_keys = ON",
		"PRAGMA busy_timeout = 5000",
	} {
		if _, err := db.Exec(p); err != nil {
			db.Close()
			return nil, fmt.Errorf("store.Open pragma %q: %w", p, err)
		}
	}

	// Run the embedded schema in a transaction (all DDL uses IF NOT EXISTS — safe
	// to run against an already-initialised database).
	schema, err := schemaFS.ReadFile("schema.sql")
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("store.Open read schema: %w", err)
	}

	tx, err := db.Begin()
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("store.Open begin: %w", err)
	}
	if _, err := tx.Exec(string(schema)); err != nil {
		tx.Rollback()
		db.Close()
		return nil, fmt.Errorf("store.Open exec schema: %w", err)
	}
	if err := tx.Commit(); err != nil {
		db.Close()
		return nil, fmt.Errorf("store.Open commit: %w", err)
	}

	// Schema migration: lotacao and cargo were removed from participante.
	if err := dropParticipantColumns(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("store.Open: %w", err)
	}

	// Data migration: convert Quill Delta JSON notes to HTML for TipTap
	// compatibility. Idempotent — already-HTML values are not re-converted.
	if err := backfillDeltaToHTML(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("store.Open: backfillDeltaToHTML: %w", err)
	}

	// Data migration: fix mime_type for .txt/.md attachments uploaded before
	// text-attachment support existed (stored as application/octet-stream).
	// Idempotent — only touches rows still carrying the stale generic type.
	if err := backfillTextMimeTypes(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("store.Open: backfillTextMimeTypes: %w", err)
	}

	return db, nil
}

// dropParticipantColumns removes the discontinued lotacao and cargo columns.
// It runs on every Open so that restoring an older backup also converges to the
// current schema. The removed values are only recoverable from a prior backup.
func dropParticipantColumns(db *sql.DB) error {
	return WithTx(db, func(tx *sql.Tx) error {
		for _, col := range []string{"lotacao", "cargo"} {
			var n int
			if err := tx.QueryRow(
				`SELECT COUNT(*) FROM pragma_table_info('participante') WHERE name = ?`, col,
			).Scan(&n); err != nil {
				return fmt.Errorf("dropParticipantColumns check %s: %w", col, err)
			}
			if n == 0 {
				continue
			}
			if _, err := tx.Exec("ALTER TABLE participante DROP COLUMN " + col); err != nil {
				return fmt.Errorf("dropParticipantColumns %s: %w", col, err)
			}
			log.Printf("store: dropped column participante.%s", col)
		}
		return nil
	})
}

// backfillDeltaToHTML converts any remaining Quill Delta notes to sanitized
// HTML across the three tables that have a `notas` column: reuniao, participante,
// projeto. Called once at startup; idempotent because converted HTML will not
// re-parse as a Delta.
func backfillDeltaToHTML(db *sql.DB) error {
	tables := []string{"reuniao", "participante", "projeto"}
	total := 0

	for _, tbl := range tables {
		rows, err := db.Query(fmt.Sprintf("SELECT id, notas FROM %s WHERE notas IS NOT NULL", tbl))
		if err != nil {
			return fmt.Errorf("backfill query %s: %w", tbl, err)
		}

		type notasRow struct {
			id    int64
			notas string
		}
		var toConvert []notasRow
		for rows.Next() {
			var id int64
			var notas string
			if err := rows.Scan(&id, &notas); err != nil {
				rows.Close()
				return fmt.Errorf("backfill scan %s: %w", tbl, err)
			}
			if isDelta(notas) {
				toConvert = append(toConvert, notasRow{id, notas})
			}
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return fmt.Errorf("backfill rows %s: %w", tbl, err)
		}

		for _, r := range toConvert {
			html, err := deltaToHTML(r.notas)
			if err != nil {
				// Log and skip — don't fail startup for one bad row.
				log.Printf("warn: backfill %s id=%d: %v — storing as plain text", tbl, r.id, err)
				html = "<p>" + security.SanitizeEditorHTML(r.notas) + "</p>"
			}
			sanitized := security.SanitizeEditorHTML(html)
			if _, err := db.Exec(
				fmt.Sprintf("UPDATE %s SET notas = ? WHERE id = ?", tbl),
				sanitized, r.id,
			); err != nil {
				return fmt.Errorf("backfill update %s id=%d: %w", tbl, r.id, err)
			}
			total++
		}
	}

	if total > 0 {
		log.Printf("store: converted %d Quill Delta notes to HTML", total)
	}
	return nil
}

// backfillTextMimeTypes fixes mime_type for .txt/.md attachments uploaded
// before text-attachment support existed, where they were stored generically
// as application/octet-stream. Idempotent — matches only that stale value.
func backfillTextMimeTypes(db *sql.DB) error {
	res, err := db.Exec(`
		UPDATE arquivo SET mime_type = 'text/plain'
		WHERE mime_type = 'application/octet-stream'
		  AND lower(filename_original) LIKE '%.txt'`)
	if err != nil {
		return fmt.Errorf("backfillTextMimeTypes txt: %w", err)
	}
	nTxt, _ := res.RowsAffected()

	res, err = db.Exec(`
		UPDATE arquivo SET mime_type = 'text/markdown'
		WHERE mime_type = 'application/octet-stream'
		  AND lower(filename_original) LIKE '%.md'`)
	if err != nil {
		return fmt.Errorf("backfillTextMimeTypes md: %w", err)
	}
	nMd, _ := res.RowsAffected()

	if nTxt+nMd > 0 {
		log.Printf("store: backfilled mime_type for %d .txt and %d .md attachment(s)", nTxt, nMd)
	}
	return nil
}

// tryRemoveWALSidecars deletes the WAL and SHM sidecar files that SQLite
// creates alongside a WAL-mode database. Returns true if at least one file
// was removed. Errors are intentionally ignored — if the files cannot be
// removed the subsequent Open attempt will fail with its own error.
func tryRemoveWALSidecars(dbPath string) bool {
	removed := false
	for _, suffix := range []string{"-wal", "-shm"} {
		if err := os.Remove(dbPath + suffix); err == nil {
			removed = true
		}
	}
	return removed
}

// RemoveWALSidecars removes WAL/SHM sidecar files after a connection is closed.
// Used by the restore handler to clean up temp DB sidecars before rename.
func RemoveWALSidecars(dbPath string) { tryRemoveWALSidecars(dbPath) }
