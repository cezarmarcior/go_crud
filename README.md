# Todo List — Monorepo Full Stack

Aplicação completa de **Todo List** com arquitetura em camadas separadas: **Backend REST (Go)**, **BFF GraphQL (Go)** para mobile e **Frontend Web (React)**.

---

## Sumário

1. [Visão Geral](#visão-geral)
2. [Arquitetura C4](#arquitetura-c4)
3. [Diagramas Mermaid](#diagramas-mermaid)
4. [Estrutura do Projeto](#estrutura-do-projeto)
5. [Pré-requisitos](#pré-requisitos)
6. [Como Executar](#como-executar)
7. [Configuração do Banco de Dados](#configuração-do-banco-de-dados)
8. [API REST — Backend](#api-rest--backend)
9. [GraphQL — BFF Mobile](#graphql--bff-mobile)
10. [Frontend Web](#frontend-web)
11. [Decisões de Arquitetura](#decisões-de-arquitetura)
12. [Testes](#testes)

---

## Visão Geral

| Camada      | Tecnologia        | Porta | Protocolo  | Consumidor        |
|-------------|-------------------|-------|------------|-------------------|
| Frontend    | React + Vite + TS | 5173  | HTTP/REST  | Navegador web     |
| Backend     | Go + Chi + GORM   | 8080  | HTTP/REST  | Frontend + BFF    |
| BFF Mobile  | Go + GraphQL      | 8081  | GraphQL    | App mobile        |
| Banco       | SQLite (padrão)   | —     | —          | Backend           |

```
┌─────────────┐     REST      ┌─────────────┐     GORM      ┌─────────────┐
│  Frontend   │──────────────▶│   Backend   │──────────────▶│   SQLite    │
│  (React)    │               │   (Go REST) │               │  / Postgres │
└─────────────┘               └──────┬──────┘               └─────────────┘
                                     ▲ REST
                              ┌──────┴──────┐
                              │  BFF Mobile │
                              │  (GraphQL)  │
                              └──────┬──────┘
                                     ▲ GraphQL
                              ┌──────┴──────┐
                              │ App Mobile  │
                              └─────────────┘
```

---

## Arquitetura C4

### Nível 1 — Contexto do Sistema

O sistema permite que usuários gerenciem tarefas (criar, listar, editar, concluir e remover).

```mermaid
C4Context
    title Diagrama de Contexto — Todo List

    Person(userWeb, "Usuário Web", "Gerencia tarefas pelo navegador")
    Person(userMobile, "Usuário Mobile", "Gerencia tarefas pelo app mobile")

    System(todoSystem, "Todo List System", "Sistema de gerenciamento de tarefas")

    Rel(userWeb, todoSystem, "Usa via navegador")
    Rel(userMobile, todoSystem, "Usa via app mobile")
```

### Nível 2 — Containers

```mermaid
C4Container
    title Diagrama de Containers — Todo List

    Person(userWeb, "Usuário Web")
    Person(userMobile, "Usuário Mobile")

    Container(frontend, "Frontend Web", "React, Vite, TypeScript", "Interface web SPA")
    Container(bff, "BFF Mobile", "Go, GraphQL", "Backend for Frontend — adapta API para mobile")
    Container(backend, "Backend API", "Go, Chi, GORM", "API REST com regras de negócio e persistência")
    ContainerDb(db, "Banco de Dados", "SQLite / PostgreSQL", "Armazena tarefas")

    Rel(userWeb, frontend, "HTTPS")
    Rel(userMobile, bff, "GraphQL/HTTPS")
    Rel(frontend, backend, "REST/JSON", "8080")
    Rel(bff, backend, "REST/JSON", "8080")
    Rel(backend, db, "GORM/SQL")
```

### Nível 3 — Componentes do Backend

```mermaid
C4Component
    title Componentes do Backend (Clean Architecture)

    Container_Boundary(backend, "Backend API") {
        Component(handler, "Handler", "HTTP Handlers", "Recebe requisições REST, valida entrada")
        Component(service, "Service", "Todo Service", "Regras de negócio")
        Component(repo, "Repository", "Todo Repository", "Contrato de persistência")
        Component(gormRepo, "GORM Repo", "Implementação", "Acesso ao banco via GORM")
        Component(config, "Config", "Config Loader", "Carrega variáveis de ambiente")
        Component(dbPkg, "Database", "Connection Factory", "Abre conexão conforme driver")
    }

    ContainerDb(db, "SQLite/Postgres")

    Rel(handler, service, "Chama")
    Rel(service, repo, "Usa interface")
    Rel(gormRepo, repo, "Implementa")
    Rel(gormRepo, dbPkg, "Usa")
    Rel(dbPkg, db, "Conecta")
    Rel(config, dbPkg, "Fornece DSN/driver")
```

### Nível 3 — Componentes do BFF

```mermaid
C4Component
    title Componentes do BFF Mobile

    Container_Boundary(bff, "BFF Mobile") {
        Component(gqlHandler, "GraphQL Handler", "HTTP POST /graphql", "Executa queries e mutations")
        Component(schema, "GraphQL Schema", "Tipos e Resolvers", "Define contrato GraphQL")
        Component(client, "Backend Client", "HTTP Client", "Chama API REST do backend")
    }

    Container(backend, "Backend API", "Go REST")

    Rel(gqlHandler, schema, "Executa")
    Rel(schema, client, "Resolve via")
    Rel(client, backend, "REST/JSON")
```

---

## Diagramas Mermaid

### Fluxo de Requisição — Frontend Web

```mermaid
sequenceDiagram
    actor U as Usuário
    participant F as Frontend (React)
    participant B as Backend (REST)
    participant D as SQLite

    U->>F: Preenche formulário e clica "Adicionar"
    F->>B: POST /api/v1/todos {title, description}
    B->>B: Service valida e cria entidade
    B->>D: INSERT INTO todos
    D-->>B: OK
    B-->>F: 201 Created {todo}
    F-->>U: Lista atualizada
```

### Fluxo de Requisição — Mobile via BFF

```mermaid
sequenceDiagram
    actor M as App Mobile
    participant G as BFF (GraphQL)
    participant B as Backend (REST)
    participant D as SQLite

    M->>G: mutation { createTodo(input: {...}) }
    G->>G: Resolver traduz para REST
    G->>B: POST /api/v1/todos
    B->>D: INSERT
    D-->>B: OK
    B-->>G: 201 {todo}
    G-->>M: { data: { createTodo: {...} } }
```

### Camadas do Backend (Clean Architecture)

```mermaid
flowchart TB
    subgraph Presentation["Camada de Apresentação"]
        H[HTTP Handlers]
        S[Swagger Docs]
    end

    subgraph Application["Camada de Aplicação"]
        SV[Todo Service]
    end

    subgraph Domain["Camada de Domínio"]
        E[Todo Entity]
        I[Repository Interface]
    end

    subgraph Infrastructure["Camada de Infraestrutura"]
        GR[GORM Repository]
        DB[(Database)]
        CFG[Config]
    end

    H --> SV
    SV --> I
    GR -.->|implementa| I
    GR --> DB
    CFG --> DB
    S --> H
```

### Modelo de Dados

```mermaid
erDiagram
    TODOS {
        string id PK
        string title
        string description
        boolean completed
        datetime created_at
        datetime updated_at
    }
```

### Deploy Local

```mermaid
flowchart LR
    subgraph Dev["Ambiente Local"]
        FE["Frontend :5173"]
        BE["Backend :8080"]
        BFF["BFF :8081"]
        DB[("SQLite ./data/todos.db")]
    end

    FE -->|proxy /api| BE
    BFF --> BE
    BE --> DB
```

---

## Estrutura do Projeto

```
todo-app/
├── backend/                    # API REST (Go)
│   ├── cmd/api/main.go         # Entry point
│   ├── internal/
│   │   ├── config/             # Configuração via env
│   │   ├── domain/             # Entidades e DTOs
│   │   ├── handler/            # HTTP handlers + router
│   │   ├── repository/         # Interface + implementação GORM
│   │   └── service/            # Regras de negócio
│   ├── pkg/database/           # Factory de conexão (multi-driver)
│   ├── docs/                   # Swagger gerado (swag)
│   ├── .env.example
│   └── Makefile
│
├── bff/                        # BFF GraphQL para mobile (Go)
│   ├── cmd/server/main.go
│   ├── internal/
│   │   ├── client/             # Cliente HTTP → Backend REST
│   │   ├── graphql/            # Schema e resolvers
│   │   ├── handler/            # Router GraphQL
│   │   └── config/
│   └── Makefile
│
├── frontend/                   # SPA Web (React + Vite)
│   ├── src/
│   │   ├── api/                # Cliente REST
│   │   ├── components/         # UI components
│   │   └── hooks/              # Custom hooks
│   └── vite.config.ts          # Proxy para backend
│
├── docker-compose.yml          # PostgreSQL opcional
├── Makefile                    # Comandos do monorepo
└── README.md
```

---

## Pré-requisitos

> Guia completo de instalação e verificação do ambiente: **[docs/PRE_REQUISITOS.md](docs/PRE_REQUISITOS.md)**

- **Go** 1.25+ (backend) / 1.22+ (BFF)
- **Node.js** 18+ e npm (frontend)
- **Git** e **Make**
- **Docker** (opcional, para PostgreSQL)
- **swag** (opcional, para regenerar Swagger): `go install github.com/swaggo/swag/cmd/swag@latest`

---

## Como Executar

> Para um passo a passo detalhado com testes manuais e automatizados, veja **[docs/EXECUCAO_E_TESTES.md](docs/EXECUCAO_E_TESTES.md)**.

### 1. Backend (obrigatório)

O `cp` abaixo cria apenas o arquivo `.env` (sem saída no terminal). Depois, inicie o servidor com `go run`.

```bash
cd backend
cp .env.example .env   # silencioso — confirme com: ls -la .env
go run ./cmd/api
```

**Atalho (raiz do projeto):** `make dev-backend` cria o `.env` automaticamente e inicia o backend.

Swagger UI: http://localhost:8080/swagger/index.html

### 2. Frontend Web

```bash
cd frontend
npm install
npm run dev
```

Acesse: http://localhost:5173

### 3. BFF Mobile (opcional — para app mobile)

```bash
# Certifique-se de que o backend está rodando
cd bff
cp .env.example .env   # dentro de bff/ — confirme com: ls -la .env
go run ./cmd/server
```

GraphQL endpoint: http://localhost:8081/graphql

### Comandos rápidos (raiz do projeto)

```bash
make dev-backend      # Inicia backend
make dev-bff          # Inicia BFF
make dev-frontend     # Instala deps e inicia frontend
make postgres         # Sobe PostgreSQL via Docker
make swagger          # Regenera documentação Swagger
make build-all        # Build de todos os serviços
```

---

## Configuração do Banco de Dados

O banco é configurado por variáveis de ambiente no `backend/.env`:

### SQLite (padrão — arquivo local)

```env
DB_DRIVER=sqlite
DB_DSN=./data/todos.db
```

### PostgreSQL

> Passo a passo completo (instalar Docker, subir container, configurar `.env`): **[docs/EXECUCAO_E_TESTES.md](docs/EXECUCAO_E_TESTES.md)** (seção 7).

Pré-requisito: **Docker Desktop instalado e em execução** (`docker info` sem erro).

```bash
# Subir PostgreSQL (na raiz do projeto)
docker compose up -d postgres
```

```env
DB_DRIVER=postgres
DB_DSN=host=localhost user=postgres password=postgres dbname=todos port=5432 sslmode=disable
```

### Como trocar de banco

1. Altere `DB_DRIVER` e `DB_DSN` no `.env`
2. Reinicie o backend

A abstração está em:
- `pkg/database/database.go` — factory de conexão por driver
- `internal/repository/todo_repository.go` — interface de repositório
- `internal/repository/gorm/todo_gorm.go` — implementação GORM (agnóstica ao driver)

Para adicionar **MySQL**, basta incluir `gorm.io/driver/mysql` e um novo `case` na factory.

---

## API REST — Backend

Base URL: `http://localhost:8080`

| Método | Endpoint            | Descrição          |
|--------|---------------------|--------------------|
| GET    | `/health`           | Health check       |
| GET    | `/swagger/index.html` | Documentação Swagger |
| GET    | `/api/v1/todos`     | Listar todos       |
| GET    | `/api/v1/todos/{id}`| Buscar por ID      |
| POST   | `/api/v1/todos`     | Criar todo         |
| PUT    | `/api/v1/todos/{id}`| Atualizar todo     |
| DELETE | `/api/v1/todos/{id}`| Remover todo       |

### Exemplos curl

```bash
# Criar
curl -X POST http://localhost:8080/api/v1/todos \
  -H "Content-Type: application/json" \
  -d '{"title":"Estudar Go","description":"Clean Architecture"}'

# Listar
curl http://localhost:8080/api/v1/todos

# Atualizar
curl -X PUT http://localhost:8080/api/v1/todos/{id} \
  -H "Content-Type: application/json" \
  -d '{"completed":true}'

# Remover
curl -X DELETE http://localhost:8080/api/v1/todos/{id}
```

---

## GraphQL — BFF Mobile

> GraphQL existe **somente no BFF**, dedicado ao app mobile. O frontend web consome REST diretamente.

Endpoint: `POST http://localhost:8081/graphql`

Schema disponível em: `GET http://localhost:8081/graphql/schema`

### Queries

```graphql
# Listar todos
query {
  todos {
    id
    title
    description
    completed
    createdAt
    updatedAt
  }
}

# Buscar por ID
query {
  todo(id: "uuid-aqui") {
    title
    completed
  }
}
```

### Mutations

```graphql
# Criar
mutation {
  createTodo(input: { title: "Comprar leite", description: "Supermercado" }) {
    id
    title
  }
}

# Atualizar
mutation {
  updateTodo(id: "uuid-aqui", input: { completed: true }) {
    id
    completed
  }
}

# Remover
mutation {
  deleteTodo(id: "uuid-aqui")
}
```

### Exemplo curl

```bash
curl -X POST http://localhost:8081/graphql \
  -H "Content-Type: application/json" \
  -d '{"query":"{ todos { id title completed } }"}'
```

---

## Frontend Web

- **Stack:** React 18, TypeScript, Vite
- **Comunicação:** REST direto com o backend (via proxy do Vite em dev)
- **Porta:** 5173

O proxy em `vite.config.ts` redireciona `/api/*` para `http://localhost:8080`, evitando problemas de CORS em desenvolvimento.

Para produção, configure `VITE_API_URL`:

```env
VITE_API_URL=https://api.seudominio.com/api/v1
```

---

## Decisões de Arquitetura

| Decisão | Motivo |
|---------|--------|
| **Clean Architecture no backend** | Separa domínio, aplicação e infraestrutura; facilita testes e troca de banco |
| **Interface de repositório** | Permite mockar persistência e trocar implementação sem alterar service |
| **GORM com multi-driver** | SQLite local para dev; PostgreSQL para produção — mesma codebase |
| **REST no backend, GraphQL no BFF** | Backend expõe contrato estável REST; BFF adapta para necessidades mobile (queries flexíveis, agregação futura) |
| **Frontend separado** | Deploy independente, equipes distintas, ciclo de release desacoplado |
| **Swagger no backend** | Documentação interativa da API REST para integradores |
| **Config via env** | 12-factor app; fácil deploy em Docker/K8s |

### Por que BFF + GraphQL para mobile?

- Mobile precisa de payloads enxutos (selecionar apenas campos necessários)
- BFF pode agregar dados de múltiplos serviços no futuro
- GraphQL evita over-fetching em conexões móveis
- Backend REST permanece simples e documentado via Swagger

---

## Testes

> Guia completo de execução e testes (manual + automatizado): **[docs/EXECUCAO_E_TESTES.md](docs/EXECUCAO_E_TESTES.md)**

```bash
# Backend
cd backend && go test ./...

# BFF
cd bff && go test ./...

# Todos (raiz)
make test
```

---

## Licença

MIT
