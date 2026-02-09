# API CRUD - Gerenciador de Tarefas

API RESTful desenvolvida em Go para gerenciamento de tarefas (tasks) com operações CRUD completas.

## 📋 Descrição

Esta API permite criar, listar, atualizar e deletar tarefas com suporte a filtros, paginação e ordenação. Desenvolvida seguindo princípios de Clean Architecture com separação de responsabilidades e injeção de dependências.

## ✨ Funcionalidades

- ✅ Criar tarefas com título, descrição, status, prioridade, data de vencimento e tags
- 📋 Listar todas as tarefas com filtros e paginação
- 🔍 Buscar tarefa por ID
- ✏️ Atualizar tarefas existentes
- 🗑️ Deletar tarefas
- 🔎 Filtrar por status e prioridade
- 📊 Ordenação personalizável
- 📄 Paginação de resultados

## 🛠️ Tecnologias Utilizadas

- **Go 1.24** - Linguagem de programação
- **Gin** - Framework web
- **PostgreSQL** - Banco de dados
- **pgx/v5** - Driver PostgreSQL de alta performance
- **Viper** - Gerenciamento de configurações
- **Logrus** - Sistema de logging
- **Validator/v10** - Validação de dados

## 📁 Estrutura do Projeto

```
api-crud/
├── cmd/
│   └── api/
│       └── main.go              # Entry point da aplicação
├── env/
│   └── .env.example             # Exemplo de variáveis de ambiente
├── internal/
│   ├── api/
│   │   ├── router.go           # Configuração do router
│   │   └── v1/
│   │       └── routes.go       # Rotas da API v1
│   └── container/
│       └── container.go        # Container de dependências
├── pkg/
│   ├── dependency/             # Helpers e utilitários
│   │   ├── dependency.go
│   │   ├── helper/
│   │   │   ├── env/           # Gerenciamento de variáveis de ambiente
│   │   │   ├── http/          # Manipulação de HTTP
│   │   │   ├── logger/        # Sistema de logs
│   │   │   ├── router/        # Configuração do router
│   │   │   ├── server/        # Servidor HTTP
│   │   │   └── validator/     # Validação de schemas
│   │   └── service/
│   │       └── pgx/           # Serviço de conexão PostgreSQL
│   ├── domain/
│   │   └── task/              # Domínio de tarefas
│   │       ├── handler.go     # Handlers HTTP
│   │       ├── schemas.go     # Estruturas de dados
│   │       ├── service.go     # Lógica de negócio
│   │       ├── utils.go       # Funções auxiliares
│   │       └── validator.go   # Validações específicas
│   └── module/
│       └── task/
│           └── task.go        # Operações de banco de dados
└── go.mod
```

## ⚙️ Configuração

### Pré-requisitos

- Go 1.24 ou superior
- PostgreSQL 12 ou superior

### Variáveis de Ambiente

Crie um arquivo `.env` na pasta `env/` baseado no `.env.example`:

```env
GIN_MODE=debug                    # debug ou release
GO_ENV=development                # development ou production
PORT=8000                         # Porta do servidor
DB_USER=seu_usuario               # Usuário do PostgreSQL
DB_HOST=localhost                 # Host do banco de dados
DB_PORT=5432                      # Porta do PostgreSQL
DB_PASSWORD=sua_senha             # Senha do banco de dados
DB_POOL_MAX_OPEN=25              # Número máximo de conexões
DB_DATABASE=seu_database          # Nome do banco de dados
```

## 🚀 Como Executar

### 1. Clone o repositório

```bash
git clone https://github.com/gui-sc/api-crud.git
cd api-crud
```

### 2. Instale as dependências

```bash
go mod download
```

### 3. Configure as variáveis de ambiente

```bash
cp env/.env.example env/.env
# Edite o arquivo env/.env com suas configurações
```

### 4. Execute a aplicação

```bash
go run cmd/api/main.go
```

A API estará disponível em `http://localhost:8000`

## 📡 Endpoints da API

### Base URL

```
http://localhost:8000/v1
```

### Tarefas

#### Criar Tarefa

```http
POST /v1/tasks
Content-Type: application/json

{
  "title": "Finalizar projeto",
  "description": "Concluir implementação da API",
  "status": 0,
  "priority": 2,
  "dueDate": "2026-02-15",
  "tags": ["backend", "api", "go"]
}
```

**Status:**

- `0` - TODO
- `1` - DOING
- `2` - DONE

**Prioridade:**

- `0` - LOW
- `1` - MEDIUM
- `2` - HIGH

#### Listar Tarefas

```http
GET /v1/tasks?page=1&limit=10&status=0&priority=2&order=created_at&sort=DESC
```

**Query Parameters:**

- `page` - Número da página (obrigatório com limit)
- `limit` - Itens por página (obrigatório com page)
- `status` - Filtrar por status (0, 1 ou 2)
- `priority` - Filtrar por prioridade (0, 1 ou 2)
- `order` - Campo para ordenação (ex: created_at, title, due_date)
- `sort` - Direção da ordenação (ASC ou DESC)

#### Buscar Tarefa por ID

```http
GET /v1/tasks/:id
```

#### Atualizar Tarefa

```http
PATCH /v1/tasks/:id
Content-Type: application/json

{
  "title": "Título atualizado",
  "description": "Descrição atualizada",
  "status": 1,
  "priority": 1,
  "dueDate": "2026-02-20",
  "tags": ["backend", "api"]
}
```

#### Deletar Tarefa

```http
DELETE /v1/tasks/:id
```

## 📝 Exemplos de Uso

### Criar uma tarefa

```bash
curl -X POST http://localhost:8000/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Estudar Go",
    "description": "Aprender conceitos avançados",
    "status": 0,
    "priority": 2,
    "dueDate": "2026-03-01",
    "tags": ["estudo", "programação"]
  }'
```

### Listar tarefas com filtros

```bash
curl "http://localhost:8000/v1/tasks?status=0&priority=2&page=1&limit=10&order=due_date&sort=ASC"
```

### Buscar tarefa específica

```bash
curl http://localhost:8000/v1/tasks/1
```

### Atualizar tarefa

```bash
curl -X PATCH http://localhost:8000/v1/tasks/1 \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Estudar Go - Atualizado",
    "status": 1,
    "priority": 1,
    "dueDate": "2026-03-05",
    "tags": ["estudo", "golang"]
  }'
```

### Deletar tarefa

```bash
curl -X DELETE http://localhost:8000/v1/tasks/1
```

## 🎯 Modelo de Dados

### Task (Tarefa)

```go
type Task struct {
    ID          int64     // ID único da tarefa
    Title       string    // Título da tarefa (obrigatório)
    Description string    // Descrição detalhada (opcional)
    Status      Status    // Status: TODO, DOING, DONE
    Priority    Priority  // Prioridade: LOW, MEDIUM, HIGH
    DueDate     time.Time // Data de vencimento (obrigatório)
    Tags        []string  // Tags associadas (obrigatório)
    CreatedAt   time.Time // Data de criação
    UpdatedAt   time.Time // Data de atualização
}
```

## 🧪 Estrutura de Resposta

### Sucesso

```json
{
  "status": 200,
  "data": {
    "message": {
      "Body": { ... }
    }
  }
}
```

### Erro

```json
{
    "status": 400,
    "error": {
        "message": "Mensagem de erro"
    }
}
```

## 🏗️ Arquitetura

O projeto segue princípios de Clean Architecture:

- **cmd/**: Ponto de entrada da aplicação
- **internal/**: Código específico da aplicação (não reutilizável)
- **pkg/**: Código reutilizável e bibliotecas
- **domain/**: Lógica de negócio e handlers
- **module/**: Operações de banco de dados
- **dependency/**: Helpers e serviços compartilhados

## 📦 Dependências Principais

```go
require (
    github.com/gin-gonic/gin v1.11.0
    github.com/go-playground/validator/v10 v10.27.0
    github.com/jackc/pgx/v5 v5.8.0
    github.com/sirupsen/logrus v1.9.4
    github.com/spf13/viper v1.21.0
)
```

## 🤝 Contribuindo

Contribuições são bem-vindas! Sinta-se à vontade para abrir issues e pull requests.

## 📄 Licença

Este projeto está sob a licença MIT.

## 👤 Autor

**gui-sc**

---

⭐ Se este projeto foi útil para você, considere dar uma estrela no repositório!
