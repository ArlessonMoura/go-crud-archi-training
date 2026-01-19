# Guia de Arquitetura — Services & Storage

Este documento descreve a arquitetura do módulo `github.com/Wizzi-Cloud/backend-design`. O objetivo é consolidar o fluxo entre camadas, esclarecer responsabilidades, registrar decisões ratificadas e servir como referência única para a criação de novos domínios **sem alterar conceitos ou padrões existentes**.

---

## 1. Visão Geral

A plataforma adota um fluxo **handler → service → storage**, com contratos explícitos (interfaces) e governança de dependências.

```
HTTP Request
    ↓
Handler
    ↓ (Service interface)
Service
    ↓ (Repository interface)
Storage (driver)
    ↓
Database
```

Características:

- Fluxo síncrono e direto
- Dependências sempre apontam para dentro
- Contratos definidos por quem consome
- Wiring explícito no handler (temporário, até a criação da façade `pkg/service`)

---

## 2. Panorama End-to-End

```
Entrada externa (REST, Lambda, Scheduler)
        ↓
Handler em pkg/handler/<domínio>/<service>
        # valida entrada, monta DTOs e executa wiring
        ↓
Service em internal/service/domain/<domínio>/<service>
        # aplica regras de negócio e usa apenas ports
        ↓
Storage em internal/storage/<driver>/<domínio>/<service>
        # implementa ports com o driver selecionado
```

Notas importantes:

- O handler não contém regra de negócio
- O service não conhece HTTP nem drivers
- O storage não conhece handlers nem DTOs

---

## 3. Papéis e Responsabilidades das Camadas

| Camada                      | Missão                                                              | Artefatos Principais                                   | Restrições                                                                                           |
| --------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------ | ---------------------------------------------------------------------------------------------------- |
| `pkg/handler`               | Traduz protocolo → domínio, valida parâmetros e injeta dependências | `handler.go`, `init.go`, validadores                   | Não contém regra de negócio; importação de `internal/storage` permitida apenas no wiring (`init.go`) |
| `internal/service`          | Publica contratos, concentra regra de negócio e helpers             | `service.go`, `ports.go`, `domain/<domínio>/<service>` | Não conhece DTOs nem drivers                                                                         |
| `internal/storage/<driver>` | Implementa ports usando um driver específico                        | `common/`, `<domínio>/<service>`                       | Não conhece handlers nem DTOs                                                                        |
| `internal/common`           | Serviços transversais compartilhados                                | `dependencies.go`, `errors.go`, `pagination.go`        | Não implementa casos de uso                                                                          |

---

## 4. Estrutura do Projeto

```
backend-design/
├─ dto/                        # DTOs consumidos pelos handlers
├─ internal/
│  ├─ common/                  # infraestrutura compartilhada
│  ├─ service/
│  │  ├─ service.go            # contratos expostos pelos services
│  │  └─ domain/
│  │     └─ <domínio>/<service>/
│  │        ├─ service.go      # implementação do serviço
│  │        ├─ ports.go        # ports do domínio (padrão atual)
│  │        └─ helpers/        # utilitários opcionais
│  └─ storage/
│     └─ <driver>/
│        ├─ common/            # utilidades do driver
│        └─ <domínio>/<service>/
│           └─ repository.go   # implementação do port
├─ pkg/
│  ├─ models/                  # modelos de banco de dados
│  └─ handler/
│     ├─ ports.go              # interfaces de service consumidas pelos handlers
│     └─ <domínio>/
│        ├─ handler.go         # handlers HTTP
│        ├─ path_parameter.go  # validação de path params
│        ├─ query_parameter.go # validação de query params
│        └─ init.go            # wiring explícito
├─ routes/
├─ ARCHITECTURE.md
└─ go.mod
```

---

## 5. Contratos e Implementações (Exemplo Canônico)

### 5.1 Serviço Publicado

**`internal/service/service.go`**

```go
type IExampleService interface {
 ExampleServiceFunction(param string) (string, error)
}
```

---

### 5.2 Port do Domínio

**`internal/service/domain/exampleDomain/example/ports.go`**

```go
type IExampleRepository interface {
 ExampleFunction(param string) (string, error)
}
```

---

### 5.3 Implementação do Service

**`internal/service/domain/exampleDomain/example/service.go`**

```go
type Service struct {
 repo IExampleRepository
}

func NewService(repo IExampleRepository) *Service {
 return &Service{repo: repo}
}

func (s *Service) ExampleServiceFunction(param string) (string, error) {
 return s.repo.ExampleFunction(param)
}
```

---

### 5.4 Implementação do Storage (Postgres)

**`internal/storage/postgres/exampleDomain/example/repository.go`**

```go
type Repository struct {
 db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
 return &Repository{db: db}
}

func (r *Repository) ExampleFunction(param string) (string, error) {
 if param == "" {
  return "", errors.New("param cannot be empty")
 }
 return "example result " + param, nil
}
```

---

### 5.5 Wiring no Handler

**`pkg/handler/example/init.go`**

```go
repo := exampleStorage.NewRepository(ctx.DB)
svc := exampleService.NewService(repo)
return NewHandler(svc)
```

---

## 6. Decisões Arquiteturais Ratificadas

- Ports permanecem próximos ao domínio (`internal/service/domain/<domínio>/<service>/ports.go`).
- Services e storages devem declarar assertions de interface (`assertions.go`).
- Toda interface publicada possui uma suíte `contract_test.go` reutilizada por todos os drivers.
- Handlers executam apenas validação sintática e mapeamento de entrada.
- Lógica de negócio e toggles residem exclusivamente no service.
- Wiring ocorre no handler enquanto a façade `pkg/service` não existir.
- Logs e métricas centralizados em `internal/common`.

---

## 7. Governança de Dependências (depguard)

```yaml
linters:
  enable:
    - depguard

linters-settings:
  depguard:
    rules:
      default:
        files:
          - '**/*.go'
        deny:
          - pkg: 'github.com/Wizzi-Cloud/backend-design/internal/storage/.*'
            desc: 'Não importe storage direto; exceção apenas para wiring controlado em pkg/handler.'
          - pkg: 'github.com/Wizzi-Cloud/backend-design/internal/service/.*'
            desc: 'Somente handlers podem importar internal/service diretamente.'
      handlers-only:
        files:
          - 'pkg/handler/**.go'
        allow:
          - 'github.com/Wizzi-Cloud/backend-design/internal/service/.*'
          - 'github.com/Wizzi-Cloud/backend-design/internal/storage/.*'
      service-only:
        files:
          - 'internal/service/**.go'
        allow:
          - 'github.com/Wizzi-Cloud/backend-design/internal/storage/.*'
```

---

## 8. Qualidade, Testes e Observabilidade

- Mínimo de dois testes por caso de uso (feliz + falha).
- Contract tests executados automaticamente na CI.
- Métricas padronizadas:
  - `service_<domínio>_<caso>_latency_ms`
  - `service_<domínio>_<caso>_requests_total`
  - `storage_<domínio>_<caso>_failures_total`
  - `storage_<driver>_pool_in_use` (opcional)

- Feature toggles documentados neste guia antes do rollout.

---

## 9. Checklist de Rollout

1. Criar `internal/service/domain/<domínio>/<service>/`.
2. Declarar o contrato do serviço em `internal/service/service.go`.
3. Implementar `internal/storage/<driver>/<domínio>/<service>/`.
4. Adicionar assertions de interface.
5. Escrever `contract_test.go`.
6. Atualizar `pkg/handler/<domínio>` com validações e wiring.
7. Ajustar regras do `depguard` se necessário.
8. Registrar métricas e toggles neste documento.

---

## 10. Glossário

- **Port:** Interface definida pelo domínio que descreve operações de repositório independentemente do driver.
- **Driver-first:** Organização por backend (`internal/storage/<driver>`).
- **Wiring:** Montagem explícita de dependências, realizada no handler.

---

## 11. Referências

- `go.mod`: módulo `github.com/Wizzi-Cloud/backend-design`
- `internal/common/dependencies.go`
- `routes/update_deps.sh`

---

## Histórico

- **Out/2025** — Ports reposicionados para `internal/service`, governança `depguard` atualizada e checklist unificado com foco domain-first.
