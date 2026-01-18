# Guia de Arquitetura — Services & Storage

Este documento captura a arquitetura atual do módulo `github.com/Wizzi-Cloud/backend-design`. Ele deve ser lido por times que desejam compreender o fluxo entre camadas, adicionar novos domínios ou garantir que as regras de governança continuem válidas.

---

## 1. Introdução

- Consolidar o desenho handler → service → storage adotado na plataforma.
- Explicar quais contratos já existem e como são implementados.
- Registrar decisões aceitas que precisam ser seguidas por novos domínios.

---

## 2. Panorama end-to-end

```
Entrada externa (REST, Lambda, Scheduler)
        ↓
Handler em pkg/handler/<domínio>/<service>        # valida entrada, monta DTOs e decide dependências
        ↓
Service em internal/service/domain/<domínio>/<service>
                                                 # aplica regra de negócio, conversa apenas com ports
        ↓
Storage em internal/storage/<driver>/<domínio>/<service>
                                                 # implementa o port com o driver selecionado
```

> O fluxo é síncrono e direto. Enquanto a façade `pkg/service` não existir, o handler instancia o storage diretamente no `init.go` para montar o service correspondente. Caso surjam orquestrações assíncronas ou a nova façade, esta documentação será atualizada.

---

## 3. Papéis das camadas

| Camada | Missão | Artefatos principais | Restrições |
| --- | --- | --- | --- |
| `pkg/handler` | Traduz protocolo → domínio, valida parâmetros e injeta dependências | `handler.go`, `init.go`, validadores | Não contém regra de negócio; importação de `internal/storage` restrita ao wiring em `init.go` |
| `internal/service` | Publica interfaces (services + ports), concentra regra de negócio, expõe helpers | `service.go`, `ports.go`, `domain/<domínio>/<service>/` | Não conhece DTOs ou drivers específicos |
| `internal/storage/<driver>` | Implementa ports usando um driver, compartilha utilidades comuns | `postgres/.../example.go`, `common/` | Não conhece handlers nem DTOs |
| `internal/common` | Serviços transversais (dependências, paginação, mapeamento de erros) | `dependencies.go`, `pagination.go`, `errors.go` | Não implementa casos de uso |

---

## 4. Visão do projeto

```
backend-design/
├─ dto/                        # DTOs consumidos pelos handlers
├─ internal/
│  ├─ common/                  # infraestrutura compartilhada
│  ├─ service/
│  │  ├─ service.go            # contratos expostos pelos services
│  │  ├─ ports.go              # interfaces de repositório (Example)
│  │  └─ domain/exampleDomain/example/
│  │     ├─ example.go         # regras de negócio
│  │     └─ helpers/
│  └─ storage/postgres/
│     ├─ common/               # utilidades do driver
│     └─ exampleDomain/example/example.go
├─ pkg
   ├─ /models                  # modelos de banco de dados
   └─ /handler
       ├─ ports.go              # interfaces de service (Example)
       └─ /example        # handlers, validadores e wiring
               ├─ /path_parameter.go   # path parameters type com metodo validate
			   ├─ /query_parameter.go  # query parameter type com metodo validate
			   ├─ /handler.go          # func Handle() e handlers
			   └─ /init.go             # funcao para iniciar handler
├─ routes/
├─ ARCHITECTURE.md
└─ go.mod
```

---

## 5. Interfaces e implementações do exemplo

### Serviço publicado — `internal/service/service.go`

```go
type IExampleService interface {
	ExampleServiceFunction(param string) (string, error)
}
```

### Port do domínio — `internal/service/ports.go`

```go
type IExampleRepository interface {
	ExampleFunction(param string) (string, error)
}
```

### Serviço do domínio — `internal/service/domain/exampleDomain/example/example.go`

```go
type Service struct {
	exampleRepository service.IExampleRepository
}

func NewService(exampleRepository service.IExampleRepository) *Service {
	return &Service{exampleRepository: exampleRepository}
}

func (s *Service) ExampleServiceFunction(param string) (string, error) {
	return s.exampleRepository.ExampleFunction(param)
}
```

### Storage Postgres — `internal/storage/postgres/exampleDomain/example/example.go`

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

### Wiring no handler — `pkg/handler/example/init.go`

```go
exampleRepo := exampleStorage.NewRepository(ctx.DB)
svc := example.NewService(exampleRepo)
return NewHandler(svc)
```

---

## 6. Decisões arquiteturais ratificadas

- Ports permanecem próximos ao domínio (`internal/service/domain/<domínio>/<service>/ports.go` para novos casos).
- Services e storages devem declarar assertions de interface em arquivos `assertions.go`.
- Toda interface publicada possui uma suíte `contract_test.go` reutilizada por todos os drivers suportados.
- Handlers executam apenas validação sintática e mapeamento de entrada; lógica de negócio e toggles residem no service.
- Wiring temporário acontece no handler: enquanto `pkg/service` não for criado, o `init.go` instancia o storage necessário e injeta no service.
- Logs e métricas devem ser centralizados via helpers de `internal/common/errors` e nomenclatura padrão.

---

## 7. Normas de qualidade e observabilidade

- Mínimo de dois testes por caso de uso (feliz + falha).
- Métricas alinhadas ao padrão: `service_<domínio>_<caso>_latency_ms`, `service_<domínio>_<caso>_requests_total`, `storage_<domínio>_<caso>_failures_total`, `storage_<driver>_pool_in_use` (opcional).
- Contract tests executados automaticamente na CI para cada port.
- Feature toggles documentados neste guia antes do rollout.

---

## 8. Governança de dependências (`depguard`)

```yaml
linters:
  enable:
    - depguard

linters-settings:
  depguard:
    rules:
      default:
        files:
          - "**/*.go"
        deny:
          - pkg: "github.com/Wizzi-Cloud/backend-design/internal/storage/.*"
            desc: "Não importe storage direto; exceção apenas para wiring controlado em pkg/handler."
          - pkg: "github.com/Wizzi-Cloud/backend-design/internal/service/.*"
            desc: "Somente handlers podem importar internal/service diretamente."
      handlers-only:
        files:
          - "pkg/handler/**.go"
        allow:
          - "github.com/Wizzi-Cloud/backend-design/internal/service/.*"
          - "github.com/Wizzi-Cloud/backend-design/internal/storage/.*"
      service-only:
        files:
          - "internal/service/**.go"
        allow:
          - "github.com/Wizzi-Cloud/backend-design/internal/storage/.*"
```

> Quando uma façade `pkg/service` for criada, atualize `handlers-only` para remover o acesso direto a `internal/storage` e permitir apenas esse novo pacote.

---

## 9. Checklist de rollout

1. Criar `internal/service/domain/<domínio>/<service>/` com `service.go`, `ports.go` e `helpers/` (opcional).
2. Declarar o contrato do serviço em `internal/service/service.go`.
3. Implementar `internal/storage/<driver>/<domínio>/<service>/` obedecendo aos ports.
4. Adicionar assertions de interface em services e storages.
5. Escrever `contract_test.go` com cenário feliz + falha.
6. Atualizar `pkg/handler/<domínio>` com validações, DTOs e wiring explícito.
7. Ajustar regras do `depguard` e documentar exceções (incluindo a permissão transitória de storage no handler quando necessário).
8. Registrar métricas e toggles neste documento.

---

## 10. Matriz de conformidade contínua

| Item | Responsável | Frequência | Status |
| --- | --- | --- | --- |
| Assertions de interface presentes em services e storages | Equipe do domínio | Durante PR | ✅ Obrigatório |
| Execução de `contract_test.go` em todos os storages | CI | Em todo PR | ✅ Obrigatório |
| Revisão das regras `depguard` | Revisão técnica | Em todo PR | ✅ Obrigatório |
| Atualização deste manual com métricas/toggles | Autor do domínio | No rollout | ✅ Obrigatório |

---

## 11. Glossário

- **Port:** interface definida pelo domínio que descreve operações de repositório independentemente do driver.
- **Driver-first:** organização em que cada backend possui sua pasta dedicada (`internal/storage/<driver>`), isolando dependências externas.
- **Wiring:** processo explícito de montar dependências, normalmente realizado no handler.

---

## 12. Referências

- `go.mod`: módulo `github.com/Wizzi-Cloud/backend-design`, toolchain `go1.24.6`.
- `internal/common/dependencies.go`: inicialização de conexões e clientes compartilhados.
- `routes/update_deps.sh`: sincronização de dependências externas.

---

## Histórico

- **Out/2025** — Ports reposicionados para `internal/service`, governança `depguard` atualizada e checklist unificado com foco domain-first.

