# Guia de Execução e Testes

Este documento descreve como subir o projeto localmente e validar o código — tanto via **testes automatizados** quanto via **testes manuais** (API, interface web e GraphQL).

---

## Sumário

1. [Pré-requisitos](#pré-requisitos)
2. [Fluxo rápido (SQLite — padrão)](#fluxo-rápido-sqlite--padrão)
3. [Visão rápida dos serviços](#visão-rápida-dos-serviços)
4. [Configuração inicial](#1-configuração-inicial)
5. [Executar o projeto](#2-executar-o-projeto)
6. [Testes automatizados](#3-testes-automatizados)
7. [Testes manuais — API REST](#4-testes-manuais--api-rest)
8. [Testes manuais — Frontend web](#5-testes-manuais--frontend-web)
9. [Testes manuais — GraphQL (BFF)](#6-testes-manuais--graphql-bff)
10. [Usar PostgreSQL com Docker (opcional)](#7-usar-postgresql-com-docker-opcional)
11. [Build de produção](#8-build-de-produção-validação)
12. [Solução de problemas](#9-solução-de-problemas)
13. [Referência rápida de comandos](#referência-rápida-de-comandos)

---

## Pré-requisitos

> Instalação detalhada por plataforma, portas e checklist de verificação: **[docs/PRE_REQUISITOS.md](PRE_REQUISITOS.md)**

| Ferramenta   | Versão mínima | Obrigatório |
|--------------|---------------|-------------|
| Go           | 1.25+         | Sim         |
| Node.js      | 18+           | Sim (frontend) |
| npm          | (incluso no Node) | Sim (frontend) |
| Git + Make   | —             | Sim         |
| Docker       | —             | Apenas para PostgreSQL (seção 7) |
| swag         | latest        | Opcional (regenerar Swagger) |

Verifique as versões instaladas:

```bash
go version
node --version
npm --version
```

---

## Fluxo rápido (SQLite — padrão)

Caminho mínimo para subir o projeto **sem Docker**:

```bash
# 1. Entre na raiz do repositório
cd crud   # ou o nome da pasta onde você clonou

# 2. Suba o backend (cria .env automaticamente se não existir)
make dev-backend

# 3. Em outro terminal — suba o frontend
make dev-frontend

# 4. Valide
curl http://localhost:8080/health
# Abra http://localhost:5173 no navegador
```

> O `make dev-backend` **dispensa** o `cp .env.example .env` manual — veja a [seção 1](#1-configuração-inicial) se preferir configurar passo a passo.

---

## Visão rápida dos serviços

| Serviço   | Porta | Obrigatório para testar |
|-----------|-------|-------------------------|
| Backend   | 8080  | Sim                     |
| Frontend  | 5173  | Para testar a UI web    |
| BFF       | 8081  | Para testar GraphQL (mobile) |
| PostgreSQL| 5432  | Apenas se trocar do SQLite (seção 7) |

---

## 1. Configuração inicial

Clone o repositório e entre na **pasta raiz** do monorepo:

```bash
cd crud   # ou o nome da pasta onde você clonou o repositório
```

### Backend

> **Importante:** o comando `cp` **não inicia o servidor** — ele apenas cria o arquivo de configuração `.env`. O comando também **não imprime nada** no terminal quando funciona (comportamento normal do `cp`).

Execute **dentro da pasta `backend/`** (não na raiz do projeto):

```bash
cd backend
cp .env.example .env
```

Confirme que o arquivo foi criado:

```bash
ls -la .env
# ou: cat .env
```

> **Atalho:** na raiz do projeto, `make dev-backend` copia o `.env.example` automaticamente (se ainda não existir) **e já inicia o backend** — dispensa o `cp` manual.

O `.env` padrão usa **SQLite** (arquivo local, sem Docker):

```env
SERVER_PORT=8080
SERVER_HOST=0.0.0.0
DB_DRIVER=sqlite
DB_DSN=./data/todos.db
```

### BFF (opcional)

A partir da raiz do projeto, entre em `bff/`:

```bash
cd bff
cp .env.example .env
ls -la .env   # confirma que o arquivo existe
```

Conteúdo esperado do `.env`:

```env
BFF_PORT=8081
BFF_HOST=0.0.0.0
BACKEND_URL=http://localhost:8080
```

### Frontend (opcional)

O frontend usa proxy do Vite em desenvolvimento — **não é necessário** criar `.env` para testes locais básicos.

---

## 2. Executar o projeto

### Opção A — Comandos Make (recomendado)

Na **raiz do projeto**, abra terminais separados para cada serviço:

```bash
# Terminal 1 — Backend (obrigatório)
make dev-backend

# Terminal 2 — Frontend web
make dev-frontend

# Terminal 3 — BFF GraphQL (opcional)
make dev-bff
```

Os targets `dev-backend` e `dev-bff` copiam o `.env.example` automaticamente se o `.env` ainda não existir.

### Opção B — Comandos manuais

Requer o `.env` criado na [seção 1](#1-configuração-inicial) (ou use a Opção A).

**Backend:**

```bash
cd backend
go run ./cmd/api
```

**Frontend:**

```bash
cd frontend
npm install
npm run dev
```

**BFF:**

```bash
cd bff
go run ./cmd/server
```

### Verificar se subiu corretamente

```bash
# Health check do backend
curl http://localhost:8080/health

# Resposta esperada: status OK
```

| URL | Descrição |
|-----|-----------|
| http://localhost:8080/swagger/index.html | Documentação interativa da API REST |
| http://localhost:5173 | Interface web (Todo List) |
| http://localhost:8081/graphql | Endpoint GraphQL (BFF) |
| http://localhost:8081/graphql/schema | Schema GraphQL |

---

## 3. Testes automatizados

### Rodar todos os testes (raiz)

```bash
make test
```

### Backend

```bash
cd backend
go test ./...
```

Com saída detalhada:

```bash
cd backend
go test ./... -v
```

**Testes existentes** (`internal/service/todo_service_test.go`):

- `TestTodoService_CreateAndGet` — cria e busca um todo
- `TestTodoService_CreateEmptyTitle` — valida título vazio

### BFF

```bash
cd bff
go test ./...
```

> Atualmente o BFF não possui arquivos de teste; o comando confirma que o projeto compila sem erros.

### Teste de um pacote específico

```bash
cd backend
go test ./internal/service/ -v
```

---

## 4. Testes manuais — API REST

Com o backend rodando em `http://localhost:8080`:

### Criar um todo

```bash
curl -X POST http://localhost:8080/api/v1/todos \
  -H "Content-Type: application/json" \
  -d '{"title":"Estudar Go","description":"Clean Architecture"}'
```

Resposta esperada: `201 Created` com o objeto todo (inclui `id`, `createdAt`, etc.).

### Listar todos

```bash
curl http://localhost:8080/api/v1/todos
```

### Buscar por ID

Substitua `{id}` pelo UUID retornado na criação:

```bash
curl http://localhost:8080/api/v1/todos/{id}
```

### Atualizar (marcar como concluído)

```bash
curl -X PUT http://localhost:8080/api/v1/todos/{id} \
  -H "Content-Type: application/json" \
  -d '{"completed":true}'
```

### Remover

```bash
curl -X DELETE http://localhost:8080/api/v1/todos/{id}
```

### Swagger UI

Acesse http://localhost:8080/swagger/index.html para testar todos os endpoints pela interface.

---

## 5. Testes manuais — Frontend web

1. Inicie o **backend** (`make dev-backend`)
2. Inicie o **frontend** (`make dev-frontend`)
3. Abra http://localhost:5173

**Checklist na interface:**

- [ ] Adicionar uma nova tarefa pelo formulário
- [ ] Ver a tarefa na lista
- [ ] Marcar/desmarcar como concluída
- [ ] Editar título ou descrição
- [ ] Remover uma tarefa
- [ ] Recarregar a página e confirmar que os dados persistem (SQLite)

O Vite redireciona `/api/*` para `http://localhost:8080`, evitando problemas de CORS em desenvolvimento.

---

## 6. Testes manuais — GraphQL (BFF)

Requer **backend** e **BFF** rodando.

### Listar todos

```bash
curl -X POST http://localhost:8081/graphql \
  -H "Content-Type: application/json" \
  -d '{"query":"{ todos { id title description completed } }"}'
```

### Criar todo

```bash
curl -X POST http://localhost:8081/graphql \
  -H "Content-Type: application/json" \
  -d '{"query":"mutation { createTodo(input: { title: \"Comprar leite\", description: \"Supermercado\" }) { id title } }"}'
```

### Atualizar todo

```bash
curl -X POST http://localhost:8081/graphql \
  -H "Content-Type: application/json" \
  -d '{"query":"mutation { updateTodo(id: \"UUID-AQUI\", input: { completed: true }) { id completed } }"}'
```

### Remover todo

```bash
curl -X POST http://localhost:8081/graphql \
  -H "Content-Type: application/json" \
  -d '{"query":"mutation { deleteTodo(id: \"UUID-AQUI\") }"}'
```

---

## 7. Usar PostgreSQL com Docker (opcional)

Por padrão o projeto usa **SQLite** — Docker **não é necessário** para começar. Use esta seção apenas se quiser trocar para PostgreSQL.

> Instalação detalhada do Docker por plataforma: **[docs/PRE_REQUISITOS.md](PRE_REQUISITOS.md)** (seção Docker).

### 7.1. Antes de rodar o Docker

Siga estes passos **na ordem** antes de `make postgres` ou `docker compose`:

| # | Passo | Comando / ação |
|---|-------|----------------|
| 1 | Instalar Docker Desktop | https://www.docker.com/products/docker-desktop/ (macOS/Windows) ou [Docker Engine](https://docs.docker.com/engine/install/) (Linux) |
| 2 | Iniciar Docker Desktop | Abra o app e aguarde status **Running** (1–2 min na primeira vez) |
| 3 | Verificar daemon ativo | `docker --version` · `docker compose version` · `docker info` |
| 4 | Ir para a raiz do projeto | `cd crud` · `ls docker-compose.yml` |
| 5 | Liberar porta 5432 | `lsof -i :5432` (deve estar vazio) |

**Passo 2 — detalhe:** se pular a abertura do Docker Desktop, comandos como `docker compose up` falham com *"Cannot connect to the Docker daemon"*.

**Passo 3 — detalhe:** se `docker info` retornar erro de conexão, volte ao passo 2.

**Passo 5 — detalhe:** se a porta estiver ocupada, encerre o processo ou pare o container conflitante antes de continuar.

---

### 7.2. Subir o PostgreSQL

Com o Docker ativo e na **raiz** do projeto:

```bash
make postgres
# ou: docker compose up -d postgres
```

Na **primeira execução**, o Docker baixa a imagem `postgres:16-alpine` — pode demorar alguns minutos.

Confirme que o container está rodando:

```bash
docker compose ps
# STATUS deve ser "running"

docker compose logs postgres --tail 20
# aguarde: "database system is ready to accept connections"
```

---

### 7.3. Configurar o backend

Altere `backend/.env` (não existe `.env` na raiz):

```env
DB_DRIVER=postgres
DB_DSN=host=localhost user=postgres password=postgres dbname=todos port=5432 sslmode=disable
```

Esses valores correspondem ao `docker-compose.yml` (`POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`).

---

### 7.4. Reiniciar o backend

Se o backend já estava rodando com SQLite, **pare e suba de novo** para carregar o novo `.env`:

```bash
# Na raiz
make dev-backend

# Ou manualmente
cd backend && go run ./cmd/api
```

O GORM cria as tabelas automaticamente na primeira conexão.

Valide:

```bash
curl http://localhost:8080/health
curl http://localhost:8080/api/v1/todos
```

---

### 7.5. Parar o PostgreSQL

Quando não precisar mais do container:

```bash
# Na raiz do projeto
docker compose down

# Remover também o volume de dados (apaga o banco):
docker compose down -v
```

Para voltar ao SQLite, restaure no `backend/.env`:

```env
DB_DRIVER=sqlite
DB_DSN=./data/todos.db
```

Reinicie o backend após a alteração.

---

## 8. Build de produção (validação)

Confirma que todos os serviços compilam sem erro:

```bash
make build-all
```

Binários gerados:

- `backend/bin/api`
- `bff/bin/bff`
- `frontend/dist/` (assets estáticos)

---

## 9. Solução de problemas

### `cp .env.example .env` — "nada aconteceu"

| Sintoma | Causa | Solução |
|---------|-------|---------|
| Nenhuma saída no terminal | Comportamento normal — `cp` é silencioso em caso de sucesso | Verifique com `ls -la .env` dentro de `backend/` ou `bff/` |
| `No such file or directory` | Comando executado na **raiz** do projeto (não existe `.env.example` lá) | Entre na pasta correta: `cd backend` ou `cd bff` |
| Arquivo existe mas app não sobe | `cp` só cria configuração; falta iniciar o serviço | Rode `go run ./cmd/api` (em `backend/`) ou `make dev-backend` (na raiz) |

### Porta já em uso

```bash
# macOS/Linux — verificar processo na porta 8080
lsof -i :8080
```

Encerre o processo ou altere `SERVER_PORT` no `backend/.env`.

### Frontend não carrega dados

- Confirme que o backend está rodando: `curl http://localhost:8080/health`
- Verifique o console do navegador (F12 → Network) por erros em `/api/v1/todos`

### BFF retorna erro ao chamar GraphQL

- Confirme que o backend está acessível em `http://localhost:8080`
- Verifique `BACKEND_URL` no `bff/.env`

### Erro ao conectar no banco SQLite

O diretório `./data/` é criado automaticamente. Se houver permissão negada, crie manualmente:

```bash
mkdir -p backend/data
```

### Docker / PostgreSQL

| Sintoma | Causa | Solução |
|---------|-------|---------|
| `Cannot connect to the Docker daemon` | Docker Desktop não está aberto ou daemon parado | Abra o Docker Desktop e aguarde ficar *Running*; teste com `docker info` |
| `No such file: docker-compose.yml` | Comando executado fora da raiz do projeto | `cd` para a pasta que contém `docker-compose.yml` |
| Porta 5432 já em uso | Outro PostgreSQL local ou container | `lsof -i :5432` e encerre o processo, ou pare o container conflitante |
| Backend não conecta ao Postgres | `.env` ainda aponta para SQLite | Altere `DB_DRIVER` e `DB_DSN` em `backend/.env` e **reinicie** o backend |
| Container sobe mas backend falha | Postgres ainda inicializando | Aguarde `docker compose logs postgres` mostrar *ready to accept connections* |
| Quero voltar para SQLite | — | Restaure `DB_DRIVER=sqlite` e `DB_DSN=./data/todos.db` no `backend/.env`; opcional: `docker compose down` |

### Dependências Go desatualizadas

```bash
cd backend && go mod tidy
cd bff && go mod tidy
```

### Dependências npm

```bash
cd frontend && rm -rf node_modules && npm install
```

---

## Referência rápida de comandos

| Comando | Onde executar | Descrição |
|---------|---------------|-----------|
| `make dev-backend` | Raiz | Cria `.env` se necessário e sobe o backend |
| `make dev-frontend` | Raiz | Instala deps e sobe o frontend |
| `make dev-bff` | Raiz | Cria `.env` se necessário e sobe o BFF |
| `make test` | Raiz | Roda testes do backend e BFF |
| `make postgres` | Raiz | Sobe PostgreSQL via Docker (requer seção 7.1) |
| `make build-all` | Raiz | Compila todos os serviços |
| `make swagger` | Raiz | Regenera documentação Swagger |
| `cp .env.example .env` | `backend/` ou `bff/` | Cria arquivo de configuração (silencioso) |
| `docker compose ps` | Raiz | Verifica status do container Postgres |
| `docker compose down` | Raiz | Para o container Postgres |

Para arquitetura, diagramas e decisões de design, consulte o [README principal](../README.md).
