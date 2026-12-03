# Flash Sale de Ingressos (Go) — Project Description

## Overview

**Flash Sale de Ingressos** é um **MVP de checkout** para a venda de ingressos de **um único evento com estoque limitado**, criado para um vídeo de benchmark da Beer and Code. O mesmo sistema é implementado em **três stacks** — Laravel (PHP), **Laravel for Go** (este repositório) e um framework em Rust — e depois submetido a um **stress test com k6**. Cada implementação segue o **jeito idiomático do próprio framework** (estrutura de pastas, ORM, migrations, validação, frontend, convenções); o que precisa ser **idêntico entre as três é o comportamento externo**: rotas, payloads, códigos de status e regras de negócio. **Este documento define o contrato HTTP canônico** que serve de referência para as outras duas stacks.

O núcleo é uma **compra concorrente segura**: o sistema **nunca vende mais ingressos do que o estoque**, mesmo sob milhares de requisições simultâneas, e **cada e-mail compra no máximo uma vez por evento** (garantido também por índice único no banco). Toda compra segue o mesmo fluxo: transação → `SELECT ... FOR UPDATE` na linha do evento → checagem de estoque → pagamento simulado (espera de `PAYMENT_LATENCY_MS`) → decremento → registro do pedido → commit. **Nenhuma requisição de compra pode gerar 5xx por concorrência**: disputa de lock, deadlock, violação de unicidade e falta de estoque viram **409**.

A interface é uma **tela pública de checkout** na rota raiz (Inertia + React) que mostra nome, preço e ingressos restantes (atualizados a cada segundo via API), com campo de e-mail, seletor de quantidade (1–4) e botão Comprar. Há ainda rotas de leitura de estatísticas e um **reset sem autenticação** usado apenas para preparar cada rodada do benchmark.

**Fronteira do MVP:** fora do escopo ficam autenticação, painel administrativo, múltiplos eventos, carrinho, pagamento real, filas, envio de e-mail, containers/Docker, configuração de produção e qualquer funcionalidade além das descritas aqui. Roda localmente no modo de desenvolvimento padrão do framework. **Critério de pronto:** após `POST /api/admin/reset` com 100 ingressos e 5.000 tentativas de compra simultâneas via k6, `GET /api/events/1/stats` mostra **exatamente 100 vendidos, 0 restantes, nenhum estoque negativo e nenhuma resposta 5xx**.

### Key Concepts

- **Evento:** registro único (id = 1) criado por seed com `name`, `price_cents`, `total_tickets` e `remaining_tickets`. Valores do seed: nome `"Beer and Code Conf 2026"`, preço `15000` centavos (R$ 150,00), `100` ingressos. `remaining_tickets` nunca pode ficar negativo.
- **Preço:** sempre **inteiro em centavos** (`price_cents`, `total_cents`) em banco e payloads — evita divergência de serialização decimal/float entre PHP, Go e Rust.
- **Pedido (Order):** uma compra concluída, com `event_id`, `email`, `quantity` (1–4) e `total_cents` (= `quantity × price_cents`). Só existe se a transação comitou.
- **Unicidade por e-mail:** no máximo **um pedido por (event_id, email)**, garantido por **índice único** no banco além da checagem na aplicação.
- **Estoque / restantes:** `remaining_tickets` do evento; decrementado dentro da transação com a linha travada. Vendidos = soma de `quantity` dos pedidos = `total_tickets − remaining_tickets`.
- **Lock pessimista:** `SELECT ... FOR UPDATE` (ou equivalente do ORM do Laravel for Go) na linha do evento, no início da transação de compra.
- **Pagamento simulado:** espera (sleep) de `PAYMENT_LATENCY_MS` milissegundos dentro da transação; padrão `50`, pode ser `0`. Lido do `.env`.
- **Conflito (409):** resposta para estoque insuficiente (`sold_out`), e-mail repetido (`already_purchased`) ou falha de concorrência — lock wait timeout, deadlock (`conflict`). Violação do índice único também é `already_purchased`.
- **Validação (422):** e-mail inválido/ausente, `quantity` fora de 1–4 ou não inteiro, `event_id` ausente ou inexistente. Corpo no **estilo Laravel** (`message` + `errors` por campo).
- **Reset:** operação de benchmark que apaga todos os pedidos e restaura o estoque do evento para `total_tickets` informado ou para o padrão do seed (100). Sem autenticação.
- **Configuração:** tudo vem do `.env` (conexão MySQL via `DATABASE_URL`, `APP_URL`/porta, `PAYMENT_LATENCY_MS`), sem valores fixos no código. `PAYMENT_LATENCY_MS` deve ser adicionado ao `.env` e ao `.env.example`.

## Tech Stack

| Layer | Technology |
|---|---|
| Linguagem | Go 1.27 (toolchain local go1.27.4) |
| Framework backend | Laravel for Go — `go.laravel.com v0.1.0` (rotas, handlers, ORM/models, migrations, seeders, validação) |
| Banco de dados | MySQL com InnoDB — driver `github.com/go-sql-driver/mysql v1.10.1`, conexão via `DATABASE_URL=mysql://…/flashsalesgo` no `.env` |
| Frontend | Inertia v3 (`@inertiajs/react ^3.8.0`) + React 19.3 + TypeScript 5.9 + Tailwind CSS 4.3 |
| Build frontend | Vite Plus (`vite-plus 1.8.0`, `laravel-vite-plugin ^3.2.0`); Node 20.19 detectado (package.json pede ^22.18 / ^24.11) |
| Testes | `go test ./...` — feature tests em `tests/feature` com `tests.New(t)` |
| Dev env | `npm run dev` (nodemon `go run .` + Vite), local, sem Docker; app em `APP_URL=http://localhost:8000` |
| Tooling | `gofmt`, `go vet`, `npm run types:check`, `npm run check` |
| Carga / benchmark | k6 (externo ao repositório) |

## Core Workflows

### 1. Consultar evento

`GET /api/events/1` retorna os dados públicos do evento. Evento inexistente → **404**.

```http
GET /api/events/1
```
```json
200 OK
{
  "id": 1,
  "name": "Beer and Code Conf 2026",
  "price_cents": 15000,
  "remaining_tickets": 100
}
```

### 2. Comprar ingressos (checkout)

`POST /api/checkout` com JSON `{event_id, email, quantity}`.

1. **Validar** a entrada (antes de qualquer transação): `event_id` obrigatório e existente; `email` obrigatório e válido; `quantity` inteiro entre 1 e 4. Falha → **422**.
2. **Abrir transação.**
3. **Travar** a linha do evento com `SELECT ... FOR UPDATE`.
4. **Checar e-mail:** se já existe pedido para (`event_id`, `email`) → rollback, **409 `already_purchased`**.
5. **Checar estoque:** se `quantity > remaining_tickets` → rollback, **409 `sold_out`**.
6. **Simular pagamento:** esperar `PAYMENT_LATENCY_MS` ms (padrão 50; 0 desativa).
7. **Decrementar** `remaining_tickets` em `quantity`.
8. **Registrar** o pedido (`total_cents = quantity × price_cents`).
9. **Commit** → **201** com os dados do pedido.

Qualquer erro de concorrência do MySQL (lock wait timeout, deadlock) → **409 `conflict`**; violação do índice único (event_id, email) → **409 `already_purchased`**. Nunca 5xx por concorrência.

```http
POST /api/checkout
Content-Type: application/json

{ "event_id": 1, "email": "ana@example.com", "quantity": 2 }
```
```json
201 Created
{
  "id": 42,
  "event_id": 1,
  "email": "ana@example.com",
  "quantity": 2,
  "total_cents": 30000
}
```
```json
409 Conflict
{ "error": "sold_out", "message": "Ingressos esgotados." }

409 Conflict
{ "error": "already_purchased", "message": "Este e-mail já comprou ingressos para este evento." }

409 Conflict
{ "error": "conflict", "message": "Não foi possível concluir a compra. Tente novamente." }
```
```json
422 Unprocessable Entity
{
  "message": "The email field must be a valid email address.",
  "errors": {
    "email": ["The email field must be a valid email address."],
    "quantity": ["The quantity field must be between 1 and 4."]
  }
}
```

### 3. Consultar estatísticas

`GET /api/events/1/stats` — usado para verificar o resultado do benchmark. Evento inexistente → **404**.

```json
200 OK
{
  "total_tickets": 100,
  "sold_tickets": 100,
  "orders_count": 37,
  "remaining_tickets": 0
}
```

Invariante: `sold_tickets + remaining_tickets = total_tickets` e `remaining_tickets ≥ 0`.

### 4. Resetar para rodada de benchmark

`POST /api/admin/reset` (sem autenticação), corpo opcional `{ "total_tickets": <inteiro ≥ 1> }`.

1. Validar `total_tickets` se presente (inteiro ≥ 1); inválido → **422** no mesmo formato do checkout.
2. Apagar **todos** os pedidos.
3. Definir `total_tickets` e `remaining_tickets` do evento para o valor informado ou para o padrão do seed (100).
4. Responder **200** com o mesmo corpo de stats.

```http
POST /api/admin/reset
Content-Type: application/json

{ "total_tickets": 100 }
```
```json
200 OK
{ "total_tickets": 100, "sold_tickets": 0, "orders_count": 0, "remaining_tickets": 100 }
```

### 5. Tela de checkout

`GET /` entrega uma página Inertia + React (sem login, carrinho ou etapas extras):

1. Renderiza nome do evento, preço formatado (R$ a partir de `price_cents`) e ingressos restantes.
2. A cada **1 segundo** consulta `GET /api/events/1` e atualiza o contador de restantes.
3. Formulário: campo de e-mail, seletor de quantidade 1–4, botão **Comprar**, que envia `POST /api/checkout` (JSON).
4. Mostra o resultado: **sucesso** (201), **esgotado** (409 `sold_out`), **já comprou** (409 `already_purchased`), **conflito/tente novamente** (409 `conflict`) ou **erros de validação** por campo (422).

### 6. Testes de feature

Feature tests HTTP em `tests/feature` (`go test ./...`) cobrindo: compra bem-sucedida (201 + estoque decrementado), esgotamento do estoque (409 `sold_out`, estoque nunca negativo), compra repetida com o mesmo e-mail (409 `already_purchased`), validação (422 para e-mail inválido e quantity fora de 1–4) e reset (pedidos apagados, estoque restaurado com e sem `total_tickets`). Testes rodam com `PAYMENT_LATENCY_MS=0`.

## Open Questions

- **Lock wait timeout:** usar o `innodb_lock_wait_timeout` padrão do MySQL (50 s) ou configurar um valor menor na sessão para a fila de 5.000 requisições? Qualquer timeout vira 409 `conflict`, mas um valor menor pode reduzir vendas sob carga.
- **Porta da aplicação:** hoje só `APP_URL=http://localhost:8000` no `.env`; confirmar se o framework lê a porta dele ou se é necessária uma variável dedicada.
