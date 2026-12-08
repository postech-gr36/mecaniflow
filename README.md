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

- **Administrativo (atendente / mecânico / administrador)** — APIs protegidas por **JWT** para cadastrar clientes, veículos, serviços, peças e insumos, abrir e conduzir ordens de serviço e controlar o estoque. A remoção de clientes e veículos é exclusiva do administrador.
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
    AwaitingApproval --> InExecution: quote approved
    AwaitingApproval --> Finished: quote rejected
    InExecution --> Finished: services finished
    Finished --> Delivered: vehicle picked up
    Delivered --> [*]

    InDiagnosis: In diagnosis
    AwaitingApproval: Awaiting approval
    InExecution: In execution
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

### Remoção de clientes e veículos (LGPD)

Um **administrador** pode remover clientes e veículos do sistema, por exemplo quando o titular pede a exclusão dos seus dados com base na LGPD. As ordens de serviço ligadas a eles **não são apagadas**: elas continuam valendo para o histórico, o estoque e o tempo médio de execução. Por isso a remoção é uma **anonimização** e não um `DELETE` físico:

- **Dados pessoais apagados.** Do cliente saem nome, CPF/CNPJ e contatos. Do veículo sai a placa. Marca, modelo e ano ficam, porque sozinhos não identificam ninguém e ainda servem para as métricas.
- **Vínculo mantido.** O registro continua existindo como "removido". As OS seguem apontando para ele, sem quebrar a integridade referencial.
- **Rastro da remoção.** O sistema guarda **quando** e **qual administrador** fez a remoção, para auditoria.
- **Exibição clara.** Quando uma OS aponta para um cliente ou veículo removido, a API diz isso explicitamente, por exemplo: *"Cliente removido do sistema por um administrador em 07/12/2026"*.
- **Fora de uso.** Um cliente ou veículo removido não aparece em listagens nem em buscas e não pode ser usado em novas OS.
- **Cascata.** Remover um cliente também remove os veículos dele.
- **Bloqueio com OS em andamento.** Não dá para remover um cliente ou veículo que tenha OS ainda não **Entregue**.

A remoção não pode ser desfeita, porque os dados pessoais são apagados de fato. Os termos e regras estão na [linguagem ubíqua](docs/ddd/ubiquitous-language.md).

### Segurança e qualidade

- Autenticação **JWT** para as APIs administrativas;
- Validação de dados sensíveis (CPF/CNPJ e placa do veículo);
- Testes unitários e de integração dos fluxos principais, com cobertura mínima de **80%** nos domínios críticos;
- Tratamento transacional nos fluxos principais (ex.: aprovação de orçamento e baixa de estoque).

## Arquitetura

- **Back-end monolítico**, organizado em **camadas**, com o domínio isolado de detalhes de infraestrutura.
- Modelagem guiada por **DDD**: agregados, entidades, objetos de valor e linguagem ubíqua definidos a partir das sessões de Event Storming e Domain Storytelling (ver [Documentação DDD](#documentação-ddd)).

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

## Banco de dados: decisão e justificativa

**Banco escolhido:** PostgreSQL

**Justificativa:**

- **Domínio relacional.** Cliente → veículos → ordens de serviço → itens de serviço, peças e insumos. Essas relações e a integridade entre elas são garantidas com chaves estrangeiras e constraints.
- **Transações ACID.** Os fluxos principais alteram vários registros ao mesmo tempo, como a aprovação do orçamento com a baixa de estoque ou a mudança de status da OS. Tudo precisa ser confirmado ou desfeito em conjunto.
- **Remoção com histórico preservado.** Chaves estrangeiras garantem que nenhuma OS fique apontando para um registro inexistente. A remoção de cliente ou veículo (LGPD) vira uma anonimização dentro de uma transação, e índices parciais (`WHERE removed_at IS NULL`) mantêm as buscas e as regras de unicidade só nos registros ativos.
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

   <!-- TODO: documentar as variáveis em uma tabela (porta, conexão com o banco, segredo JWT, ...). -->

3. Suba o ambiente completo (aplicação + banco de dados):

   ```bash
   docker compose up --build
   ```

4. A API ficará disponível em `http://localhost:TODO`.

Para encerrar o ambiente:

```bash
docker compose down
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
http://localhost:TODO/swagger/index.html
```

<!-- TODO: confirmar URL e, se houver, informar o caminho do arquivo OpenAPI versionado no repositório. -->

## Autenticação e credenciais de demonstração

As APIs administrativas exigem um token **JWT** no cabeçalho `Authorization`:

```
Authorization: Bearer <token>
```

Procedimento para obter o token:

```bash
curl -X POST http://localhost:TODO/TODO/login \
  -H "Content-Type: application/json" \
  -d '{"username": "TODO", "password": "TODO"}'
```

<!-- TODO: informar usuário de demonstração criado no seed (nunca credenciais reais). -->

| Perfil | Usuário | Senha |
| --- | --- | --- |
| Administrador | `TODO` | `TODO` |

## Estrutura de diretórios

```
mecaniflow/
├── docs/
│   ├── ddd/                   # Documentação DDD (Event Storming exportado do Miro, diagramas, linguagem ubíqua)
│   ├── domain-storytelling/   # Domain Stories do Egon.io (.egn)
│   └── security/              # Relatório de vulnerabilidades do ZAP
├── LICENSE
└── README.md
```

<!-- TODO: atualizar com a estrutura do código (cmd/, internal/, camadas, Dockerfile, docker-compose.yml, ...). -->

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
    -t http://host.docker.internal:TODO/swagger/doc.json \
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
