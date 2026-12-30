# MecaniFlow

Sistema Integrado de Atendimento e Execução de Serviços para oficina mecânica, desenvolvido seguindo os princípios de **Domain-Driven Design (DDD)**.

Projeto do **Tech Challenge — Fase 1** da pós-graduação **SOAT — Software Architecture (POSTECH)**, Grupo 36.

> [!NOTE]
> Itens marcados com `TODO` ainda dependem de decisões ou entregas do grupo e devem ser preenchidos antes da entrega final.

## Sumário

- [Objetivo do projeto](#objetivo-do-projeto)
- [Descrição da solução](#descrição-da-solução)
- [Funcionalidades](#funcionalidades)
- [Arquitetura](#arquitetura)
- [Tecnologias utilizadas](#tecnologias-utilizadas)
- [Banco de dados: decisão e justificativa](#banco-de-dados-decisão-e-justificativa)
- [Pré-requisitos](#pré-requisitos)
- [Execução local](#execução-local)
- [Testes](#testes)
- [Documentação da API (Swagger)](#documentação-da-api-swagger)
- [Autenticação e credenciais de demonstração](#autenticação-e-credenciais-de-demonstração)
- [Estrutura de diretórios](#estrutura-de-diretórios)
- [Documentação DDD](#documentação-ddd)
- [Análise de vulnerabilidades](#análise-de-vulnerabilidades)
- [Vídeo da entrega](#vídeo-da-entrega)
- [Integrantes](#integrantes)
- [Fluxo de contribuição](#fluxo-de-contribuição)
- [Licença](#licença)

## Objetivo do projeto

Uma oficina mecânica de médio porte gerencia hoje atendimento, diagnóstico, execução e entrega de veículos com anotações manuais e planilhas. Isso causa:

- erros na priorização dos atendimentos;
- falhas no controle de peças e insumos;
- dificuldade em acompanhar o status dos serviços;
- perda de histórico de clientes e veículos;
- ineficiência no fluxo de orçamentos e autorizações.

O objetivo do MecaniFlow é entregar o **MVP do back-end** de um sistema que organize esse processo: gestão de ordens de serviço, clientes, veículos, serviços e peças, permitindo que o cliente acompanhe o andamento do serviço e aprove orçamentos, com uma gestão interna eficiente e segura.

## Descrição da solução

O MecaniFlow é um **monólito em camadas** que expõe **APIs RESTful** para dois públicos:

- **Administrativo (atendente / mecânico)** — APIs protegidas por **JWT** para cadastrar clientes, veículos, serviços, peças e insumos, abrir e conduzir ordens de serviço e controlar o estoque.
- **Cliente** — API de consulta para acompanhar o andamento da sua ordem de serviço e aprovar ou rejeitar o orçamento.

O coração do domínio é a **Ordem de Serviço (OS)**: ela reúne cliente, veículo, serviços, peças e insumos, gera o orçamento automaticamente e percorre um ciclo de vida com regras de transição de status.

## Funcionalidades

### Criação da Ordem de Serviço

- Identificação do cliente por **CPF ou CNPJ** (com validação);
- Cadastro do veículo com **placa** (com validação), marca, modelo e ano;
- Inclusão dos serviços solicitados (ex.: troca de óleo, alinhamento);
- Inclusão de peças e insumos necessários;
- Geração automática do orçamento com base nos serviços e peças;
- Envio/disponibilização do orçamento ao cliente para aprovação;
- Registro da aprovação ou rejeição do orçamento.

### Acompanhamento da Ordem de Serviço

A OS percorre os seguintes status, alterados automaticamente conforme as ações no sistema:

```mermaid
stateDiagram-v2
    direction LR
    [*] --> Received
    Received --> InDiagnosis: start diagnosis
    InDiagnosis --> AwaitingApproval: quote generated
    AwaitingApproval --> InProgress: quote approved
    AwaitingApproval --> Completed: quote rejected
    InProgress --> Completed: services finished
    Completed --> Delivered: vehicle picked up
    Delivered --> [*]

    InDiagnosis: In diagnosis
    AwaitingApproval: Awaiting approval
    InProgress: In progress
```

Quando o orçamento é **recusado**, nenhum serviço é executado e a OS vai direto para **Finalizada**. Depois disso, ela segue para **Entregue** quando o veículo é retirado.

O cliente pode consultar o progresso da sua OS via API.

### Gestão administrativa

- CRUD de clientes;
- CRUD de veículos;
- CRUD de serviços;
- CRUD de peças e insumos, com **controle de estoque** (baixa automática das peças utilizadas na OS);
- Listagem e detalhamento de ordens de serviço;
- Monitoramento do **tempo médio de execução** dos serviços.

### Segurança e qualidade

- Autenticação **JWT** para as APIs administrativas;
- Validação de dados sensíveis (CPF/CNPJ e placa do veículo);
- Testes unitários e de integração dos fluxos principais, com cobertura mínima de **80%** nos domínios críticos;
- Tratamento transacional nos fluxos principais (ex.: aprovação de orçamento e baixa de estoque).

## Arquitetura

- **Back-end monolítico**, organizado em **camadas**, com o domínio isolado de detalhes de infraestrutura.
- Modelagem guiada por **DDD**: agregados, entidades, objetos de valor e linguagem ubíqua definidos a partir das sessões de Event Storming e Domain Storytelling (ver [Documentação DDD](#documentação-ddd)).

### C4 Model

A arquitetura está descrita no [C4 Model](https://c4model.com) até o nível 3. Os diagramas foram feitos no [Excalidraw](https://excalidraw.com) e ficam em [`docs/c4/`](docs/c4/):

| Nível | Diagrama | O que mostra |
| --- | --- | --- |
| 1 — Contexto | [`c4-level-1-system-context.excalidraw`](docs/c4/c4-level-1-system-context.excalidraw) | Quem usa o MecaniFlow (cliente, atendente, mecânico, administrador) e para quê |
| 2 — Containers | [`c4-level-2-containers.excalidraw`](docs/c4/c4-level-2-containers.excalidraw) | API em Go (monólito) e banco PostgreSQL |
| 3 — Componentes | [`c4-level-3-components.excalidraw`](docs/c4/c4-level-3-components.excalidraw) | Camadas da API (HTTP, aplicação, domínio, infraestrutura) e seus componentes |

Para abrir, arraste o arquivo para [excalidraw.com](https://excalidraw.com) ou use a extensão do Excalidraw no VS Code.

(INCLUIR DETALHES QUANDO AVANÇAR AS DEFINICÕES)

<!-- TODO: confirmar nomes das camadas e responsabilidades conforme a implementação. -->

## Tecnologias utilizadas

| Categoria | Tecnologia |
| --- | --- |
| Linguagem | [Go](https://go.dev) 1.26.0 |
| Banco de dados | [PostgreSQL](https://www.postgresql.org) 18 |
| Autenticação | JWT |
| Documentação da API | Swagger / OpenAPI |
| Testes | `go test` <!-- TODO: libs auxiliares (testify, testcontainers, ...) --> |
| Containerização | Docker e Docker Compose |
| Análise de vulnerabilidades | [ZAP](https://www.zaproxy.org) (antigo OWASP ZAP), com base no [OWASP Top 10](https://owasp.org/Top10/), e [govulncheck](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck) na pipeline |
| Domain Storytelling | [Egon.io](https://egon.io) |
| Event Storming | [Miro](https://miro.com) |
| Diagramas de arquitetura (C4) | [Excalidraw](https://excalidraw.com) |

## Banco de dados: decisão e justificativa

**Banco escolhido:** PostgreSQL

**Justificativa:**

- **Domínio relacional.** Cliente → veículos → ordens de serviço → itens de serviço, peças e insumos. Essas relações e a integridade entre elas são garantidas com chaves estrangeiras e constraints.
- **Transações ACID.** Os fluxos principais alteram vários registros ao mesmo tempo, como a aprovação do orçamento com a baixa de estoque ou a mudança de status da OS. Tudo precisa ser confirmado ou desfeito em conjunto.
- **Consistência do estoque.** Bloqueio de linha (`SELECT ... FOR UPDATE`) e constraints (`CHECK (quantidade >= 0)`) evitam saldo negativo quando há OS concorrentes.
- **Consultas analíticas.** O tempo médio de execução dos serviços sai direto em SQL, com funções de agregação e de data/hora (`AVG`, `interval`).
- **Maturidade e ecossistema.** É open source, tem drivers maduros para Go e roda facilmente via Docker, o que deixa a execução local simples.

## Pré-requisitos

- [Docker](https://docs.docker.com/get-docker/) e [Docker Compose](https://docs.docker.com/compose/)
- [Go](https://go.dev/dl/) 1.26.0+ — apenas para executar fora do Docker ou rodar os testes localmente
- [Git](https://git-scm.com/)

## Execução local

1. Clone o repositório:

   ```bash
   git clone https://github.com/postech-gr36/mecaniflow.git
   cd mecaniflow
   ```

2. Crie o arquivo de variáveis de ambiente:

   ```bash
   cp .env.example .env
   ```

   `LOG_LEVEL` define o nível de log: `DEBUG`, `INFO`, `WARN` ou `ERROR` (padrão `INFO`).

   <!-- TODO: documentar as variáveis em uma tabela (porta, conexão com o banco, segredo JWT, ...). -->

3. Suba o ambiente completo (aplicação + banco de dados):

   ```bash
   docker compose up --build -d
   ```

   Ou pode rodar com o make:

   ```bash
   make up
   ```

4. A API ficará disponível em `http://localhost:3990` (porta definida por `PORT` no `.env`).

Para encerrar o ambiente:

```bash
docker compose down
```

### Makefile

```bash
make run        # roda a API localmente
make db         # sobe só o PostgreSQL
make up / down  # sobe / derruba tudo com Docker Compose
make test       # testes
make cover      # testes com cobertura
make ci         # roda o mesmo pipeline do GitHub (build, lint, testes, vulncheck)
make lint       # gofmt + go vet + golangci-lint, igual ao GitHub
make fmt        # formata o código
make hooks      # ativa o pre-commit (lint + testes)
make vulncheck  # govulncheck
```

## Testes

Executar todos os testes:

```bash
go test ./...
```

Executar os testes com relatório de cobertura:

```bash
go test ./... -coverprofile=coverage.out
go tool cover -func=coverage.out
go tool cover -html=coverage.out   # relatório no navegador
```

<!-- TODO: documentar como rodar só os testes de integração (build tag ou diretório) e anexar a evidência de cobertura ≥ 80% nos domínios críticos. -->

## Documentação da API (Swagger)

Com a aplicação em execução, a documentação interativa estará disponível em:

```
http://localhost:3990/swagger/index.html
```

<!-- TODO: confirmar URL e, se houver, informar o caminho do arquivo OpenAPI versionado no repositório. -->

## Autenticação e credenciais de demonstração

As APIs administrativas exigem um token **JWT** no cabeçalho `Authorization`:

```
Authorization: Bearer <token>
```

Procedimento para obter o token:

```bash
curl -X POST http://localhost:3990/auth \
  -H "Content-Type: application/json" \
  -d '{"email": "admin@mecaniflow.com", "password": "mecaniflow123"}'
```

Com o banco no ar (`make db` ou `make up`), crie o usuário de demonstração com `make seed`. O comando cria a tabela se ela ainda não existir e pode ser rodado de novo sem problema: um usuário que já existe não é alterado. Essas credenciais são públicas, então nunca rode o seed em produção.

| Perfil | Usuário | Senha |
| --- | --- | --- |
| Administrador | `admin@mecaniflow.com` | `mecaniflow123` |

## Estrutura de diretórios

O MecaniFlow é um **monólito modular com DDD**: um único binário e um único banco, com o código dividido por **bounded context** em `internal/`. Os contextos seguem a [linguagem ubíqua](docs/ddd/ubiquitous-language.md):

| Contexto | Responsabilidade |
| --- | --- |
| `customer` | Cliente e Veículo, incluindo a remoção por LGPD |
| `catalog` | Serviços oferecidos pela oficina |
| `inventory` | Peças, insumos e controle de estoque |
| `serviceorder` | Ordem de Serviço, orçamento, status e tempo médio de execução |
| `identity` | Usuários da oficina e autenticação JWT |

Todos os contextos têm as mesmas quatro camadas do [C4 nível 3](#c4-model). Na árvore abaixo, as camadas aparecem detalhadas só em `serviceorder`.

```
mecaniflow/
├── cmd/
│   └── api/                    # main: monta as dependências e sobe o servidor HTTP
├── internal/
│   ├── customer/               # Cliente e Veículo (inclui remoção LGPD)
│   ├── catalog/                # Serviços
│   ├── inventory/              # Peças, insumos e estoque
│   ├── identity/               # usuários da oficina e JWT
│   ├── serviceorder/           # OS, orçamento, status e tempo médio
│   │   ├── domain/             # agregados, objetos de valor, regras, interfaces de repositório
│   │   ├── application/        # casos de uso, limites de transação e interfaces para outros contextos
│   │   ├── infrastructure/
│   │   │   ├── postgres/       # implementação dos repositórios
│   │   │   └── inventory/      # adaptador que chama a application do contexto inventory
│   │   └── api/                # handlers REST, DTOs e anotações Swagger
│   └── platform/               # infraestrutura transversal
│       ├── config/             # configuração via variáveis de ambiente
│       ├── database/           # pool do PostgreSQL e gerenciador de transações
│       └── httpserver/         # router, middleware JWT, erros, Swagger UI
├── migrations/                 # migrações SQL do banco
├── test/
│   └── integration/            # testes de integração dos fluxos principais
├── docs/
│   ├── c4/                     # Diagramas C4 (níveis 1 a 3) no Excalidraw
│   ├── ddd/                    # Documentação DDD (Event Storming exportado do Miro, diagramas, linguagem ubíqua)
│   ├── domain-storytelling/    # Domain Stories do Egon.io
│   └── security/               # Relatório de vulnerabilidades do ZAP
├── Dockerfile
├── docker-compose.yaml
├── makefile
├── go.mod
├── LICENSE
└── README.md
```

Regras de dependência entre as camadas:

- `domain` não importa nenhuma outra camada nem bibliotecas de infraestrutura.
- `application` depende só de `domain`.
- `infrastructure` e `api` dependem de `application` e de `domain`.
- Um bounded context não importa o `domain` de outro. A comunicação entre contextos passa pela camada `application`:
  1. o contexto que precisa de algo declara uma interface na própria `application` (ex.: `serviceorder` declara `StockService` para pedir a baixa de estoque);
  2. um adaptador em `infrastructure/` do mesmo contexto implementa essa interface chamando a `application` do outro contexto (ex.: `serviceorder/infrastructure/inventory/`);
  3. o `cmd/api` liga a interface ao adaptador na inicialização.

  Assim, o `serviceorder` não conhece o modelo interno do `inventory`, só o contrato que ele mesmo definiu.
- Os testes unitários ficam ao lado do código (`*_test.go`). Os testes de integração ficam em `test/integration/`.

## Documentação DDD

| Artefato | Ferramenta | Onde encontrar |
| --- | --- | --- |
| Event Storming | [Miro](https://miro.com) | [Board do Event Storming](https://miro.com/app/board/uXjVELoY0l4=/?share_link_id=642214465417) · exportado em [`docs/ddd/`](docs/ddd/) |
| Domain Storytelling | [Egon.io](https://egon.io) | [`docs/domain-storytelling/`](docs/domain-storytelling/) |
| Linguagem ubíqua e glossário | Markdown | [`docs/ddd/ubiquitous-language.md`](docs/ddd/ubiquitous-language.md) |

- **Event Storming (Miro)**, exportado para [`docs/ddd/`](docs/ddd/):
  - `event-storming.pdf` cobre a criação da OS, o acompanhamento da OS e a gestão de peças e insumos;
  - `diagramas.pdf` reúne os diagramas da disciplina de DDD (agregados, entidades, objetos de valor, bounded contexts);
  - [`ubiquitous-language.md`](docs/ddd/ubiquitous-language.md) traz a linguagem ubíqua e o glossário.
- **Domain Storytelling (Egon.io)**: os arquivos `.egn` em [`docs/domain-storytelling/`](docs/domain-storytelling/) podem ser abertos em [egon.io](https://egon.io) (*Import*):

  | Story | Descrição |
  | --- | --- |
  | `mecanicflow-os-service` | Cadastro e manutenção de Ordens de Serviço |
  | `mecanicflow-customer-service` | Cadastro e manutenção de clientes |
  | `mecanicflow-vehicle-service` | Cadastro e manutenção de veículos |
  | `mecanicflow-customer-service-offerings` | Cadastro e manutenção do catálogo de serviços |
  | `mecanicflow-services-parts-and-inventory` | Peças, insumos e baixa de estoque pelo mecânico |
  | `mecanicflow-average-service-time` | Cálculo do tempo médio de execução dos serviços |

## Análise de vulnerabilidades

A análise combina duas ferramentas complementares:

| Ferramenta | Tipo | O que verifica | Quando roda |
| --- | --- | --- | --- |
| [govulncheck](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck) | Análise estática (SCA) | Vulnerabilidades conhecidas ([Go Vulnerability Database](https://vuln.go.dev)) nas dependências e na biblioteca padrão que o código **realmente chama** | Na pipeline de CI, a cada Pull Request |
| [ZAP](https://www.zaproxy.org) | Análise dinâmica (DAST) | Falhas da API em execução, classificadas pelo OWASP Top 10 | Manualmente, com a aplicação no ar |

### govulncheck

O govulncheck faz análise de alcançabilidade: ele só aponta uma vulnerabilidade quando o código chama de fato a função afetada. Por isso ele gera bem menos falsos positivos do que ferramentas que olham apenas a versão das dependências.

Para rodar localmente:

```bash
go install golang.org/x/vuln/cmd/govulncheck@latest
govulncheck ./...
```

Na pipeline, ele roda a cada Pull Request e **bloqueia o merge** se encontrar uma vulnerabilidade alcançável. <!-- TODO: link para o workflow em .github/workflows/ quando for criado. -->

### ZAP

O **[ZAP](https://www.zaproxy.org)** é o antigo OWASP ZAP. Ele roda o *API Scan*, uma análise dinâmica (DAST) da API em execução, e usa o **[OWASP Top 10](https://owasp.org/Top10/)** como referência para classificar os achados. O ZAP lê a especificação OpenAPI gerada pelo Swagger e testa todos os endpoints. Entre os riscos verificados estão injeção, falhas de autenticação e de controle de acesso, configuração insegura e cabeçalhos de segurança ausentes.

Com a aplicação em execução (`docker compose up`), gere um token JWT (ver [Autenticação](#autenticação-e-credenciais-de-demonstração)) e rode:

```bash
export TOKEN=<token JWT>

docker run --rm -v "$(pwd)/docs/security:/zap/wrk:rw" -t ghcr.io/zaproxy/zaproxy:stable \
  zap-api-scan.py \
    -t http://host.docker.internal:3990/swagger/doc.json \
    -f openapi \
    -r zap-report.html \
    -z "-config replacer.full_list(0).description=auth \
        -config replacer.full_list(0).enabled=true \
        -config replacer.full_list(0).matchtype=REQ_HEADER \
        -config replacer.full_list(0).matchstr=Authorization \
        -config replacer.full_list(0).regex=false \
        -config replacer.full_list(0).replacement=Bearer\ $TOKEN"
```

O parâmetro `-z` injeta o cabeçalho `Authorization` em todas as requisições. Assim o ZAP também testa as APIs administrativas protegidas por JWT.

**Relatório:** [`docs/security/zap-report.html`](docs/security/zap-report.html) <!-- TODO: versionar o relatório e resumir os achados por categoria do OWASP Top 10 e as correções aplicadas. -->

## Vídeo da entrega

`TODO: link do YouTube`

## Integrantes

| Nome | RM | Discord |
| --- | --- | --- |
| Daniela Monteiro | RM379543 | `lanary` |
| Matheus Caetano da Silva | RM379249 | `matheuscaet` |
| Nicholas Almeida Albuquerque | RM379614 | `guaxinic` |
| Rafael Bernardo Rocha | RM379404 | `helks57` |

## Fluxo de contribuição

A branch `main` é protegida: toda alteração chega a ela por meio de **Pull Request**. A pipeline de CI roda a cada PR e inclui a checagem de vulnerabilidades com o [govulncheck](#govulncheck).

## Licença

Distribuído sob a licença [GNU GPL v3](LICENSE).
