# Pré-requisitos

Este documento lista tudo que você precisa instalar e configurar **antes** de executar ou testar o projeto Todo List.

Para subir os serviços e rodar testes, consulte o [Guia de Execução e Testes](EXECUCAO_E_TESTES.md).

---

## Sumário

1. [Visão geral](#visão-geral)
2. [Requisitos de sistema](#requisitos-de-sistema)
3. [Ferramentas obrigatórias](#ferramentas-obrigatórias)
4. [Ferramentas opcionais](#ferramentas-opcionais)
5. [Portas utilizadas](#portas-utilizadas)
6. [Instalação por plataforma](#instalação-por-plataforma)
7. [Verificação do ambiente](#verificação-do-ambiente)
8. [O que instalar para cada cenário](#o-que-instalar-para-cada-cenário)
9. [Problemas comuns na instalação](#problemas-comuns-na-instalação)

---

## Visão geral

O projeto é um monorepo com três serviços:

| Serviço  | Linguagem / Stack      | Pré-requisito principal |
|----------|------------------------|-------------------------|
| Backend  | Go + Chi + GORM        | Go                      |
| BFF      | Go + GraphQL           | Go                      |
| Frontend | React + Vite + TypeScript | Node.js + npm       |

O banco padrão é **SQLite** (arquivo local) — não exige instalação de banco de dados nem Docker para começar.

---

## Requisitos de sistema

| Item            | Mínimo recomendado |
|-----------------|--------------------|
| Sistema operacional | macOS, Linux ou Windows (WSL2 recomendado no Windows) |
| Memória RAM     | 4 GB               |
| Espaço em disco | ~500 MB (código + dependências Go/Node) |
| Acesso à internet | Necessário na primeira execução (download de módulos Go e pacotes npm) |

---

## Ferramentas obrigatórias

### Go

| Detalhe | Valor |
|---------|-------|
| Versão mínima | **1.25** (backend) |
| Usado por | Backend e BFF |
| Download | https://go.dev/dl/ |

O módulo do backend declara `go 1.25` no `go.mod`. Use essa versão ou superior para evitar erros de compilação.

**Instalação:**

```bash
# macOS (Homebrew)
brew install go

# Linux (exemplo Ubuntu/Debian)
sudo apt update && sudo apt install golang-go

# Ou baixe o instalador em https://go.dev/dl/
```

**Verificação:**

```bash
go version
# Esperado: go version go1.25.x ...
```

---

### Git

| Detalhe | Valor |
|---------|-------|
| Versão | Qualquer versão recente |
| Usado para | Clonar o repositório |
| Download | https://git-scm.com/ |

```bash
git --version
```

---

### Node.js e npm

| Detalhe | Valor |
|---------|-------|
| Node.js mínimo | **18+** (recomendado: 20 LTS) |
| npm | Incluso na instalação do Node.js |
| Usado por | Frontend web |
| Download | https://nodejs.org/ |

O frontend usa Vite 5, React 18 e TypeScript 5 — compatíveis com Node 18+.

**Instalação:**

```bash
# macOS (Homebrew)
brew install node

# Linux (via nvm — recomendado)
curl -o- https://raw.githubusercontent.com/nvm-sh/nvm/v0.39.7/install.sh | bash
nvm install 20
nvm use 20

# Windows
# Baixe o instalador LTS em https://nodejs.org/
```

**Verificação:**

```bash
node --version   # v18.x.x ou superior
npm --version    # 9.x.x ou superior
```

---

### Make

| Detalhe | Valor |
|---------|-------|
| Usado para | Comandos do monorepo (`make dev-backend`, `make test`, etc.) |
| macOS/Linux | Já incluído na maioria dos sistemas |
| Windows | Use WSL2 ou instale via Chocolatey: `choco install make` |

```bash
make --version
```

> Se o `make` não estiver disponível, você pode executar os comandos manualmente — veja o [Guia de Execução e Testes](EXECUCAO_E_TESTES.md).

---

## Ferramentas opcionais

### Docker e Docker Compose

| Detalhe | Valor |
|---------|-------|
| Quando usar | Apenas se quiser testar com **PostgreSQL** em vez de SQLite |
| Download | https://www.docker.com/products/docker-desktop/ |

```bash
docker --version
docker compose version
```

Com Docker instalado, suba o PostgreSQL com:

```bash
make postgres
# ou: docker compose up -d postgres
```

---

### swag (Swagger generator)

| Detalhe | Valor |
|---------|-------|
| Quando usar | Para **regenerar** a documentação Swagger do backend |
| Instalação | `go install github.com/swaggo/swag/cmd/swag@latest` |

```bash
swag --version
make swagger   # na raiz do projeto
```

> A documentação Swagger já vem gerada em `backend/docs/`. Você **não precisa** do swag para executar o projeto.

---

### curl

| Detalhe | Valor |
|---------|-------|
| Quando usar | Testes manuais da API REST e GraphQL via terminal |
| macOS/Linux | Geralmente já instalado |
| Windows | Disponível no PowerShell 7+ ou via WSL |

```bash
curl --version
```

---

## Portas utilizadas

Certifique-se de que estas portas estejam **livres** no seu ambiente local:

| Porta | Serviço    | Protocolo |
|-------|------------|-----------|
| 8080  | Backend REST | HTTP    |
| 8081  | BFF GraphQL  | HTTP    |
| 5173  | Frontend Vite | HTTP   |
| 5432  | PostgreSQL (opcional) | TCP |

Verificar se uma porta está em uso (macOS/Linux):

```bash
lsof -i :8080
lsof -i :5173
```

---

## Instalação por plataforma

### macOS

```bash
# Homebrew (https://brew.sh)
brew install go node git

# Verificar
go version && node --version && git --version && make --version
```

### Linux (Ubuntu/Debian)

```bash
# Go — preferir versão oficial em https://go.dev/dl/
sudo apt update
sudo apt install -y git make curl

# Node via nvm
curl -o- https://raw.githubusercontent.com/nvm-sh/nvm/v0.39.7/install.sh | bash
source ~/.bashrc
nvm install 20

# Go 1.25+ — baixe e extraia em /usr/local/go
# https://go.dev/doc/install
```

### Windows

Recomenda-se **WSL2** (Ubuntu) para melhor compatibilidade com Make e scripts do projeto.

Alternativa nativa:

1. Instale [Go](https://go.dev/dl/) (1.25+)
2. Instale [Node.js LTS](https://nodejs.org/)
3. Instale [Git for Windows](https://git-scm.com/download/win)
4. Use PowerShell ou Git Bash para os comandos

---

## Verificação do ambiente

Execute este checklist na raiz do projeto após instalar as ferramentas:

```bash
# 1. Versões
go version          # go1.25+
node --version      # v18+
npm --version
git --version
make --version

# 2. Dependências Go (backend)
cd backend && go mod download && cd ..

# 3. Dependências Go (BFF)
cd bff && go mod download && cd ..

# 4. Dependências npm (frontend)
cd frontend && npm install && cd ..
```

Se todos os comandos acima concluírem sem erro, o ambiente está pronto.

---

## O que instalar para cada cenário

| Cenário | Ferramentas necessárias |
|---------|-------------------------|
| Rodar apenas o backend (API REST) | Go, Git |
| Rodar backend + frontend web | Go, Node.js, npm, Git, Make |
| Rodar stack completa (backend + frontend + BFF) | Go, Node.js, npm, Git, Make |
| Testes automatizados (`make test`) | Go |
| Usar PostgreSQL | Go + Docker |
| Regenerar Swagger | Go + swag |
| Testes manuais via terminal | curl (recomendado) |

---

## Problemas comuns na instalação

### `go: go.mod requires go >= 1.25`

Instale ou atualize o Go para a versão 1.25 ou superior:

```bash
go version
# Se inferior a 1.25, baixe em https://go.dev/dl/
```

---

### `command not found: make`

**macOS:** instale Xcode Command Line Tools:

```bash
xcode-select --install
```

**Windows:** use WSL2 ou execute os comandos equivalentes manualmente (sem `make`).

---

### Erro de permissão ao instalar pacotes npm

Evite usar `sudo npm install`. Se necessário, configure um prefixo local:

```bash
mkdir ~/.npm-global
npm config set prefix '~/.npm-global'
export PATH=~/.npm-global/bin:$PATH
```

---

### Módulos Go não baixam (proxy/firewall)

Configure o proxy Go, se estiver atrás de firewall corporativo:

```bash
go env -w GOPROXY=https://proxy.golang.org,direct
```

---

### SQLite — CGO no macOS

O driver SQLite (`github.com/mattn/go-sqlite3`) usa CGO. No macOS, certifique-se de ter as Command Line Tools instaladas:

```bash
xcode-select --install
```

---

## Próximos passos

Com os pré-requisitos instalados e verificados:

1. **[Guia de Execução e Testes](EXECUCAO_E_TESTES.md)** — subir os serviços e testar o código
2. **[README principal](../README.md)** — arquitetura, diagramas e referência da API
