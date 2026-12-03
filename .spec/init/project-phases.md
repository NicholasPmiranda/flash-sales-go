# Flash Sale de Ingressos (Go) — Project Phases

<!-- inputs: project-description.md@sha256:7d918f122beb user-stories.md@sha256:0db6c2c00076 database-schema.md@sha256:6a5848d6a1a2 -->

## Overview

O build segue **fundação primeiro, depois fluxos**: ambiente e banco (Phase 1), models relacionamento-completos e factories (Phase 2) e fundação de frontend com design tokens e componentes base (Phase 3). Em seguida vêm os fluxos da API — leitura de evento e stats (Phase 4), checkout concorrente (Phase 5), reset do benchmark (Phase 6) —, a tela de checkout montada sobre os componentes (Phase 7) e a verificação final com a suíte completa e a rodada k6 (Phase 8). São **8 fases**; o **MVP completo termina na Phase 8**, cujo critério de pronto é o critério do projeto: após reset com 100 ingressos e 5.000 compras simultâneas, stats mostra 100 vendidos, 0 restantes, nenhum estoque negativo e nenhum 5xx. As fases são referenciadas por número ao serem entregues a agentes.

Decisões já tomadas que valem para todas as fases: contrato HTTP canônico da project description (preço em centavos, 409 com `error` = `sold_out` | `already_purchased` | `conflict`, 422 no formato `{message, errors}` do framework); checagem de e-mail antes da de estoque; `innodb_lock_wait_timeout` padrão; porta via `SERVER_PORT` (configuração nativa do Laravel for Go); a tela consulta **`GET /api/events/{id}/stats`** a cada 1 s (precisa de total/vendidos para o contador do design); data/local do design **omitidos**; badge do header = **"Laravel for Go"**; 409 `conflict` exibido como card neutro. Antes de usar qualquer API do framework, o agente consulta os docs instalados em `$(go env GOMODCACHE)/go.laravel.com@v0.1.0/docs/` e as skills em `.agents/skills/` (regra do AGENTS.md).

**Conventions:**
- `[ ]` pending · `[x]` done in the codebase.
- Phases and sub-phases are numbered (`Phase 1`, `Phase 5.3`) for reference by AI agents.
- Business-logic tasks list the **feature tests** to generate; frontend-only tasks list validatable **acceptance criteria** and a **Design ref**.

---

## Phase 1: Fundação — Ambiente e Banco de Dados

**Goal:** ambiente lido do `.env`, tabelas `events` e `orders` migradas e evento semeado. · **Depends on:** none · **Covers:** US-4.3, tables `events`, `orders`, workflow 4 (padrão do seed)

Contexto para o agente: Laravel for Go `go.laravel.com v0.1.0`, MySQL InnoDB via `DATABASE_URL` (`mysql://…/flashsalesgo`). Skills: `database-and-models`, `writing-laravel-go-apps`. Docs: `configuration.md` (seção "Your own settings"), `database.md`, `schema.md`, `migrations.md`, `seeding.md`. Testes rodam em cópias `flashsalesgo_test_N` criadas pelo `RefreshDatabase` (usuário do banco precisa de permissão de CREATE DATABASE). Nunca executar nada em servidor de produção.

### Phase 1.1: Configuração de ambiente

- [x] **Task:** Driver MySQL registrado e conexão via `DATABASE_URL`
  - **Acceptance criteria:**
    - `bootstrap/app.go` registra `mysql.Driver` em `Drivers`.
    - `.env` define `DATABASE_URL=mysql://…/flashsalesgo`; nenhum dado de conexão fixo no código.
  - **Traces:** US-4.3 (configuração via ambiente)

- [ ] **Task:** Adicionar variáveis do projeto ao `.env` e `.env.example`
  - **Acceptance criteria:**
    - `.env` e `.env.example` contêm `PAYMENT_LATENCY_MS=50`, `SERVER_PORT=8000` (coerente com `APP_URL=http://localhost:8000`) e `DB_MAX_CONNECTIONS=10` (pool explícito; limita conexões abertas sob carga e evita "Too many connections" no MySQL).
    - `.env.example` passa a usar `DATABASE_URL=mysql://root:password@127.0.0.1:3306/flashsalesgo` como exemplo (sem segredos reais).
    - Nenhuma outra variável existente é removida.
  - **Traces:** US-4.3

- [ ] **Task:** Expor a latência de pagamento como setting da aplicação em `services/services.go`
  - **Acceptance criteria:**
    - `Services` ganha um campo (ex.: `Payment Payment` com `Latency time.Duration`) preenchido em `services.New` com `env.Int("PAYMENT_LATENCY_MS", 50)` convertido para milissegundos.
    - Variável ausente ou vazia → 50 ms; `0` → 0 (sem espera); valor não numérico → a aplicação recusa iniciar (comportamento nativo de `config.Env`).
    - Acesso via `services.From(ctx).Payment.Latency`; sem `os.Getenv` espalhado.
    - `tests/tests.go` adiciona `"PAYMENT_LATENCY_MS": "0"` ao mapa de `laraveltest.Env`.
  - **Feature tests:** `TestPaymentLatencyDefaultsTo50ms` → sem a variável, `services.From(client.Context()).Payment.Latency == 50ms`; `TestPaymentLatencyReadsEnv` → com `laraveltest.Env{"PAYMENT_LATENCY_MS":"0"}` a latência é 0.
  - **Traces:** US-4.3

### Phase 1.2: Migrations

- [ ] **Task:** Migration `create_events_table`
  - **Acceptance criteria:**
    - Novo arquivo em `database/migrations/` seguindo o padrão dos existentes (função `createEventsTable(ctx)` com `schema.Create`) e registrado em `migrations.All` após as migrations do scaffold.
    - Colunas: `id` (`table.ID()`), `name` string not null, `price_cents` integer `.Unsigned()`, `total_tickets` integer `.Unsigned()`, `remaining_tickets` integer `.Unsigned()`, `table.Timestamps()`.
    - Engine InnoDB (padrão do MySQL 8).
  - **Feature tests:** `TestEventsTableRejectsNegativeStock` → via `client.Context()`, um `UPDATE events SET remaining_tickets = remaining_tickets - N` que ficaria negativo falha (`db.FailureOf(err)` = `db.InvalidValue` ou erro) e não grava valor negativo.
  - **Traces:** table `events`, US-2.2

- [ ] **Task:** Migration `create_orders_table`
  - **Acceptance criteria:**
    - Colunas: `id`, `event_id` foreign key para `events.id`, `email` string not null, `quantity` unsigned tinyint (ou small/integer unsigned se tinyint não existir no schema builder), `total_cents` integer unsigned, `table.Timestamps()`.
    - Índice único composto `(event_id, email)` com nome `orders_event_id_email_unique`.
    - Registrada em `migrations.All` depois de `create_events_table`.
  - **Feature tests:** `TestOrdersTableRejectsDuplicateEmailPerEvent` → inserir dois pedidos com mesmo `event_id` e `email` via `client.Context()` retorna erro com `db.FailureOf(err) == db.UniqueViolation`; `TestOrdersTableAllowsSameEmailOnDifferentEvents` → mesmo e-mail em dois eventos distintos é aceito.
  - **Traces:** table `orders`, US-2.3

- [ ] **Task:** Rodar as migrations no banco de desenvolvimento local
  - **Acceptance criteria:**
    - `go run . migrate` (ou `laravel migrate`) conclui sem erro contra o MySQL local do `.env`.
    - Tabelas `events` e `orders` existem ao lado das do scaffold (`users`, `sessions`, `cache`, `jobs`…), que permanecem intocadas.
  - **Traces:** tables `events`, `orders`

### Phase 1.3: Seed do evento

- [ ] **Task:** Seeder do evento único e remoção do seed "Test User"
  - **Acceptance criteria:**
    - `database/seeders/seeders.go` cria (ou atualiza, de forma idempotente) o evento com `id = 1`, `name = "Beer and Code Conf 2026"`, `price_cents = 15000`, `total_tickets = 100`, `remaining_tickets = 100`.
    - O valor padrão 100 vive numa única constante Go reutilizada pelo reset (ex.: `models.DefaultTotalTickets = 100`), não duplicado.
    - O seed do "Test User" é removido; migration/model/factory de `users` permanecem.
    - Rodar `db:seed` duas vezes não cria um segundo evento.
  - **Feature tests:** `TestDatabaseSeederCreatesTheEvent` → `client.Seed()` e `AssertDatabaseHas("events", {name, price_cents: 15000, total_tickets: 100, remaining_tickets: 100})`; `TestDatabaseSeederIsIdempotent` → seed duas vezes resulta em 1 linha em `events`.
  - **Traces:** table `events`, US-1.1, US-4.2 (padrão do seed)

---

## Phase 2: Fundação — Models, Relacionamentos e Factories

**Goal:** models `Event` e `Order` completos, com relacionamentos e factories prontos para todas as fases. · **Depends on:** Phase 1 · **Covers:** tables `events`, `orders`; US-1.1, US-2.1, US-4.1

Contexto: skills `database-and-models` e `testing-laravel-go-apps`; docs `models.md`, `model-relationships.md`, `factories.md`. Siga o padrão de `models/user.go` e `database/factories/user.go`.

### Phase 2.1: Models

- [ ] **Task:** Model `Event` em `models/event.go`
  - **Acceptance criteria:**
    - Struct com `ID int64`, `Name string`, `PriceCents int`, `TotalTickets int`, `RemainingTickets int`, `CreatedAt`, `UpdatedAt`, mapeada para `events` com tags JSON snake_case.
    - Relacionamento **has many** `Orders` declarado conforme `model-relationships.md`.
    - Constante `DefaultTotalTickets = 100` (usada pelo seeder e pelo reset).
  - **Feature tests:** `TestEventHasManyOrders` → evento com 2 pedidos criados por factory carrega 2 `Orders` pelo relacionamento.
  - **Traces:** table `events`, US-1.1

- [ ] **Task:** Model `Order` em `models/order.go`
  - **Acceptance criteria:**
    - Struct com `ID int64`, `EventID int64`, `Email string`, `Quantity int`, `TotalCents int`, `CreatedAt`, `UpdatedAt`, mapeada para `orders`.
    - Relacionamento **belongs to** `Event`.
  - **Feature tests:** `TestOrderBelongsToEvent` → pedido criado por factory carrega o `Event` dono.
  - **Traces:** table `orders`, US-2.1

### Phase 2.2: Factories

- [ ] **Task:** Factories `Event` e `Order` em `database/factories/`
  - **Acceptance criteria:**
    - `factories.Event` gera nome fake, `PriceCents = 15000`, `TotalTickets = 100`, `RemainingTickets = 100`; aceita overrides por função (como `factories.User`).
    - `factories.Order` gera e-mail único, `Quantity` entre 1 e 4, `TotalCents = Quantity * 15000`, e permite associar a um evento (`.For("event", event)` ou equivalente documentado).
    - Testes nunca assumem `id = 1` (IDs auto-increment continuam entre testes; ver `testing.md`).
  - **Feature tests:** coberto pelos testes de relacionamento da Phase 2.1.
  - **Traces:** tables `events`, `orders`, US-5.1

---

## Phase 3: Fundação — Frontend (Design System e Componentes Base)

**Goal:** tokens visuais, fontes, layout e componentes reutilizáveis fiéis ao design, prontos para a tela de checkout. · **Depends on:** none (pode rodar em paralelo às Phases 1–2) · **Covers:** US-3.1, US-3.2 (componentes)

Contexto: Inertia v3 + React 19 + TypeScript + Tailwind 4 + Vite Plus. Skill `inertia-frontend`; docs `inertia.md`, `vite.md`. **Design ref:** `.spec/init/design/Flash Sale de Ingressos · Base de Design.html` — arquivo empacotado: abra no navegador. Contém duas páginas: **"Checkout Flash Sale"** (tela completa, 1280×800, com seletor de estados `disponivel | enviando | sucesso | esgotado | ja-comprou | validacao`) e **"Componentes e estados"** (cores, tipografia, botão, quantidade, campo de e-mail, contador, mensagens). Tokens extraídos do design:

- Cores: fundo `#0E0F12`, superfície `#16181D`, elevado `#1E2128`, borda `#2A2E37`, texto `#F3F3EF`, texto secundário `#A3A8B3`, placeholder/esgotado `#6F7580`, destaque (accent) `#FFB020` (hover de link `#FFC85C`), texto sobre accent `#14110A`, sucesso `#5EE0A8` (card `#10241B` / borda `#2D6A4F`), alerta `#FF8A6B` (barra/borda crítica `#FF7A59`, card `#26170F` / borda `#6B3A24`), card neutro borda `#3A3F4A`, texto de card `#C9CDD4`, rodapé `#8A909B`.
- Fontes: **Space Grotesk** 500/700 (títulos, botões), **Inter** 400/500/600 (texto), **JetBrains Mono** 500/700 (números, preço, status HTTP, stack).
- Animações: `pulse` (opacidade 1 → .3) e `spin` (rotação 360°).

### Phase 3.1: Tokens, fontes e layout raiz

- [ ] **Task:** Design tokens em `resources/css/app.css` e fontes no layout
  - **Acceptance criteria:**
    - `@theme` do Tailwind 4 define as cores acima com nomes semânticos (ex.: `--color-bg`, `--color-surface`, `--color-raised`, `--color-border`, `--color-fg`, `--color-muted`, `--color-accent`, `--color-success`, `--color-alert`…) e as famílias `--font-display` (Space Grotesk), `--font-sans` (Inter), `--font-mono` (JetBrains Mono).
    - Keyframes `pulse` e `spin` disponíveis como utilitários.
    - Estilos base: `body` com fundo `#0E0F12`; `focus-visible` de inputs/botões com outline 2px `#FFB020` e offset 2px; placeholder `#6F7580`.
    - `resources/views/app.html`: `lang="pt-BR"`, carrega Inter, Space Grotesk e JetBrains Mono (Google Fonts) no lugar das fontes Bunny do scaffold.
    - `resources/js/app.tsx`: cor de progresso do Inertia = `#FFB020`.
  - **Design ref:** `.spec/init/design/Flash Sale de Ingressos · Base de Design.html` → "Componentes e estados" (Cores, Tipografia)
  - **Traces:** US-3.1

- [ ] **Task:** Componente de layout `AppHeader`
  - **Acceptance criteria:**
    - Header com largura máx. 1120px, padding 24px 32px, flex com wrap e `space-between`.
    - Esquerda: quadrado 36×36 radius 10 em accent com ícone de raio (SVG `M13 2 4 14h7l-1 8 9-12h-7l1-8z`, stroke `#14110A`) + texto "Flash Sale" (Space Grotesk 700, 19px).
    - Direita: "Rodando em" (13px, `#A3A8B3`) + pill mono 700 13px com o texto **"Laravel for Go"** (fundo `#1E2128`, borda `#2A2E37`, radius 999px, padding 6px 12px).
  - **Design ref:** `.spec/init/design/Flash Sale de Ingressos · Base de Design.html` → "Checkout Flash Sale" (header)
  - **Traces:** US-3.1

### Phase 3.2: Componentes base

- [ ] **Task:** Componente `StockCounter`
  - **Acceptance criteria:**
    - Props: `remaining`, `total`, `sold`. Cartão superfície com título "Ingressos restantes" (15px, 600) e indicador "ao vivo · atualiza a cada 1s" com ponto verde `#5EE0A8` pulsando (1s).
    - Número `remaining` em JetBrains Mono 700 96px + "/ {total}" mono 24px `#A3A8B3`.
    - Barra de 10px (fundo `#2A2E37`, radius 999px, `transition: width .4s`) com largura = `pct%`, onde `pct = round(remaining / total * 100)` (total mínimo 1).
    - Estados de cor: `pct > 20` → número `#F3F3EF`, barra accent; `pct <= 20` → número `#FF8A6B`, barra `#FF7A59`; `remaining = 0` → número `#6F7580`, barra vazia.
    - Rodapé: "{sold} vendidos" à esquerda e "{pct}% do estoque" à direita (14px, `#A3A8B3`).
  - **Design ref:** `.spec/init/design/Flash Sale de Ingressos · Base de Design.html` → "Checkout Flash Sale" (contador) e "Componentes e estados" (Contador de estoque: normal, crítico, esgotado)
  - **Traces:** US-3.1

- [ ] **Task:** Componente `EmailField`
  - **Acceptance criteria:**
    - `label` "E-mail" (14px, 500) ligado ao input `id="email"`, `type="email"`, `autocomplete="email"`, placeholder "voce@email.com"; altura 52px, radius 12px, fundo `#0E0F12`, fonte Inter 16px.
    - Estados: vazio/normal (borda `#2A2E37`), foco (borda accent + `box-shadow 0 0 0 3px rgba(255,176,32,.2)`), inválido (borda `#FF7A59`, `aria-invalid="true"` e mensagem abaixo com badge mono "422" + texto em `#FF8A6B`).
    - A mensagem de erro é recebida por prop (texto vindo do estado da página).
  - **Design ref:** `.spec/init/design/Flash Sale de Ingressos · Base de Design.html` → "Componentes e estados" (Campo de e-mail: vazio, foco, inválido)
  - **Traces:** US-3.2, US-2.4

- [ ] **Task:** Componente `QuantitySelector`
  - **Acceptance criteria:**
    - `fieldset` com `legend` "Quantidade"; grade de 4 botões (`1`, `2`, `3`, `4`), 48px de altura, radius 12px, JetBrains Mono 700 16px.
    - Selecionado: fundo e borda accent, texto `#14110A`, `aria-pressed="true"`; demais: fundo transparente, borda `#2A2E37`, `aria-pressed="false"`.
    - Texto auxiliar "Até 4 ingressos por e-mail." (13px, `#A3A8B3`). Valor padrão 1. Nenhum valor fora de 1–4 é selecionável.
  - **Design ref:** `.spec/init/design/Flash Sale de Ingressos · Base de Design.html` → "Componentes e estados" (Quantidade)
  - **Traces:** US-3.2

- [ ] **Task:** Componente `BuyButton` com três estados
  - **Acceptance criteria:**
    - Padrão: `type="submit"`, texto "Comprar", 56px, radius 14px, fundo accent, texto `#14110A`, Space Grotesk 700 18px.
    - Enviando: desabilitado, `aria-busy="true"`, opacidade .75, spinner SVG girando (.8s) + "Processando compra…".
    - Esgotado: desabilitado, fundo `#1E2128`, borda `#2A2E37`, texto `#A3A8B3` "Esgotado", `cursor: not-allowed`.
  - **Design ref:** `.spec/init/design/Flash Sale de Ingressos · Base de Design.html` → "Componentes e estados" (Botão de compra: padrão, enviando, esgotado)
  - **Traces:** US-3.2

- [ ] **Task:** Componente `ResultMessage` (cards de retorno)
  - **Acceptance criteria:**
    - Variante **sucesso** (`role="status"`): fundo `#10241B`, borda `#2D6A4F`, ícone check verde, título "Compra confirmada" + badge "201", texto "Pedido #{id} · {N ingresso|N ingressos} para {email}" (`overflow-wrap: anywhere`).
    - Variante **esgotado** (`role="alert"`): fundo `#1E2128`, borda `#3A3F4A`, ícone círculo cortado em accent, título "Ingressos esgotados" + badge "409", texto "Não há estoque suficiente para essa quantidade.".
    - Variante **já comprou** (`role="alert"`): fundo `#26170F`, borda `#6B3A24`, ícone usuário-x `#FF8A6B`, título "Este e-mail já comprou" + badge "409", texto "Cada e-mail pode comprar uma única vez por evento.".
    - Variante **conflito** (`role="alert"`, sem design próprio — decisão: card neutro igual ao esgotado): título "Tente novamente" + badge "409", texto "Não foi possível concluir a compra. Tente novamente.".
    - Cards com padding 16px, radius 14px, gap 12px; badges em JetBrains Mono 11px com borda radius 6px.
  - **Design ref:** `.spec/init/design/Flash Sale de Ingressos · Base de Design.html` → "Componentes e estados" (Mensagens de retorno) e "Checkout Flash Sale" (estados sucesso/esgotado/ja-comprou)
  - **Traces:** US-3.2, US-2.1, US-2.2, US-2.3, US-2.5

- [ ] **Task:** Checagem de tipos e lint do frontend base
  - **Acceptance criteria:**
    - `npm run types:check` e `npm run check` passam sem erros com os novos componentes.
  - **Traces:** US-3.1, US-3.2

---

## Phase 4: API de Leitura — Evento e Estatísticas

**Goal:** `GET /api/events/{id}` e `GET /api/events/{id}/stats` com payloads idênticos ao contrato. · **Depends on:** Phase 2 · **Covers:** US-1.1, US-4.1, workflows 1 e 3

Contexto: rotas em `routes/api.go` (grupo `api`, sem sessão/CSRF; prefixo `/api` aplicado pelo framework). Handlers resource-oriented (AGENTS.md): `handlers/events` (`Show`) e sub-recurso `handlers/events/stats` (`Show`). Docs: `routing.md`, `handlers.md`, `responses.md`, `queries.md`. A rota usa parâmetro (`/events/{event}`) para que testes com IDs ≠ 1 funcionem; em produção o evento semeado tem id 1.

### Phase 4.1: Consultar evento

- [ ] **Task:** `GET /api/events/{event}` → `events.Show`
  - **Acceptance criteria:**
    - 200 com exatamente `{"id":<int>,"name":"…","price_cents":<int>,"remaining_tickets":<int>}` — sem `total_tickets`, sem timestamps, sem campos extras.
    - Valores numéricos são inteiros JSON.
    - Evento inexistente (ex.: `/api/events/999999`) → 404; id não numérico → 404.
    - Leitura sem lock e sem transação.
  - **Feature tests:** `TestShowEventReturnsPublicData` → factory event; `GetJSON` retorna 200 e `AssertExactJSON` com os 4 campos; `TestShowEventReflectsRemainingTickets` → evento com `remaining_tickets = 37` retorna 37; `TestShowMissingEventReturns404`.
  - **Traces:** US-1.1, table `events`

### Phase 4.2: Estatísticas

- [ ] **Task:** `GET /api/events/{event}/stats` → `events/stats.Show`
  - **Acceptance criteria:**
    - 200 com exatamente `{"total_tickets":<int>,"sold_tickets":<int>,"orders_count":<int>,"remaining_tickets":<int>}`.
    - `sold_tickets = SUM(orders.quantity)` do evento (0 sem pedidos, nunca `null`); `orders_count = COUNT(orders)` do evento; `total_tickets` e `remaining_tickets` lidos de `events`.
    - Evento inexistente → 404.
  - **Feature tests:** `TestStatsWithoutOrders` → `{total:100, sold:0, orders_count:0, remaining:100}`; `TestStatsSumsQuantitiesAndCountsOrders` → evento total 100/restante 95 com pedidos de quantity 2 e 3 → `sold_tickets = 5`, `orders_count = 2`, `remaining_tickets = 95`; `TestStatsIgnoresOrdersOfOtherEvents`; `TestStatsMissingEventReturns404`.
  - **Traces:** US-4.1, tables `events`, `orders`

### Phase 4.3: Limpeza de rotas do scaffold

- [ ] **Task:** Remover `GET /api/version` e seu teste
  - **Acceptance criteria:**
    - `routes/api.go` registra apenas as rotas do contrato (eventos, stats, checkout, reset — as duas últimas nas Phases 5 e 6); `/api/version` responde 404.
    - `tests/feature/api_test.go` removido ou substituído pelos testes desta fase.
    - `/up` (health do framework) permanece.
  - **Traces:** US-1.1 (contrato de rotas idêntico entre stacks)

---

## Phase 5: Checkout Concorrente

**Goal:** `POST /api/checkout` com validação, transação com `LockForUpdate`, pagamento simulado e mapeamento de toda falha de concorrência para 409. · **Depends on:** Phases 1, 2, 4 · **Covers:** US-2.1, US-2.2, US-2.3, US-2.4, US-2.5, US-4.3, workflow 2

Contexto: skills `validation-and-input`, `database-and-models`; docs `validation.md` (`r.Validate`, `validation.For`, regra `Exists`, resposta 422 JSON), `database.md` (`db.Transaction` / `db.TransactionValue`, `db.FailureOf`: `db.UniqueViolation`, `db.Deadlock`, `db.LockTimeout`), `queries.md` (`LockForUpdate`). Handler `handlers/orders` com `Store` (rota `POST /checkout` no grupo api). A lógica de compra fica numa função de domínio coesa (ex.: `models.PlaceOrder(ctx, eventID, email, quantity)` ou pacote `checkout`), retornando erros sentinela (`ErrSoldOut`, `ErrAlreadyPurchased`, `ErrConflict`); o handler só valida, chama e traduz para HTTP. **Nos testes, cada cliente roda numa transação nunca comitada e a transação da aplicação vira savepoint — concorrência real é verificada na Phase 8 com k6, não em feature tests.**

### Phase 5.1: Validação de entrada

- [ ] **Task:** Request tipado e regras de validação do checkout
  - **Acceptance criteria:**
    - Corpo JSON `{event_id, email, quantity}` validado antes de qualquer transação.
    - `event_id`: obrigatório, inteiro, existente em `events` (regra `Exists`) — inexistente → 422 com erro em `event_id`.
    - `email`: obrigatório, e-mail válido, até 255 caracteres.
    - `quantity`: obrigatório, inteiro, entre 1 e 4 (0, 5, -1, 2.5 e `"abc"` → 422).
    - 422 no formato do framework: `{"message":"<primeiro erro> (and N more error[s])","errors":{"campo":["…"]}}`, listando todos os campos inválidos de uma vez.
    - JSON malformado ou corpo vazio → 4xx (422 ou 400), nunca 5xx.
    - Falha de validação não abre transação e não altera `events`/`orders`.
  - **Feature tests:** `TestCheckoutRejectsInvalidEmail` → 422 com `errors.email`; `TestCheckoutRejectsMissingEmail`; `TestCheckoutRejectsQuantityZero` / `…Five` → 422 com `errors.quantity`; `TestCheckoutAcceptsQuantityBounds` → 1 e 4 retornam 201 (e-mails diferentes); `TestCheckoutRejectsUnknownEvent` → 422 com `errors.event_id`; `TestCheckoutListsAllInvalidFields` → e-mail e quantity inválidos juntos geram as duas chaves; `TestCheckoutValidationDoesNotTouchStock` → `remaining_tickets` inalterado e 0 pedidos.
  - **Traces:** US-2.4

### Phase 5.2: Fluxo transacional de compra

- [ ] **Task:** Função de domínio de compra com lock pessimista
  - **Acceptance criteria:**
    - Ordem exata dentro de **uma** `db.Transaction`: (1) `SELECT … FROM events WHERE id = ? FOR UPDATE` via `LockForUpdate`; (2) se já existe pedido com (`event_id`, `email`) → `ErrAlreadyPurchased`; (3) se `quantity > remaining_tickets` → `ErrSoldOut`; (4) espera de `services.From(ctx).Payment.Latency` (pular quando 0; respeitar cancelamento do contexto); (5) `remaining_tickets -= quantity`; (6) insert do pedido com `total_cents = quantity * price_cents`; (7) commit.
    - Qualquer erro retornado desfaz a transação (nenhum pedido, estoque intacto).
    - A checagem de e-mail vem antes da de estoque: e-mail repetido recebe `already_purchased` mesmo com o evento esgotado.
    - `remaining_tickets` nunca fica negativo (garantido pela checagem sob lock e pela coluna unsigned).
  - **Feature tests:** `TestCheckoutCreatesOrderAndDecrementsStock` → 201; `AssertDatabaseHas("orders", {event_id, email, quantity: 2, total_cents: 30000})`; `remaining_tickets` 100 → 98; `TestCheckoutSellsExactlyTheRemainingStock` → restam 2, quantity 2 → 201 e `remaining_tickets = 0`; `TestCheckoutRespectsPaymentLatency` → com `PAYMENT_LATENCY_MS=50` a requisição leva ≥ 50 ms (com 0, sem espera).
  - **Traces:** US-2.1, US-2.2, US-4.3, tables `events`, `orders`

- [ ] **Task:** `POST /api/checkout` → `orders.Store` com resposta 201
  - **Acceptance criteria:**
    - Rota registrada em `routes/api.go`.
    - 201 com exatamente `{"id":<int>,"event_id":<int>,"email":"…","quantity":<int>,"total_cents":<int>}` (sem timestamps).
    - Handler enxuto: validação → função de domínio → tradução de erro.
  - **Feature tests:** `TestCheckoutReturns201WithOrderPayload` → `AssertStatus(201)` e `AssertExactJSON` com o id retornado pela aplicação (não assumir id fixo).
  - **Traces:** US-2.1

### Phase 5.3: Conflitos (409) e robustez sob concorrência

- [ ] **Task:** Tradução de erros de domínio e de banco para 409
  - **Acceptance criteria:**
    - `ErrSoldOut` → 409 `{"error":"sold_out","message":"Ingressos esgotados."}`.
    - `ErrAlreadyPurchased` **e** `db.FailureOf(err) == db.UniqueViolation` (corrida no índice `orders_event_id_email_unique`) → 409 `{"error":"already_purchased","message":"Este e-mail já comprou ingressos para este evento."}`.
    - `db.Deadlock` e `db.LockTimeout` (MySQL 1213/1205) → 409 `{"error":"conflict","message":"Não foi possível concluir a compra. Tente novamente."}`.
    - Nenhum desses caminhos gera 5xx; mensagens exatamente como acima (contrato canônico das 3 stacks).
    - Usa o `innodb_lock_wait_timeout` padrão (50 s); nenhum ajuste de timeout de sessão.
  - **Feature tests:** `TestCheckoutSoldOutReturns409` → evento com `remaining_tickets = 0` → 409 `sold_out`, 0 pedidos novos; `TestCheckoutPartialStockReturns409` → restam 1, quantity 2 → 409 `sold_out` e `remaining_tickets` continua 1; `TestCheckoutDuplicateEmailReturns409` → segunda compra com o mesmo e-mail → 409 `already_purchased`, estoque decrementado só uma vez, 1 pedido; `TestCheckoutDuplicateEmailWinsOverSoldOut` → e-mail que já comprou num evento agora esgotado recebe `already_purchased`; `TestCheckoutSameEmailAfterResetIsAccepted` (após Phase 6) ; `TestConflictErrorsMapTo409` → teste direto da função de tradução: erros classificados como `db.Deadlock`, `db.LockTimeout` e `db.UniqueViolation` resultam em 409 com o `error` correto (construir/obter erros reais do driver MySQL ou envolver a classificação numa função testável).
  - **Traces:** US-2.2, US-2.3, US-2.5

- [ ] **Task:** Pool de conexões dimensionado para carga
  - **Acceptance criteria:**
    - A aplicação usa `DB_MAX_CONNECTIONS` do `.env` (Phase 1.1); o total fica abaixo do `max_connections` do MySQL local (padrão 151), de modo que requisições excedentes aguardam no pool do Go em vez de receber "Too many connections".
    - Nenhum valor de pool fixo no código.
  - **Traces:** US-2.5, US-4.3

---

## Phase 6: Reset do Benchmark

**Goal:** `POST /api/admin/reset` apaga pedidos e restaura o estoque para `total_tickets` informado ou padrão. · **Depends on:** Phases 2, 4 · **Covers:** US-4.2, workflow 4

Contexto: sub-recurso dedicado `handlers/admin/reset` com `Store` (rota `POST /admin/reset` no grupo api, **sem autenticação**). Docs: `validation.md`, `database.md`. Como existe um único evento (em testes, o criado pela factory), o reset atualiza o(s) evento(s) existente(s) e responde com as stats do evento.

### Phase 6.1: Reset

- [ ] **Task:** `POST /api/admin/reset` → `admin/reset.Store`
  - **Acceptance criteria:**
    - Corpo opcional `{"total_tickets": N}`; `N` inteiro ≥ 1. Sem corpo, `{}` ou sem a chave → `models.DefaultTotalTickets` (100).
    - `total_tickets` inválido (0, negativo, `2.5`, `"abc"`) → 422 no formato do framework com `errors.total_tickets`, sem alterar dados.
    - Em uma transação: `DELETE` de **todas** as linhas de `orders` e `UPDATE events SET total_tickets = N, remaining_tickets = N`.
    - 200 com o mesmo corpo de stats: `{"total_tickets":N,"sold_tickets":0,"orders_count":0,"remaining_tickets":N}`.
    - Após o reset, um e-mail que já tinha comprado pode comprar de novo.
  - **Feature tests:** `TestResetWithTotalTickets` → evento com pedidos; reset `{total_tickets: 100}` → 200 `{100,0,0,100}`, `AssertDatabaseCount("orders", 0)`; `TestResetWithoutBodyUsesSeedDefault` → evento com total 5 → reset sem corpo → `total_tickets = 100`; `TestResetRejectsInvalidTotalTickets` → 0 e -1 → 422 e pedidos preservados; `TestResetAllowsRepurchaseWithSameEmail` → compra, reset, mesma compra → 201.
  - **Traces:** US-4.2, tables `events`, `orders`

---

## Phase 7: Tela de Checkout

**Goal:** página pública `GET /` fiel ao design, com contador ao vivo e compra pela tela. · **Depends on:** Phases 3, 4, 5 · **Covers:** US-3.1, US-3.2, workflow 5

Contexto: skill `inertia-frontend`; docs `inertia.md`. Handler `handlers/checkout` com `Show` renderizando a página Inertia `Checkout` (`resources/js/pages/Checkout.tsx`), composta pelos componentes da Phase 3. A página consulta **`GET /api/events/{id}/stats`** a cada 1 s (decisão do desenvolvedor: o contador precisa de total e vendidos) e envia a compra com `fetch` em JSON para `POST /api/checkout` (grupo api, sem CSRF). **Design ref:** `.spec/init/design/Flash Sale de Ingressos · Base de Design.html` → "Checkout Flash Sale". Data e local do design são **omitidos** (não existem no contrato).

### Phase 7.1: Rota e props da página

- [ ] **Task:** `GET /` → `checkout.Show` e remoção da Welcome
  - **Acceptance criteria:**
    - `routes/web.go` aponta `/` para `checkout.Show`; `handlers/welcome`, `resources/js/pages/Welcome.tsx`, `terrain.ts`/`terrain.wgsl` e `tests/feature/welcome_test.go` são removidos (dependências `vgpu`/`@vgpu/wgsl` e o plugin `wgslVitePlugin` saem se não forem mais usados).
    - Renderiza Inertia `Checkout` com props `event: {id, name, price_cents}` e `stats: {total_tickets, sold_tickets, orders_count, remaining_tickets}` do evento (o primeiro/único evento; id 1 após o seed).
    - Sem evento cadastrado → 404.
  - **Feature tests:** `TestCheckoutPageRenders` → factory event; `Get("/")` → `AssertOK().AssertInertia("Checkout")` e `AssertProp` de `event.name`, `event.price_cents` e `stats.remaining_tickets`; `TestCheckoutPageWithoutEventReturns404`.
  - **Traces:** US-3.1, table `events`

### Phase 7.2: Página `Checkout.tsx`

- [ ] **Task:** Layout e conteúdo do evento
  - **Acceptance criteria:**
    - Fundo `#0E0F12`, `AppHeader`, `main` com largura máx. 1120px, padding 16px 32px 64px, flex com wrap e gap 32px: `section` (`flex: 999 1 520px`) + `aside` (`flex: 1 1 380px`), empilhando em telas estreitas.
    - `section`: selo "Venda relâmpago" (13px, 600, uppercase, letter-spacing .08em, accent, ponto pulsando 1.2s), `h1` com o nome do evento (Space Grotesk 700, 56px, line-height 1.05) e `StockCounter`. **Sem** linha de data/local.
    - `aside` (superfície, borda `#2A2E37`, radius 20px, padding 28px): título "Garanta seu ingresso" (Space Grotesk 700, 24px), linha "Preço unitário" com o preço em JetBrains Mono, formulário e rodapé "Pagamento simulado · um pedido por e-mail" (12px, `#8A909B`, centralizado).
    - Preço formatado de `price_cents` com `Intl.NumberFormat('pt-BR', {style:'currency', currency:'BRL'})` (15000 → "R$ 150,00").
    - Sem login, carrinho ou etapas extras.
  - **Design ref:** `.spec/init/design/Flash Sale de Ingressos · Base de Design.html` → "Checkout Flash Sale" (estado `disponivel`)
  - **Traces:** US-3.1

- [ ] **Task:** Polling do contador a cada 1 segundo
  - **Acceptance criteria:**
    - A cada 1000 ms a página faz `GET /api/events/{event.id}/stats` e atualiza `StockCounter` (`remaining`, `total`, `sold`) sem recarregar.
    - Intervalo limpo ao desmontar; falha de rede mantém o último valor sem quebrar a tela.
    - Quando `remaining_tickets` chega a 0 o botão vira "Esgotado" (desabilitado) e o card de esgotado aparece; se um reset devolver estoque, a tela volta ao estado disponível no próximo ciclo.
  - **Design ref:** `.spec/init/design/Flash Sale de Ingressos · Base de Design.html` → "Checkout Flash Sale" (contador "ao vivo · atualiza a cada 1s"; estado `esgotado`)
  - **Traces:** US-3.1, US-4.1

- [ ] **Task:** Formulário de compra e estados de resultado
  - **Acceptance criteria:**
    - `form` com `noValidate`: `EmailField`, `QuantitySelector` (padrão 1), linha "Total" com "{qty} × {preço}" em mono 18px 700 sobre borda superior `#2A2E37`, e `BuyButton`.
    - Submit envia `POST /api/checkout` com `{"event_id": event.id, "email", "quantity"}` (`Content-Type` e `Accept` `application/json`); botão em estado "Processando compra…" durante o envio; envio duplo bloqueado.
    - 201 → `ResultMessage` sucesso com "Pedido #{id} · {N ingresso(s)} para {email}".
    - 409 `sold_out` → card esgotado; 409 `already_purchased` → card "Este e-mail já comprou"; 409 `conflict` → card neutro "Tente novamente" e botão volta a "Comprar".
    - 422 → erro de `email` exibido no `EmailField` como "Informe um e-mail válido." com badge 422 (borda `#FF7A59`, `aria-invalid`); erros de outros campos exibidos com a mensagem do servidor. Editar o e-mail limpa o erro.
    - Erro inesperado (rede/5xx) → mensagem genérica de tentar novamente, sem travar o formulário.
    - Após qualquer resposta o próximo polling reflete o estoque real.
  - **Design ref:** `.spec/init/design/Flash Sale de Ingressos · Base de Design.html` → "Checkout Flash Sale" (estados `enviando`, `sucesso`, `esgotado`, `ja-comprou`, `validacao`) e "Componentes e estados"
  - **Traces:** US-3.2, US-2.1, US-2.2, US-2.3, US-2.4

- [ ] **Task:** Verificação visual e de qualidade da tela
  - **Acceptance criteria:**
    - `npm run types:check`, `npm run check` e `npm run build` passam.
    - Com `npm run dev` e o banco semeado, `http://localhost:8000/` exibe "Beer and Code Conf 2026", "R$ 150,00", contador "100 / 100", e reproduz visualmente cada estado do design (comparação lado a lado em 1280×800).
    - Comprar pela tela decrementa o contador em até 1 s.
  - **Design ref:** `.spec/init/design/Flash Sale de Ingressos · Base de Design.html`
  - **Traces:** US-3.1, US-3.2

---

## Phase 8: Verificação Final e Rodada de Stress

**Goal:** suíte verde, código formatado e critério de pronto do MVP comprovado com k6. · **Depends on:** Phases 1–7 · **Covers:** US-5.1, US-4.4, US-2.5

Contexto: rodar tudo localmente, no modo de desenvolvimento padrão (`npm run dev` / `go run .`), sem Docker. **Nunca** executar nada em servidor de produção. k6 não está instalado nesta máquina — o operador instala antes da rodada.

### Phase 8.1: Qualidade e suíte de testes

- [ ] **Task:** Suíte de feature tests completa e verde
  - **Acceptance criteria:**
    - `go test ./...` passa, com `PAYMENT_LATENCY_MS=0` aplicado em `tests/tests.go`.
    - A suíte cobre, no mínimo: compra bem-sucedida (201 + estoque decrementado), esgotamento (409 `sold_out`, estoque não negativo), compra repetida (409 `already_purchased`), validação (422 para e-mail inválido e quantity 0/5) e reset (com e sem `total_tickets`).
    - Nenhum teste assume `id = 1`.
  - **Feature tests:** agrega os testes das Phases 1–7.
  - **Traces:** US-5.1

- [ ] **Task:** Formatação, vet e lint
  - **Acceptance criteria:**
    - `gofmt -l .` sem saída; `go vet ./...` sem avisos; `npm run types:check` e `npm run check` sem erros.
  - **Traces:** US-5.1

### Phase 8.2: Rodada de stress com k6

- [ ] **Task:** Script k6 de checkout em `tests/load/checkout.js`
  - **Acceptance criteria:**
    - Lê a URL base de variável de ambiente do k6 (ex.: `__ENV.BASE_URL`, padrão `http://localhost:8000`); nada fixo além do padrão.
    - `setup()` chama `POST /api/admin/reset` com `{"total_tickets":100}`.
    - Dispara 5.000 `POST /api/checkout` simultâneos (ex.: executor `shared-iterations` com 5.000 iterações e VUs altos) com e-mails únicos por iteração e `quantity` 1–4.
    - Thresholds: zero respostas 5xx; todos os status ∈ {201, 409, 422}.
    - `teardown()` lê `GET /api/events/1/stats` e falha se `sold_tickets != 100`, `remaining_tickets != 0` ou `sold_tickets + remaining_tickets != total_tickets`.
  - **Traces:** US-4.4, US-2.5

- [ ] **Task:** Executar a rodada de aceite do MVP
  - **Acceptance criteria:**
    - Com `go run . migrate`, `go run . db:seed` e o servidor local no ar (`PAYMENT_LATENCY_MS=50`), `k6 run tests/load/checkout.js` termina com todos os thresholds verdes.
    - `GET /api/events/1/stats` após a rodada: `sold_tickets = 100`, `remaining_tickets = 0`, nenhum estoque negativo; `SELECT SUM(quantity) FROM orders` = 100.
    - Zero respostas 5xx. Se aparecerem, investigar pool (`DB_MAX_CONNECTIONS`), mapeamento de erros (Phase 5.3) e timeouts do servidor antes de considerar a fase concluída.
    - Repetir com `PAYMENT_LATENCY_MS=0` com o mesmo resultado.
  - **Traces:** US-4.4, US-2.5, tables `events`, `orders`

## Open Questions

- **Divergência com os artefatos anteriores:** a tela consulta `GET /api/events/{id}/stats` (decisão desta etapa), enquanto `project-description.md` (workflow 5) e US-3.1 dizem `GET /api/events/1`. Atualizar os dois documentos para registrar a decisão (isso marcará os artefatos seguintes como stale no `/init`).
- **Open Questions da project description já resolvidas aqui:** lock timeout = padrão do MySQL (50 s); porta = `SERVER_PORT` nativo do framework (8000). Remover essas questões da `project-description.md`.
- **Remoção de `GET /api/version` e da página Welcome** (Phases 4.3 e 7.1) assume que o contrato deve expor só as 5 rotas — confirmar.
