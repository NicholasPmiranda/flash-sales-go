# Flash Sale de Ingressos (Go) — User Stories

<!-- inputs: project-description.md@sha256:7d918f122beb -->

## Overview

Flash Sale de Ingressos é um MVP de checkout para vender ingressos de **um único evento com estoque limitado**, implementado em Laravel for Go como uma das três stacks do benchmark da Beer and Code (PHP, Go, Rust) e submetido a stress test com k6. O comportamento externo (rotas, payloads, status e regras) é o contrato canônico definido na project description; a regra central é **nunca vender além do estoque**, **um pedido por e-mail por evento** e **nenhum 5xx por concorrência**.

O sistema atende quem compra ingressos pela tela pública ou pela API, quem prepara e mede as rodadas de benchmark, e quem mantém a implementação com testes de feature.

**User Types:**
- **Comprador** - pessoa (ou script k6 simulando uma) que consulta o evento e tenta comprar de 1 a 4 ingressos informando um e-mail, sem login.
- **Operador do benchmark** - quem prepara cada rodada (reset), configura a latência de pagamento e confere as estatísticas após o k6; sem autenticação.
- **Desenvolvedor** - quem mantém a implementação Go e precisa de testes de feature que provem as regras de negócio.

---

## 1. Consulta do Evento

### US-1.1: Consultar dados públicos do evento
**As a** Comprador
**I want to** consultar `GET /api/events/1`
**So that** eu saiba o nome, o preço e quantos ingressos ainda restam

**Acceptance Criteria:**
- [ ] `GET /api/events/1` responde **200** com exatamente `{"id":1,"name":"Beer and Code Conf 2026","price_cents":15000,"remaining_tickets":<int>}` após o seed.
- [ ] `price_cents` e `remaining_tickets` são inteiros JSON (não strings, não float).
- [ ] `remaining_tickets` reflete o estoque atual após compras e resets.
- [ ] `GET /api/events/{id}` com id inexistente (ex.: 999) responde **404**.

**Expected Result:** Qualquer cliente obtém o estado atual do evento em um payload idêntico ao das outras duas stacks.

---

## 2. Compra de Ingressos

### US-2.1: Comprar ingressos com sucesso
**As a** Comprador
**I want to** enviar `POST /api/checkout` com `{"event_id":1,"email":"...","quantity":N}`
**So that** eu garanta meus ingressos

**Acceptance Criteria:**
- [ ] Com estoque suficiente e e-mail inédito, responde **201** com `{"id":<int>,"event_id":1,"email":"...","quantity":N,"total_cents":N*price_cents}`.
- [ ] `remaining_tickets` do evento diminui exatamente `quantity`.
- [ ] Um pedido é persistido com `event_id`, `email`, `quantity` e `total_cents`.
- [ ] O fluxo roda em uma única transação: `SELECT ... FOR UPDATE` no evento → checagem de e-mail → checagem de estoque → espera de `PAYMENT_LATENCY_MS` → decremento → insert do pedido → commit.
- [ ] Comprar exatamente o estoque restante (ex.: restam 2, quantity 2) é aceito e deixa `remaining_tickets = 0`.

**Expected Result:** Pedido registrado, estoque decrementado e resposta 201 com os dados do pedido.

---

### US-2.2: Ser recusado quando não há estoque suficiente
**As a** Comprador
**I want to** receber uma resposta clara quando não há ingressos suficientes
**So that** eu saiba que o evento esgotou (ou que pedi mais do que resta)

**Acceptance Criteria:**
- [ ] Se `quantity > remaining_tickets`, responde **409** com `{"error":"sold_out","message":"Ingressos esgotados."}`.
- [ ] Vale também para estoque parcial (ex.: restam 1, quantity 2 → 409 `sold_out`).
- [ ] A transação é desfeita: nenhum pedido criado e `remaining_tickets` inalterado.
- [ ] `remaining_tickets` nunca fica negativo.

**Expected Result:** Tentativa recusada com 409 `sold_out` sem efeito colateral no banco.

---

### US-2.3: Impedir mais de uma compra por e-mail
**As a** Comprador
**I want to** ser impedido de comprar duas vezes com o mesmo e-mail no evento
**So that** os ingressos sejam distribuídos de forma justa

**Acceptance Criteria:**
- [ ] Segunda compra com o mesmo `email` para o mesmo `event_id` responde **409** com `{"error":"already_purchased","message":"Este e-mail já comprou ingressos para este evento."}`.
- [ ] A checagem de e-mail ocorre antes da checagem de estoque: e-mail repetido recebe `already_purchased` mesmo com o evento esgotado.
- [ ] O banco tem índice único em (`event_id`, `email`); violação desse índice sob concorrência é convertida em 409 `already_purchased` (nunca 5xx).
- [ ] O estoque não é decrementado na tentativa recusada.

**Expected Result:** No máximo um pedido por e-mail por evento, garantido pela aplicação e pelo banco.

---

### US-2.4: Receber erros de validação
**As a** Comprador
**I want to** saber quais campos estão inválidos
**So that** eu possa corrigir e tentar de novo

**Acceptance Criteria:**
- [ ] `email` ausente ou inválido → **422**.
- [ ] `quantity` ausente, não inteiro, `0` ou `5` → **422**; `1` e `4` são aceitos.
- [ ] `event_id` ausente ou inexistente (ex.: 999) → **422**.
- [ ] Corpo no estilo Laravel: `{"message":"<primeiro erro>","errors":{"<campo>":["<mensagem>"]}}`, listando todos os campos inválidos.
- [ ] Validação ocorre antes de abrir a transação; nenhum lock é tomado e nada é gravado.

**Expected Result:** Requisição inválida rejeitada com 422 e erros por campo, sem tocar no estoque.

---

### US-2.5: Comprar sob alta concorrência sem overselling nem 5xx
**As a** Comprador
**I want to** que milhares de compras simultâneas sejam tratadas corretamente
**So that** ninguém receba ingresso inexistente e nenhuma requisição falhe com erro de servidor

**Acceptance Criteria:**
- [ ] Soma de `quantity` dos pedidos nunca excede o `total_tickets` definido no último reset.
- [ ] Lock wait timeout (MySQL 1205) e deadlock (MySQL 1213) durante o checkout viram **409** `{"error":"conflict","message":"Não foi possível concluir a compra. Tente novamente."}`.
- [ ] Usa o `innodb_lock_wait_timeout` padrão do MySQL (50 s); nenhuma configuração extra de timeout.
- [ ] Nenhuma resposta 5xx em `POST /api/checkout` causada por concorrência.

**Expected Result:** Sob carga, cada requisição termina em 201, 409 ou 422 — nunca 5xx — e o estoque fica consistente.

---

## 3. Tela de Checkout

### US-3.1: Ver o evento com contador ao vivo
**As a** Comprador
**I want to** abrir `GET /` e ver nome, preço e ingressos restantes atualizando sozinhos
**So that** eu acompanhe a disponibilidade em tempo real

**Acceptance Criteria:**
- [ ] `GET /` responde **200** e renderiza uma página Inertia + React, sem login.
- [ ] Mostra nome do evento, preço formatado em reais a partir de `price_cents` (ex.: `R$ 150,00`) e ingressos restantes.
- [ ] A página consulta `GET /api/events/1` a cada **1 segundo** e atualiza o contador sem recarregar.
- [ ] Não há carrinho, login nem etapas extras.

**Expected Result:** Tela pública com dados do evento e contador atualizado a cada segundo.

---

### US-3.2: Comprar pela tela e ver o resultado
**As a** Comprador
**I want to** informar e-mail, escolher quantidade de 1 a 4 e clicar em Comprar
**So that** eu compre sem usar a API diretamente

**Acceptance Criteria:**
- [ ] Formulário com campo de e-mail, seletor de quantidade com opções 1, 2, 3 e 4 e botão **Comprar**.
- [ ] O botão envia `POST /api/checkout` em JSON com `event_id`, `email` e `quantity`.
- [ ] 201 → mensagem de sucesso; 409 `sold_out` → mensagem de esgotado; 409 `already_purchased` → mensagem de e-mail já utilizado; 409 `conflict` → mensagem para tentar novamente.
- [ ] 422 → mensagens de erro exibidas junto aos campos correspondentes.

**Expected Result:** O comprador conclui ou entende por que não concluiu a compra na própria tela.

---

## 4. Operação do Benchmark

### US-4.1: Consultar estatísticas do evento
**As a** Operador do benchmark
**I want to** consultar `GET /api/events/1/stats`
**So that** eu verifique o resultado de cada rodada

**Acceptance Criteria:**
- [ ] Responde **200** com `{"total_tickets":<int>,"sold_tickets":<int>,"orders_count":<int>,"remaining_tickets":<int>}`.
- [ ] `sold_tickets` = soma de `quantity` dos pedidos; `orders_count` = número de pedidos.
- [ ] Invariante `sold_tickets + remaining_tickets = total_tickets` e `remaining_tickets >= 0`.
- [ ] Evento inexistente → **404**.

**Expected Result:** Números consistentes que permitem auditar a rodada.

---

### US-4.2: Resetar o evento para uma nova rodada
**As a** Operador do benchmark
**I want to** chamar `POST /api/admin/reset` com `total_tickets` opcional
**So that** cada rodada comece de um estado conhecido

**Acceptance Criteria:**
- [ ] Sem autenticação.
- [ ] Apaga **todos** os pedidos.
- [ ] Com `{"total_tickets":N}` (inteiro ≥ 1), define `total_tickets` e `remaining_tickets` do evento para N.
- [ ] Sem corpo ou sem `total_tickets`, restaura para o padrão do seed (100).
- [ ] `total_tickets` inválido (0, negativo, não inteiro) → **422** no formato estilo Laravel.
- [ ] Responde **200** com o corpo de stats, ex.: `{"total_tickets":100,"sold_tickets":0,"orders_count":0,"remaining_tickets":100}`.
- [ ] Após o reset, e-mails que já compraram podem comprar de novo.

**Expected Result:** Evento com estoque restaurado e nenhum pedido.

---

### US-4.3: Configurar a latência do pagamento simulado
**As a** Operador do benchmark
**I want to** ajustar `PAYMENT_LATENCY_MS` no `.env`
**So that** eu controle o tempo de lock por compra em cada cenário

**Acceptance Criteria:**
- [ ] `PAYMENT_LATENCY_MS` presente no `.env` e no `.env.example` com valor `50`.
- [ ] Ausente → padrão 50 ms; `0` → sem espera.
- [ ] A espera ocorre dentro da transação, com a linha do evento travada, entre a checagem de estoque e o decremento.
- [ ] Nenhum parâmetro de ambiente (banco, porta, latência) fixo no código.

**Expected Result:** Latência de pagamento controlada exclusivamente pelo ambiente.

---

### US-4.4: Validar rodada de stress com k6
**As a** Operador do benchmark
**I want to** rodar 5.000 tentativas de compra simultâneas após reset com 100 ingressos
**So that** eu comprove que a implementação Go é correta sob carga

**Acceptance Criteria:**
- [ ] Após `POST /api/admin/reset` com `{"total_tickets":100}` e 5.000 requisições simultâneas de `POST /api/checkout`, `GET /api/events/1/stats` mostra `sold_tickets = 100` e `remaining_tickets = 0`.
- [ ] Nenhum estoque negativo.
- [ ] Zero respostas 5xx na rodada; todas são 201, 409 ou 422.
- [ ] Roda localmente no modo de desenvolvimento padrão do framework, sem Docker.

**Expected Result:** Critério de pronto do MVP atendido.

---

## 5. Qualidade

### US-5.1: Suíte de testes de feature
**As a** Desenvolvedor
**I want to** testes de feature HTTP cobrindo as regras de negócio
**So that** eu detecte regressões antes de cada rodada de benchmark

**Acceptance Criteria:**
- [ ] Testes em `tests/feature` rodam com `go test ./...` usando `PAYMENT_LATENCY_MS=0`.
- [ ] Cobrem: compra bem-sucedida (201 + estoque decrementado), esgotamento (409 `sold_out`, estoque não negativo), compra repetida (409 `already_purchased`), validação (422 para e-mail inválido e quantity 0/5) e reset (com e sem `total_tickets`).
- [ ] Todos passam.

**Expected Result:** Suíte verde que prova as regras do contrato.

---

## Appendix: User Story Status

| ID | Story | Priority | Status |
|----|-------|----------|--------|
| US-2.1 | Comprar ingressos com sucesso | High | Pending |
| US-2.2 | Ser recusado quando não há estoque suficiente | High | Pending |
| US-2.3 | Impedir mais de uma compra por e-mail | High | Pending |
| US-2.4 | Receber erros de validação | High | Pending |
| US-2.5 | Comprar sob alta concorrência sem overselling nem 5xx | High | Pending |
| US-1.1 | Consultar dados públicos do evento | High | Pending |
| US-4.1 | Consultar estatísticas do evento | High | Pending |
| US-4.2 | Resetar o evento para uma nova rodada | High | Pending |
| US-4.3 | Configurar a latência do pagamento simulado | High | Pending |
| US-4.4 | Validar rodada de stress com k6 | High | Pending |
| US-3.1 | Ver o evento com contador ao vivo | High | Pending |
| US-3.2 | Comprar pela tela e ver o resultado | High | Pending |
| US-5.1 | Suíte de testes de feature | High | Pending |
