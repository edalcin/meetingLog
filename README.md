<p align="center">
  <img src="meeting.png" alt="Ícone do Registro de Reuniões: quatro pessoas em volta de uma mesa" width="128" height="128">
</p>

<h1 align="center">Registro de Reuniões</h1>

<p align="center">
  <strong>Quem estava, o que foi decidido e onde está o anexo.</strong><br>
  Suas reuniões, em um só lugar, no seu próprio servidor.
</p>

<p align="center">
  <a href="https://github.com/edalcin/meetingLog/actions/workflows/build-and-publish.yml"><img src="https://github.com/edalcin/meetingLog/actions/workflows/build-and-publish.yml/badge.svg?branch=main" alt="Situação da CI"></a>
  <img src="https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white" alt="Go 1.25">
  <img src="https://img.shields.io/badge/Svelte-5-FF3E00?logo=svelte&logoColor=white" alt="Svelte 5">
  <img src="https://img.shields.io/badge/SQLite-embutido-003B57?logo=sqlite&logoColor=white" alt="SQLite embutido">
  <a href="#instalar"><img src="https://img.shields.io/badge/Docker-~25%20MB-2496ED?logo=docker&logoColor=white" alt="Imagem Docker de cerca de 25 MB"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/licen%C3%A7a-GPL--3.0-2EA44F" alt="Licença GPL-3.0"></a>
</p>

<p align="center">
  <a href="#o-que-ele-faz">Recursos</a> ·
  <a href="#instalar">Instalar</a> ·
  <a href="#configurar">Configurar</a> ·
  <a href="#backup-e-restauração">Backup</a> ·
  <a href="#como-funciona-por-dentro">Arquitetura</a> ·
  <a href="#desenvolver">Desenvolver</a>
</p>

<img src="docs/imagens/reunioes.png" alt="Lista de reuniões com data, tipo, participantes, projetos e ícones de notas e anexos">

O Registro de Reuniões guarda pautas, notas, links e anexos de cada reunião e os liga a participantes, projetos e instituições. É uma aplicação web que roda em um único contêiner Docker, com o banco SQLite embutido e sem serviços externos obrigatórios.

Para usar, [instale com Docker](#instalar) e abra no navegador.

<sub>As imagens desta página usam pessoas, instituições e reuniões fictícias.</sub>

## O que ele faz

### Encontre qualquer reunião

A lista carrega conforme você rola. Ordene pelas colunas e filtre por participantes e projetos. Os ícones mostram quais reuniões têm notas, PDFs ou imagens, e um clique no nome de uma pessoa ou de um projeto abre a ficha dele.

### Escreva sem se preocupar em salvar

Pautas, links, arquivos e notas formatadas ficam na mesma tela. Ao criar uma reunião, o salvamento automático começa quando há data, hora e ao menos um participante. Em uma reunião existente, ele salva as notas; as outras mudanças são gravadas em **Salvar alterações**.

Já anotou em outro lugar? **Importar Markdown** insere um arquivo `.md` de até 1 MB no ponto do cursor, com tabelas e listas de tarefas.

<img src="docs/imagens/edicao.png" alt="Edição de uma reunião, com pautas, links e arquivos à esquerda e participantes, projetos e notas à direita">

### Consulte por reunião ou por projeto

<table>
  <tr>
    <th width="50%">Ficha da reunião</th>
    <th width="50%">Projetos</th>
  </tr>
  <tr>
    <td><img src="docs/imagens/ficha.png" alt="Ficha de uma reunião com participantes, projetos, pautas, links e notas"></td>
    <td><img src="docs/imagens/projetos.png" alt="Lista de projetos com status, instituições e número de reuniões"></td>
  </tr>
  <tr>
    <td valign="top">Tudo sobre a reunião em uma janela, com visualização de imagens e PDFs e uma versão para impressão.</td>
    <td valign="top">Projetos e participantes têm instituição, notas, status ativo ou inativo e contagem de reuniões.</td>
  </tr>
</table>

### Pergunte ao Chat

Faça perguntas em português sobre tudo o que está registrado. As respostas citam as reuniões, e um clique na citação abre a ficha. O Chat só consulta: nunca altera dados.

<img src="docs/imagens/chat.png" alt="Pergunta no Chat sobre a última reunião de um projeto, com resposta de exemplo que cita duas reuniões">

> [!IMPORTANT]
> O Chat é opcional e só funciona com uma `GEMINI_API_KEY`. A cada pergunta, o texto dos registros, inclusive as notas, é enviado à API Gemini, do Google. O conteúdo dos anexos não é enviado. Prefira uma chave do nível pago: no gratuito, os dados podem ser usados para treinamento.

### Veja para onde vai o seu tempo

O Dashboard mostra reuniões por mês, com tendência, as pessoas e os projetos mais frequentes, os horários e os dias da semana. Filtre por ano, projeto ou participante.

<img src="docs/imagens/dashboard.png" alt="Dashboard com o total de reuniões, o gráfico por mês e os rankings de participantes e projetos">

### E mais

| Área | Recursos |
|---|---|
| **Anexos** | Imagens PNG e JPEG, PDF, TXT e Markdown, com miniaturas e limite de tamanho configurável. |
| **Instituições** | Cadastro de sigla e nome, ligado a participantes e projetos. |
| **Correção em lote** | Troca um projeto ou participante por outro em todas as reuniões, com simulação antes de aplicar. |
| **Backup** | Baixa e restaura o banco pela própria interface. |
| **Celular** | Instalável como aplicativo (PWA). Sem conexão, abre a interface, mas não os dados. |

## Instalar

```bash
docker run -d \
  --name meetinglog \
  --restart unless-stopped \
  -p 3000:3000 \
  -e APP_PIN=seu-pin \
  -e DB_PATH=/data/db/meetinglog.sqlite \
  -e FILES_PATH=/data/uploads \
  -v /caminho/local/data:/data \
  ghcr.io/edalcin/meetinglog:latest
```

Abra `http://localhost:3000` e entre com o PIN. O banco e os anexos ficam em `/caminho/local/data`, fora do contêiner. Para acesso pela internet, use um proxy reverso com HTTPS.

### UNRAID

Em **Docker → Add Container**, preencha:

| Campo | Valor |
|---|---|
| Repository | `ghcr.io/edalcin/meetinglog:latest` |
| WebUI | `http://[IP]:[PORT:3000]/` |
| Icon URL | `https://raw.githubusercontent.com/edalcin/meetingLog/refs/heads/main/meeting.png` |
| Porta | `3000` do contêiner para uma porta livre do servidor |
| Volume | `/mnt/user/appdata/meetinglog` para `/data` |
| Variáveis | `APP_PIN`, `DB_PATH=/data/db/meetinglog.sqlite` e `FILES_PATH=/data/uploads` |

O passo a passo, com atualização e solução de problemas, está em [Instalação no UNRAID](docs/unraid-install.md). Se você já usa os volumes descritos lá, mantenha-os.

## Configurar

| Variável | Padrão | Descrição |
|---|---|---|
| `APP_PIN` | **obrigatória** | PIN de acesso |
| `DB_PATH` | `/data/db/meetinglog.sqlite` | Caminho do banco SQLite |
| `FILES_PATH` | nenhum | Pasta dos anexos. Defina-a dentro de um volume |
| `APP_PORT` | `3000` | Porta HTTP |
| `BASE_URL` | nenhum | Endereço público da aplicação |
| `GEMINI_API_KEY` | nenhum | Habilita o Chat |
| `ML_SESSION_IDLE_MINUTES` | `43200` (30 dias) | Tempo até a sessão expirar |
| `ML_MAX_FILE_MB` | `10` | Tamanho máximo de cada anexo |
| `ML_MAX_RESTORE_MB` | `512` | Tamanho máximo do backup a restaurar |
| `ML_TRUST_PROXY_HEADERS` | desligado | Confia em `X-Forwarded-For`, para uso atrás de proxy reverso |

Há um modelo em [`.env.example`](.env.example). O intervalo do salvamento automático (2 a 300 segundos, padrão 5) e o modelo Gemini do Chat são escolhidos na interface, em **Manutenção → Configurações**.

## Backup e restauração

Em **Manutenção**, baixe uma cópia completa do banco em `.sqlite` ou restaure uma cópia anterior, sem reiniciar o servidor.

> [!WARNING]
> O backup contém só o banco. Copie também a pasta de `FILES_PATH` para preservar os anexos. Restaurar substitui todos os dados atuais.

## Como funciona por dentro

Um único binário Go serve a API e a interface, que vai embutida nele.

```mermaid
flowchart LR
    N["Navegador<br/>Svelte 5, PWA"] -->|HTTP| G["Servidor Go<br/>API e interface"]
    G --> B[("SQLite<br/>DB_PATH")]
    G --> A["Anexos<br/>FILES_PATH"]
    G -.->|"Chat, opcional"| M["API Gemini"]
```

| Parte | Tecnologia |
|---|---|
| [`cmd/meetinglog`](cmd/meetinglog), [`internal`](internal) | Go 1.25, [chi](https://github.com/go-chi/chi) e [SQLite em Go puro](https://gitlab.com/cznic/sqlite), sem CGO |
| [`frontend`](frontend) | [Svelte 5](https://svelte.dev), [Vite](https://vitejs.dev), [Tailwind CSS](https://tailwindcss.com), [TipTap](https://tiptap.dev) e [Chart.js](https://www.chartjs.org) |
| [`Dockerfile`](Dockerfile) | Três estágios, com imagem final distroless |

### Segurança

- As sessões ficam no servidor, em cookie `HttpOnly`. Cinco PINs errados bloqueiam o IP por 30 minutos.
- Toda operação que altera dados exige um token CSRF.
- As consultas SQL são parametrizadas, e a interface não carrega nada de CDN.
- A chave Gemini nunca chega ao navegador.

## Desenvolver

Requer Go 1.25 e Node.js 22, ou mais novos.

```bash
git clone https://github.com/edalcin/meetingLog.git
cd meetingLog

# Interface: gera internal/server/web/dist, embutida no binário
cd frontend && npm ci && npm run build && cd ..

# Servidor em http://localhost:3000
APP_PIN=1234 DB_PATH=./data/meetinglog.sqlite FILES_PATH=./data/uploads \
  go run ./cmd/meetinglog
```

Antes de enviar mudanças:

```bash
go vet ./...
go test ./internal/...
```

Todo push no `main` publica a imagem com as tags `latest` e `sha-<commit>`.

## Documentação

- [Instalação no UNRAID](docs/unraid-install.md)
- [Próximos passos](docs/proximosPassos.md): estado atual do trabalho.
- [Glossário](CONTEXT.md): termos do projeto.
- Decisões de arquitetura: [itens inativos no formulário](docs/adr/001-inactive-items-in-meeting-form.md) e [Chat com o acervo no contexto](docs/adr/002-chat-acervo-no-contexto.md).

Encontrou um problema ou tem uma ideia? [Abra uma issue](https://github.com/edalcin/meetingLog/issues).

## Licença

[GPL-3.0](LICENSE).
