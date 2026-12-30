# meetingLog Development Guidelines

Last updated: 2026-06-20

## Project Overview

Aplicação web para registro e consulta de reuniões. Binário único Go (chi) servindo REST API + frontend Svelte 5 embutido via `go:embed`, banco de dados SQLite (modernc.org/sqlite — puro Go, sem CGO). Chat opcional via API Gemini. Implantado no UNRAID via Docker distroless (~25 MB). Status: `docs/proximosPassos.md`.

## Stack Atual

- **Runtime**: Go 1.25 (`CGO_ENABLED=0`, binário estático)
- **Framework HTTP**: chi v5
- **Banco de dados**: SQLite via `modernc.org/sqlite` (puro Go, WAL mode, `SetMaxOpenConns(1)`)
- **Frontend**: Svelte 5 + Vite + TipTap + Tailwind CSS (build-time, sem CDN) + Chart.js
- **Uploads**: `golang.org/x/image/draw` (thumbnails PNG/JPEG); PDF → ícone estático embutido
- **Docker**: 3-stage (`node:22-alpine` → `golang:1.25-alpine` → `distroless/static-debian12:nonroot`)

## Estrutura do Projeto

```text
cmd/meetinglog/main.go          # Entry point, -healthcheck flag, graceful shutdown
internal/
  config/config.go              # Env vars (nomes mantidos do Node: APP_PIN, DB_PATH, etc.)
  model/types.go                # Structs Go com JSON tags (Meeting, Participant, Project,
                                #   Institution, Settings, MaintenanceAffected, ...)
  store/
    open.go                     # Abre DB, aplica schema, backfill Delta→HTML
    schema.sql                  # Schema SQLite idempotente (IF NOT EXISTS), embutido via go:embed
                                #   Inclui tabela settings (key TEXT PK, value TEXT NOT NULL)
    quilldelta.go               # Conversor Quill Delta JSON → HTML (backfill único no startup)
    settings.go                 # GetSetting, SetSetting, GetAutosaveIntervalSeconds, GetChatModel + constantes
    chat.go                     # BuildAcervo: todos os registros em Markdown compacto para o Chat
    meetings.go participants.go projects.go institutions.go
    dashboard.go files.go sharelinks.go backup.go
    errors.go tx.go
  server/
    server.go                   # Server struct, chi router, buildRouter()
    assets.go                   # //go:embed all:web/dist
    respond.go                  # writeJSON, parseID, handleStoreErr
    handlers_{auth,health,meetings,participants,projects,institutions,
              dashboard,files,maintenance,sharelinks,public,settings,chat}.go
    middleware_{security,auth,csrf,throttle}.go
    web/dist/                   # Output do Vite (gerado em build, embutido no binário)
  security/                     # password, tokens, csrf, sanitize, paths
  sessions/store.go             # Sessões server-side (SQLite-backed)
  storage/local.go              # Backend local para uploads
  thumbnail/thumbnail.go        # Thumbnails PNG/JPEG + ícone PDF embutido
frontend/                       # Svelte 5 + Vite (npm run build → internal/server/web/dist)
  src/
    App.svelte lib/api.js lib/stores/auth.js
    lib/components/
      LoginPage.svelte
      MeetingsTab.svelte           # Lista com ícones PDF/imagem, nomes clicáveis
      MeetingFormModal.svelte      # Auto-save unificado (POST/PUT debounced)
      MeetingInfoModal.svelte
      MeetingView.svelte
      ParticipantsTab.svelte       # Usa ParticipantInfoModal
      ParticipantInfoModal.svelte  # Ficha reutilizável (MeetingsTab + ParticipantsTab)
      ProjectsTab.svelte           # Usa ProjectInfoModal
      ProjectInfoModal.svelte      # Ficha reutilizável (MeetingsTab + ProjectsTab)
      InstitutionsTab.svelte
      ChatTab.svelte               # Chat: SSE via chatStream (api.js), histórico em sessionStorage, citações → MeetingInfoModal
      DashboardTab.svelte
      MaintenanceTab.svelte        # Compõe ReplaceEntitySection × 2 + Configurações
      ReplaceEntitySection.svelte  # Substituição genérica de entidade (projetos ou participantes)
      SharedView.svelte
      RichEditor.svelte            # TipTap + TableKit + TaskList + @tiptap/markdown; botão Importar Markdown
  public/
    manifest.webmanifest          # PWA manifest com ícones 192/512
    sw.js                         # Service worker: network-first nav + SWR assets
    favicon.ico favicon-*.png
    icons/                        # icon-192.png, icon-512.png, icon.svg, apple-touch-icon.png
.github/workflows/              # CI: build-and-publish (push main → :latest = prod), ghcr-cleanup
```

## Comandos

```bash
# Frontend
cd frontend && npm install
npm run build           # gera internal/server/web/dist/

# Backend
go build ./...          # compila todos os pacotes
go vet ./...
go test ./internal/store/...   # testes do store (settings + ReplaceParticipant)
go build -o meetinglog ./cmd/meetinglog  # binário final

# Docker
docker build .          # imagem distroless ~25MB
docker-compose up

# Desenvolvimento local (requer frontend já buildado)
APP_PIN=1234 DB_PATH=./data/meetinglog.sqlite FILES_PATH=./data/uploads go run ./cmd/meetinglog
```

## Estilo de Código

- Go puro, sem TypeScript, sem CGO
- `database/sql` + `modernc.org/sqlite` — API 100% síncrona
- SQL: somente queries parametrizadas (sem interpolação de strings)
- Handlers são funções simples `func(w http.ResponseWriter, r *http.Request)` ou closures retornadas por `http.HandlerFunc`
- Svelte 5: usar runes (`$state`, `$derived`, `$effect`, `$props`) em todos os componentes

## Padrões SQLite Importantes

### GROUP_CONCAT em subqueries derivados

SQLite não expõe alias de tabela do subquery interno para o externo:

```sql
-- CORRETO
(SELECT GROUP_CONCAT(nome, ', ') FROM (SELECT p2.nome FROM participante p2 ...))
```

### Transações

```go
func WithTx(db *sql.DB, fn func(*sql.Tx) error) error // em internal/store/tx.go
```

### Backup

```go
store.BackupDB(db, dbDir)  // usa VACUUM INTO (não /tmp — distroless não tem /tmp)
```

### Restauração

`os.Rename` + `store.Open(newPath)` + `server.ReplaceDB(newDB)` — in-process sem reiniciar.

### Detecção de UNIQUE constraint

```go
strings.Contains(err.Error(), "UNIQUE constraint failed")  // → ErrConflict
```

### Backfill Delta→HTML

Executado automaticamente em `store.Open` na primeira inicialização. Converte notas Quill Delta JSON para HTML (TipTap). Idempotente — HTML não re-parseia como `{"ops":[...]}`.

### PDF em iframe

`/api/files/{id}/content` usa middleware `FileContentCSP` que define `X-Frame-Options: SAMEORIGIN` e `frame-ancestors 'self'` para o viewer `<iframe>`. PDFs não têm thumbnail — retorna ícone PNG embutido.

## Auto-save (MeetingFormModal)

- Intervalo configurável via `GET/PUT /api/settings` (`autosave_interval_seconds`, padrão 5 s, range 2–300 s; o PUT aceita qualquer subconjunto dos campos)
- Auto-save: faz `POST /api/meetings` na criação (quando data+hora + ≥1 participante); em Reunião existente faz só `PATCH /api/meetings/{id}/notas` (nunca altera Participantes/Projetos)
- Não inclui upload de arquivos — apenas o payload JSON da reunião
- `handleClose()` faz flush antes de fechar o modal

## Importar Markdown (RichEditor)

- Botão na toolbar lê `.md`/`.markdown` no browser (≤1 MB, UTF-8, BOM removido) e faz `insertContent(md, { contentType: 'markdown' })` no cursor; sem foco prévio, insere no fim
- Notas continuam armazenadas como **HTML**; Markdown é só formato de entrada. Auto-save/PUT existentes persistem o resultado
- Segurança: renderização sempre passa pelo schema do TipTap (HTML cru do `.md` é descartado). O servidor não sanitiza Notas (bluemonday só no backfill Delta→HTML); Notas não aparecem no link público
- Pacotes `@tiptap/*` devem ter a mesma versão exata (peer deps travadas)

## Chat (ADR-002)

- `POST /api/chat` (autenticado + CSRF): `{pergunta, historico}` → SSE (`data: {"text"}`, `event: error`, `event: done`). 503 sem `GEMINI_API_KEY`
- A cada pergunta: `store.BuildAcervo` (~16 ms) → `systemInstruction = chatRules + acervo` (prefixo estável → cache implícito do Gemini); data de hoje vai na última mensagem
- Histórico do cliente é não confiável: só `user`/`model`, últimas 10 mensagens, ≤4.000 caracteres cada (`chatHistory`)
- Modelo: `settings.chat_model`, allowlist `store.ChatModels` (1º = padrão; só família Gemini 4, padrão `gemini-helium`); editável em Manutenção
- Testes: `handlers_chat_test.go` com `httptest.Server` no lugar do Gemini (`Server.geminiBase`)
- Frontend renderiza a resposta com `marked` + renderer que escapa HTML (saída do modelo é não confiável)

## PWA

- `frontend/public/sw.js`: network-first para navegação (fallback ao shell em cache `/`); stale-while-revalidate para assets estáticos; network-only para `/api/*`
- Manifest: `scope="/"`, `display="standalone"`, ícones 192 + 512
- `GET /manifest.webmanifest`, `GET /sw.js`, `GET /favicon*` roteados em `buildRouter` antes do grupo autenticado

## Tabela `settings`

```sql
CREATE TABLE IF NOT EXISTS settings (key TEXT PRIMARY KEY, value TEXT NOT NULL);
```

Chave atual: `autosave_interval_seconds`. Lida/escrita via `store.GetSetting` / `store.SetSetting`. `GetAutosaveIntervalSeconds` retorna o padrão (`5`) para valores ausentes, não-numéricos ou fora de `[2, 300]`.

## Variáveis de Ambiente

| Variável | Padrão | Descrição |
|----------|--------|-----------|
| `APP_PIN` | — | PIN de acesso (obrigatório) |
| `DB_PATH` | `/data/db/meetinglog.sqlite` | Caminho do arquivo SQLite |
| `FILES_PATH` | — | Diretório de uploads |
| `APP_PORT` | `3000` | Porta HTTP |
| `BASE_URL` | — | URL base pública para links compartilhados |
| `ML_SESSION_IDLE_MINUTES` | `43200` (30 dias) | Timeout de sessão |
| `ML_MAX_FILE_MB` | `10` | Limite de upload |
| `ML_MAX_RESTORE_MB` | `512` | Limite de restore |
| `ML_TRUST_PROXY_HEADERS` | — | Confiar em X-Forwarded-For |
| `GEMINI_API_KEY` | — | Habilita o Chat (tier pago) |

## Autenticação

- `POST /api/login {pin}` → cookie `meetinglog_session` (HttpOnly, 30 dias)
- Todo `/api/*` protegido por `AuthRequired` exceto `/api/login`, `/healthz`, `/api/p/{token}*`
- CSRF double-submit: cookie `meetinglog_csrf` + header `X-CSRF-Token`
- Throttle: 5 falhas → lockout 30 min (por IP)
- Links públicos read-only: `GET /api/p/{token}` e `GET /api/p/{token}/meetings`

## graphify

This project has a knowledge graph at graphify-out/ with god nodes, community structure, and cross-file relationships.

When to use it:
- Use the graph for broad questions ("how does X work", "what depends on Y", "where is Z used across layers"). It links Go packages in `internal/` to the Svelte UI in `frontend/` and to `docs/`, which grep cannot.
- Skip it when you already know the file or symbol to change: read/grep directly.

Which command (cheapest first):
- `graphify def NAME` / `callers NAME` / `callees NAME` / `chain FROM TO`: terse file:line lookups.
- `graphify explain "X"` (one concept + neighbors), `graphify path "A" "B"` (how two things connect), `graphify affected "X"` (impact of a change).
- `graphify query "<question>"`: BFS, widest and noisiest. Defaults in `.graphifyrc` (budget 3000, depth 2). Use `--seed <node>` to start from a known node instead of keyword matches.
- `graphify-out/GRAPH_REPORT.md`: only for broad architecture review. Community names are auto-generated and may be imprecise.

Keeping it current:
- Git hooks (`graphify hook install`, per clone, lives in `.git/hooks/`) run the AST-only update on commit, checkout, merge and rewrite. For uncommitted code changes, run `graphify update .` (AST-only, free).
- Semantic (docs) re-extraction is rare and uses Gemini: `graphify extract . --token-budget 15000`. Keep the same backend between runs: switching models trips the shrink guard. Pass `--allow-partial` only after reviewing which nodes would be dropped.
- Required tool install: `uv tool install --force "graphifyy[sql,gemini]"` (`--force` drops any extra not listed).
- Scope is set by `.graphifyignore` (agent tooling and temp files are excluded). `graphify-out/` is not versioned.

Hooks:
- `.claude/hooks/graphify-hint.py` gives one hint per session on broad searches only. Do not run `graphify claude install`: it would overwrite this section and replace the hint hook with the noisier per-read hooks.

## Agent skills

### Issue tracker

Issues live as GitHub issues, managed via the `gh` CLI. See `docs/agents/issue-tracker.md`.

### Domain docs

Single-context layout (`CONTEXT.md` + `docs/adr/` at the repo root). See `docs/agents/domain.md`.
