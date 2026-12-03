# Flash Sale de Ingressos (Go) — Database Schema

<!-- inputs: project-description.md@sha256:7d918f122beb user-stories.md@sha256:0db6c2c00076 -->

## Overview

O modelo de domínio tem só duas tabelas: **events** (o único evento do sistema, com preço e estoque) e **orders** (cada compra concluída). Um **event** tem muitos **orders**; cada order pertence a um event. O estoque vive desnormalizado em `events.remaining_tickets`, que é a linha travada com `SELECT ... FOR UPDATE` no checkout; a unicidade "um pedido por e-mail por evento" é garantida por índice único composto em `orders (event_id, email)`.

Convenções: **Laravel for Go** (`go.laravel.com v0.1.0`, schema builder `schema.Create` / `schema.Blueprint`) sobre **MySQL InnoDB** — tabelas no plural em snake_case, `id` bigint auto-increment (`table.ID()`), FKs `<singular>_id`, `created_at`/`updated_at` (`table.Timestamps()`). **Sem soft deletes** (reset apaga pedidos de verdade) e **sem lookup tables**: nenhum campo categórico é persistido. As tabelas do scaffold (`users`, `sessions`, `cache`, `jobs`) permanecem como vieram e não fazem parte do domínio.

## Schema (DBML)

```dbml
// Sem lookup tables: nenhum campo categórico persistido.
// Domain tables.

Table events {
  id bigint [pk, increment]
  name varchar [not null]
  price_cents int [not null, note: 'unsigned; preço unitário em centavos']
  total_tickets int [not null, note: 'unsigned; definido no seed / último reset']
  remaining_tickets int [not null, note: 'unsigned; decrementado sob FOR UPDATE; nunca negativo']
  created_at timestamp
  updated_at timestamp
}

Table orders {
  id bigint [pk, increment]
  event_id bigint [ref: > events.id, not null]
  email varchar [not null]
  quantity tinyint [not null, note: 'unsigned; 1..4 validado na aplicação']
  total_cents int [not null, note: 'unsigned; quantity * events.price_cents']
  created_at timestamp
  updated_at timestamp

  indexes {
    (event_id, email) [unique, name: 'orders_event_id_email_unique']
  }
}

// Scaffold do framework, mantidas sem alteração e fora do domínio:
// users, sessions, cache, cache_locks, jobs, failed_jobs (criadas por session/cache/queue.CreateTable(s)).
```

## Relationships

- Um **event** tem muitos **orders** (`orders.event_id → events.id`).
- Cada **order** pertence a exatamente um **event**.
- Por **event**, cada **email** aparece em no máximo um **order** (índice único `(event_id, email)`).

## Lookup Table Seeds

Nenhuma lookup table. Seed de domínio:

- **events** → 1 linha: `id = 1`, `name = "Beer and Code Conf 2026"`, `price_cents = 15000`, `total_tickets = 100`, `remaining_tickets = 100`.
- **orders** → vazio.
- O seed "Test User" do scaffold (`database/seeders/seeders.go`) é removido; a tabela `users` permanece, sem dados.

## Notes & Conventions

- **Unicidade no banco (US-2.3):** `orders_event_id_email_unique` em `(event_id, email)`. Erro MySQL 1062 nessa chave → 409 `already_purchased`. Com o collation padrão do MySQL 8 (`utf8mb4_0900_ai_ci`, case-insensitive), `Ana@x.com` e `ana@x.com` colidem — comportamento aceito.
- **Estoque nunca negativo (US-2.2, US-2.5, US-4.4):** colunas de estoque `unsigned` (`table.UnsignedInteger` ou equivalente do schema builder do Laravel for Go); a garantia primária é a checagem sob `FOR UPDATE`. Um decremento abaixo de zero falharia no banco em vez de gravar estoque negativo.
- **Lock pessimista:** `SELECT ... FROM events WHERE id = ? FOR UPDATE` pela PK — lock de uma única linha no InnoDB. `innodb_lock_wait_timeout` padrão (50 s); erros 1205/1213 → 409 `conflict`.
- **Denormalização intencional:** `events.remaining_tickets` guarda o estoque em vez de derivá-lo de `SUM(orders.quantity)`, para que o checkout leia e decremente a linha travada em O(1). `sold_tickets` em stats = `SUM(orders.quantity)`; invariante `sold_tickets + remaining_tickets = total_tickets`.
- **total_cents** gravado no pedido (= `quantity × price_cents` no momento da compra), devolvido no 201. Sem `unit_price_cents` (decisão do desenvolvedor).
- **FK:** `orders.event_id` com foreign key para `events.id`; o índice único composto também atende buscas por `event_id` (prefixo à esquerda), sem índice extra.
- **Reset (US-4.2):** apaga todas as linhas de `orders` (`DELETE`; hard delete, sem `deleted_at`) e atualiza `events.total_tickets` / `remaining_tickets`.
- **Sem soft deletes** em nenhuma tabela.
- **Conceitos não persistidos:**
  - *Preço* — persistido como inteiro em `price_cents` / `total_cents`; não há tabela de moeda (só BRL).
  - *Lock pessimista* — comportamento de transação, não dado.
  - *Pagamento simulado* — apenas espera de `PAYMENT_LATENCY_MS`; não gera registro.
  - *Conflito (409)* e *Validação (422)* — respostas HTTP derivadas em runtime; códigos `sold_out` / `already_purchased` / `conflict` não são gravados.
  - *Reset* — operação sobre `events` e `orders`, sem tabela própria (sem histórico de rodadas).
  - *Configuração* — vive no `.env` (`DATABASE_URL`, `APP_URL`, `PAYMENT_LATENCY_MS`), não no banco.
