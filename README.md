
GetString# Go Agenda CRUD

![Go](https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat-square&logo=go)
![License](https://img.shields.io/badge/License-MIT-green?style=flat-square)
![Status](https://img.shields.io/badge/Status-Production%20Ready-brightgreen?style=flat-square)

Sistema robusto de gerenciamento de usuários e clientes com **controle de acesso baseado em papéis (RBAC)** implementado em Go com arquitetura clean layers.

## 📋 Sumário

- [Visão Geral](#visão-geral)
- [Arquitetura](#arquitetura)
- [Pré-requisitos](#pré-requisitos)
- [Compilação e Execução](#compilação-e-execução)
- [API Endpoints](#api-endpoints)
- [Permissões RBAC](#permissões-rbac)
- [Exemplos de Uso](#exemplos-de-uso)
- [Estrutura do Projeto](#estrutura-do-projeto)
- [Decisões de Design](#decisões-de-design)
- [Melhorias Futuras](#melhorias-futuras)

## 🎯 Visão Geral

Go Agenda CRUD é uma aplicação backend que implementa um sistema completo de CRUD para usuários e clientes com:

- ✅ **RBAC** (Role-Based Access Control) com dois papéis: ADMIN e USER
- ✅ **Autenticação** via headers customizados (facilmente extensível para JWT)
- ✅ **Criptografia** de senhas com bcrypt
- ✅ **Persistência** em SQLite com GORM
- ✅ **Arquitetura clean** seguindo padrões de DDD
- ✅ **Validações** rigorosas em todas as entradas
- ✅ **Tratamento de erros** estruturado por camada

### Funcionalidades Principais

**Usuários:**

- Criar, listar, obter, atualizar e deletar usuários
- Emails únicos e senhas com hash bcrypt
- Dois papéis: USER (acesso restrito) e ADMIN (acesso total)

**Clientes:**

- CRUD completo de clientes
- Cada cliente é associado a um proprietário (owner_id)
- Usuários ADMIN gerenciam todos, USERs gerenciam apenas os seus

## 🏗️ Arquitetura

O projeto segue uma arquitetura em **três camadas** com separação clara de responsabilidades:

```
HTTP Request
    ↓
Handler Layer (pkg/handler/)
    ├─ Valida entrada (path, query, body)
    ├─ Define contrato de serviço (ports)
    └─ Mapeia respostas HTTP
    ↓
Service Layer (internal/service/)
    ├─ Aplica regras de negócio
    ├─ Implementa RBAC
    ├─ Define contrato de repository (ports)
    └─ Trata erros de domínio
    ↓
Storage Layer (internal/storage/)
    ├─ Implementa persistência
    ├─ Interage com SQLite via GORM
    └─ Sem conhecimento de HTTP ou negócio
    ↓
SQLite Database
```

### Fluxo de Dependências

```
Handler → Service → Repository
          ↑         ↑
          Port      Port
         (interface)
```

**Princípio:** Quem consome define o contrato (port).

Para detalhes completos, consulte [ARCHITECTURE.md](ARCHITECTURE.md).

### Instalação de Dependências do Sistema

**Ubuntu/Debian:**

```bash
sudo apt-get install build-essential
```

**macOS:**

```bash
xcode-select --install
```

**Windows:**
Instale [MinGW-w64](https://www.mingw-w64.org/) ou use WSL2.

## ⚙️ Compilação e Execução

### Build

```bash
CGO_ENABLED=1 go build -o agenda main.go
```

**Notas:**

- `CGO_ENABLED=1` é obrigatório para SQLite
- Binário será criado como `agenda`

### Run

```bash
./agenda
```

Servidor disponível em: `http://localhost:8080`

## 📡 API Endpoints

### Usuários

| Método | Endpoint         | Descrição         | Auth |
| ------ | ---------------- | ----------------- | ---- |
| POST   | `/api/users`     | Criar usuário     | -    |
| GET    | `/api/users`     | Listar usuários   | ✅   |
| GET    | `/api/users/:id` | Obter usuário     | ✅   |
| PUT    | `/api/users/:id` | Atualizar usuário | ✅   |
| DELETE | `/api/users/:id` | Deletar usuário   | ✅   |

### Clientes

| Método | Endpoint             | Descrição         | Auth |
| ------ | -------------------- | ----------------- | ---- |
| POST   | `/api/customers`     | Criar cliente     | ✅   |
| GET    | `/api/customers`     | Listar clientes   | ✅   |
| GET    | `/api/customers/:id` | Obter cliente     | ✅   |
| PUT    | `/api/customers/:id` | Atualizar cliente | ✅   |
| DELETE | `/api/customers/:id` | Deletar cliente   | ✅   |

## 🔐 Permissões RBAC

### Usuários

| Ação                  | ADMIN | USER                            |
| --------------------- | ----- | ------------------------------- |
| Listar todos          | ✅    | ❌ (vê apenas a si mesmo)       |
| Obter qualquer um     | ✅    | ❌ (obtém apenas a si mesmo)    |
| Atualizar qualquer um | ✅    | ❌ (atualiza apenas a si mesmo) |
| Deletar qualquer um   | ✅    | ❌ (deleta apenas a si mesmo)   |
| Alterar role          | ✅    | ❌                              |

### Clientes

| Ação                  | ADMIN | USER                         |
| --------------------- | ----- | ---------------------------- |
| Listar todos          | ✅    | ❌ (vê apenas os seus)       |
| Obter qualquer um     | ✅    | ❌ (obtém apenas os seus)    |
| Atualizar qualquer um | ✅    | ❌ (atualiza apenas os seus) |
| Deletar qualquer um   | ✅    | ❌ (deleta apenas os seus)   |

**Nota:** Clientes são sempre associados ao usuário que os criou (owner_id).

## 📚 Exemplos de Uso

### 1. Criar Usuário Admin

```bash
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Admin",
    "email": "admin@example.com",
    "password": "password123",
    "role": "ADMIN"
  }'
```

**Resposta (201 Created):**

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "John Admin",
  "email": "admin@example.com",
  "role": "ADMIN"
}
```

### 2. Criar Usuário Comum

```bash
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Jane User",
    "email": "jane@example.com",
    "password": "password456",
    "role": "USER"
  }'
```

### 3. Listar Usuários (como ADMIN)

```bash
curl -X GET "http://localhost:8080/api/users" \
  -H "X-User-ID: 550e8400-e29b-41d4-a716-446655440000" \
  -H "X-User-Role: ADMIN"
```

**Resposta (200 OK):**

```json
[
  {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "John Admin",
    "email": "admin@example.com",
    "role": "ADMIN"
  },
  {
    "id": "550e8400-e29b-41d4-a716-446655440001",
    "name": "Jane User",
    "email": "jane@example.com",
    "role": "USER"
  }
]
```

### 4. Listar Usuários (como USER)

```bash
curl -X GET "http://localhost:8080/api/users" \
  -H "X-User-ID: 550e8400-e29b-41d4-a716-446655440001" \
  -H "X-User-Role: USER"
```

**Resposta (200 OK):**

```json
[
  {
    "id": "550e8400-e29b-41d4-a716-446655440001",
    "name": "Jane User",
    "email": "jane@example.com",
    "role": "USER"
  }
]
```

### 5. Criar Cliente

```bash
curl -X POST "http://localhost:8080/api/customers" \
  -H "Content-Type: application/json" \
  -H "X-User-ID: 550e8400-e29b-41d4-a716-446655440001" \
  -H "X-User-Role: USER" \
  -d '{
    "name": "Company A",
    "email": "company-a@example.com",
    "phone": "123-456-7890"
  }'
```

**Resposta (201 Created):**

```json
{
  "id": "660e8400-e29b-41d4-a716-446655440001",
  "name": "Company A",
  "email": "company-a@example.com",
  "phone": "123-456-7890",
  "owner_id": "550e8400-e29b-41d4-a716-446655440001"
}
```

### 6. Atualizar Cliente

```bash
curl -X PUT "http://localhost:8080/api/customers/660e8400-e29b-41d4-a716-446655440001" \
  -H "Content-Type: application/json" \
  -H "X-User-ID: 550e8400-e29b-41d4-a716-446655440001" \
  -H "X-User-Role: USER" \
  -d '{
    "name": "Company A - Updated"
  }'
```

### 7. Deletar Cliente

```bash
curl -X DELETE "http://localhost:8080/api/customers/660e8400-e29b-41d4-a716-446655440001" \
  -H "X-User-ID: 550e8400-e29b-41d4-a716-446655440001" \
  -H "X-User-Role: USER"
```

### 8. Tentar Acessar Recurso Não Autorizado

```bash
# USER tenta obter outro user (resultará em 403 Forbidden)
curl -X GET "http://localhost:8080/api/users/550e8400-e29b-41d4-a716-446655440000" \
  -H "X-User-ID: 550e8400-e29b-41d4-a716-446655440001" \
  -H "X-User-Role: USER"
```

**Resposta (403 Forbidden):**

```json
{
  "error": "forbidden"
}
```

## 📁 Estrutura do Projeto

```
go-agenda-crud/
├── dto/                                    # Data Transfer Objects
│   ├── customer.go                        # CustomerDTO
│   └── user.go                            # UserDTO
│
├── internal/                              # Código interno (não exportável)
│   ├── common/
│   │   └── middleware.go                  # AuthMiddleware global
│   │
│   ├── service/                           # Business Logic Layer
│   │   └── domain/
│   │       └── core/
│   │           ├── customer/
│   │           │   ├── ports.go           # ICustomerService interface
│   │           │   └── service.go         # CustomerService implementation
│   │           └── user/
│   │               ├── ports.go           # IUserService interface
│   │               └── service.go         # UserService implementation
│   │
│   └── storage/                           # Persistence Layer
│       └── sqlite/
│           └── core/
│               ├── customer/
│               │   └── repository.go      # CustomerRepository (GORM)
│               └── user/
│                   └── repository.go      # UserRepository (GORM)
│
├── pkg/                                   # Código público/exportável
│   ├── handler/                           # HTTP Handler Layer
│   │   └── domain/
│   │       └── core/
│   │           ├── customer/
│   │           │   ├── handler.go         # HTTP handlers
│   │           │   ├── init.go            # Wiring/DI
│   │           │   ├── ports.go           # ICustomerRepository interface
│   │           │   ├── path_parameter.go  # Path param validation
│   │           │   └── query_parameter.go # Query param validation
│   │           └── user/
│   │               ├── handler.go
│   │               ├── init.go
│   │               ├── ports.go
│   │               ├── path_parameter.go
│   │               └── query_parameter.go
│   │
│   └── models/                            # GORM Models
│       ├── customer.go
│       └── user.go
│
├── routes/                                # Route Definitions
│   ├── customer.go
│   ├── router.go
│   └── user.go
│
├── main.go                                # Entry point
├── go.mod                                 # Go modules
├── ARCHITECTURE.md                        # Guia de arquitetura
└── README.md                              # Este arquivo
```

### Organização por Camada

**Handler Layer** (`pkg/handler/`)

- Recebe requisições HTTP
- Valida entrada
- Define contrato do service (ports)
- Executa wiring de dependências
- Mapeia respostas HTTP

**Service Layer** (`internal/service/`)

- Aplica regras de negócio
- Implementa RBAC
- Define contrato do repository (ports)
- Mapeia erros de persistência
- Sem conhecimento de HTTP

**Storage Layer** (`internal/storage/`)

- Implementa persistência
- GORM + SQLite
- Sem conhecimento de regras de negócio

## 🎨 Decisões de Design

### 1. **Ports como Interfaces**

Handlers definem ports que services implementam, e services definem ports que repositories implementam. Evita acoplamento e permite testes com mocks.

```go
// Handler define o contrato do service
type IUserService interface {
    List(ctx context.Context, role UserRole) ([]dto.UserDTO, error)
    GetByID(ctx context.Context, id string, requesterID string, role UserRole) (dto.UserDTO, error)
}

// Service define o contrato do repository
type IUserRepository interface {
    List(ctx context.Context) ([]models.User, error)
    GetByID(ctx context.Context, id string) (models.User, error)
}
```

### 2. **RBAC Implementado no Service**

Validações de autorização ocorrem no service, não no handler ou middleware, garantindo que regras de negócio sejam centralizadas.

### 3. **DTOs para HTTP**

Modelos de persistência (models) são separados de DTOs para facilitar evolução independente da API.

### 4. **Wiring Explícito**

Dependências são injetadas via `init.go` no handler, deixando claro qual implementação concreta está sendo usada.

### 5. **Autenticação via Headers**

Sistema usa `X-User-ID` e `X-User-Role` em headers. **Em produção, use JWT ou OAuth2**.

#### Migração para Produção

**Com JWT:**

```go
// Usar biblioteca como github.com/golang-jwt/jwt
token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
    return []byte(os.Getenv("JWT_SECRET")), nil
})
```

**Com OAuth2:**

```go
// Usar biblioteca como golang.org/x/oauth2
config := &oauth2.Config{...}
token, err := config.Exchange(ctx, code)
```

### 6. **Middleware Global**

AuthMiddleware aplica-se globalmente, extraindo contexto de autenticação para todos os endpoints.

## ⚠️ Tratamento de Erros

### Códigos HTTP Retornados

| Código                      | Cenário                    |
| --------------------------- | -------------------------- |
| `200 OK`                    | Requisição bem-sucedida    |
| `201 Created`               | Recurso criado com sucesso |
| `400 Bad Request`           | Validação falhou           |
| `403 Forbidden`             | Acesso negado (RBAC)       |
| `404 Not Found`             | Recurso não existe         |
| `500 Internal Server Error` | Erro do servidor           |

### Formato de Erro

```json
{
  "error": "forbidden"
}
```

## 📊 Validações Implementadas

### Usuários

- ✅ Email é obrigatório e único
- ✅ Senha com mínimo 8 caracteres (hash com bcrypt)
- ✅ Role deve ser USER ou ADMIN
- ✅ Nome é obrigatório

### Clientes

- ✅ Email é obrigatório
- ✅ Telefone é obrigatório
- ✅ Nome é obrigatório
- ✅ Cada cliente é associado ao seu criador (owner_id)

## 🚀 Melhorias Futuras

- [ ] Autenticação JWT com refresh tokens
- [ ] Paginação com offset/limit
- [ ] Filtros e busca (search)
- [ ] Soft deletes com timestamps
- [ ] Documentação OpenAPI/Swagger
- [ ] CI/CD pipeline
- [ ] Docker containerization

## 📝 Dependências

```
github.com/google/uuid       - Geração de UUIDs
golang.org/x/crypto/bcrypt   - Hash de senhas
gorm.io/driver/sqlite        - Driver SQLite para GORM
gorm.io/gorm                 - ORM
github.com/gin-gonic/gin     - Framework HTTP
```

Para instalar:

```bash
go mod download
go mod tidy
```

## 📄 Documentação Adicional

- [ARCHITECTURE.md](ARCHITECTURE.md) - Guia detalhado de arquitetura

## 🤝 Contribuindo

Ao adicionar novos endpoints:

1. Mantenha a estrutura `domain/agregado`
2. Defina ports no handler (IService)
3. Implemente no service com ports para repository (IRepository)
4. Implemente o repository em storage
5. Execute wiring no `init.go`
6. Responda aos padrões estabelecidos

---

**Desenvolvido com ❤️ em Go**

