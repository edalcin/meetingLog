package store

import (
	"database/sql"
	"path/filepath"
	"testing"
)

// A database created before the removal of lotacao/cargo must keep its
// participants and meeting links, lose both columns, and reopen cleanly.
func TestOpen_DropsLegacyParticipantColumns(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.sqlite")
	legacy, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := legacy.Exec(`
		CREATE TABLE participante (
		  id INTEGER PRIMARY KEY AUTOINCREMENT, nome TEXT NOT NULL UNIQUE, instituicao TEXT,
		  lotacao TEXT, cargo TEXT, email TEXT, ativo INTEGER NOT NULL DEFAULT 1,
		  ativo_manual INTEGER NOT NULL DEFAULT 1, notas TEXT,
		  criado_em TEXT NOT NULL DEFAULT (datetime('now')));
		CREATE TABLE reuniao (
		  id INTEGER PRIMARY KEY AUTOINCREMENT, data_hora TEXT NOT NULL, tipo TEXT NOT NULL, notas TEXT,
		  criado_em TEXT NOT NULL DEFAULT (datetime('now')), atualizado_em TEXT NOT NULL DEFAULT (datetime('now')));
		CREATE TABLE reuniao_participante (
		  reuniao_id INTEGER NOT NULL REFERENCES reuniao(id) ON DELETE CASCADE,
		  participante_id INTEGER NOT NULL REFERENCES participante(id) ON DELETE CASCADE,
		  PRIMARY KEY (reuniao_id, participante_id));
		INSERT INTO participante (id, nome, instituicao, lotacao, cargo, email) VALUES (7, 'Alice', 'UFRJ', 'Setor', 'Chefe', 'a@example.org');
		INSERT INTO reuniao (id, data_hora, tipo) VALUES (1, '2024-01-01 10:00', 'Remota');
		INSERT INTO reuniao_participante VALUES (1, 7);`); err != nil {
		t.Fatal(err)
	}
	legacy.Close()

	for i := 0; i < 2; i++ { // the second pass proves idempotency
		db, err := Open(path)
		if err != nil {
			t.Fatalf("Open #%d: %v", i+1, err)
		}
		p, err := GetParticipant(db, 7)
		if err != nil {
			t.Fatalf("GetParticipant: %v", err)
		}
		if p.Nome != "Alice" || *p.Instituicao != "UFRJ" || *p.Email != "a@example.org" || p.ReuniaoCount != 1 {
			t.Errorf("participant data changed: %+v", p)
		}
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('participante') WHERE name IN ('lotacao','cargo')`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Errorf("legacy columns still present: %d", n)
		}
		db.Close()
	}
}
