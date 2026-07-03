# Pyro API

Backend do **Pyro** — produto multi-plataforma para registro e busca de aprendizados, com suporte a uso **pessoal** e em **equipe** (organizações).

## ✨ Stack

- **[Go](https://go.dev)** — API REST, performance e binário único
- **[PostgreSQL](https://www.postgresql.org)** — banco de dados principal, com busca full-text nativa (`tsvector`) e suporte a JSONB
- **[Redis](https://redis.io)** — cache de membership/workspace e filas assíncronas
- **[Docker](https://www.docker.com) / Docker Compose** — ambiente de desenvolvimento e orquestração dos serviços
- **[Air](https://github.com/air-verse/air)** — live reload durante o desenvolvimento em Go
- **[sqlc](https://sqlc.dev)** — geração de código Go tipado a partir de queries SQL
- **[golang-migrate](https://github.com/golang-migrate/migrate)** — versionamento de schema do banco

## 🏗️ Arquitetura

```
┌──────────────┐   ┌──────────────────┐   ┌──────────────┐
│  Web         │   │  Desktop         │   │  Mobile      │
│  (Angular)   │   │  (Tauri+Angular) │   │  (Flutter)   │
└──────┬───────┘   └────────┬─────────┘   └──────┬───────┘
       │                    │                     │
       └────────────────────┼─────────────────────┘
                             │ HTTPS / REST
                    ┌────────▼────────┐
                    │   Go API        │
                    │  Auth · Workspace │
                    │  Notes · Search  │
                    └────────┬────────┘
                             │
               ┌─────────────┴─────────────┐
      ┌────────▼────────┐        ┌──────────▼──────┐
      │   PostgreSQL    │        │     Redis        │
      │ (dados principais)       │ (cache + filas)  │
      └─────────────────┘        └──────────────────┘
```

A API expõe os domínios de **Auth**, **Workspace**, **Notes** e **Search**, seguindo o padrão **CQS** (actions para escrita, queries para leitura) e organização por pacotes em `internal/`.

## 🧱 Modelo de dados

- **Multi-tenancy**: cada `workspace` é `personal` (vinculado a um usuário) ou `organization` (vinculado a uma org), nunca os dois.
- **Notas** sempre pertencem a um `workspace_id`, com busca full-text em português via coluna gerada (`tsvector` + índice `GIN`).
- **Organizações** têm membros com papéis (`member`, `admin`, `owner`).

## 🚀 Rodando localmente

### Pré-requisitos
- Docker e Docker Compose
- Go (para rodar fora do container, se preferir)
- [Air](https://github.com/air-verse/air) instalado (já incluso na imagem de desenvolvimento)

### Passos

1. Clone o repositório e copie o arquivo de ambiente:
   ```bash
   cp .env.example .env
   ```

2. Suba os serviços (API com live reload via Air, PostgreSQL e Redis):
   ```bash
   docker compose up
   ```

3. Rode as migrations:
   ```bash
   migrate -path ./migrations -database "$DATABASE_URL" up
   ```

A API estará disponível em `http://localhost:${APP_PORT}`. Qualquer alteração no código Go dispara reload automático via **Air**.

### Variáveis de ambiente

| Variável | Descrição |
|---|---|
| `APP_PORT` | Porta em que a API sobe |
| `DB_USER` / `DB_NAME` / `DB_PASSWORD` | Credenciais do PostgreSQL |
| `FORWARD_DB_PORT` | Porta local exposta para o Postgres |
| `REDIS_URL` | Conexão com o Redis |

## 📂 Estrutura de pastas

```
api/
├── cmd/api/            # entrypoint — monta dependências
├── internal/
│   ├── auth/            # JWT, sessões, middleware
│   ├── users/
│   ├── organizations/    # CreateOrg, InviteMember, roles
│   ├── workspace/        # abstração personal/organization
│   ├── notes/
│   ├── gamification/      # XP, níveis, conquistas
│   └── ai/                # provider de IA plugável (Anthropic Claude)
└── migrations/
```

## 🔍 Funcionalidades

- **Busca full-text** de notas em português, com ranking por relevância
- **IA plugável** para melhoria de notas e geração de conteúdo, com streaming (SSE)
- **Gamificação** com XP, níveis e conquistas, notificadas em tempo real via Redis Pub/Sub

## 📚 Referências

- [Effective Go](https://go.dev/doc/effective_go)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- [sqlc docs](https://docs.sqlc.dev)
- [golang-migrate](https://github.com/golang-migrate/migrate)
