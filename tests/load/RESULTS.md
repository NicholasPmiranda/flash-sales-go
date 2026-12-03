# MVP acceptance run — `tests/load/checkout.js`

Local run, no Docker for the app (`go run .`), MySQL 8.4 on `127.0.0.1:3306`, k6 v2.4.0.

```bash
go run . migrate
go run . db:seed
PAYMENT_LATENCY_MS=50 go run .        # then, in another shell:
k6 run tests/load/checkout.js
# stop the server, restart with PAYMENT_LATENCY_MS=0, run k6 again
```

## Results (2026-12-02)

| `PAYMENT_LATENCY_MS` | k6 exit | Iterations | 201 | 409 | 5xx | Thresholds | Stats after run | `SUM(quantity)` / orders | Negative stock |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 50 | 0 | 5000/5000, 0 interrupted | 39 | 4961 | 0 | all green | sold 100, remaining 0, total 100 | 100 / 39 | 0 rows |
| 0  | 0 | 5000/5000, 0 interrupted | 40 | 4960 | 0 | all green | sold 100, remaining 0, total 100 | 100 / 40 | 0 rows |

Thresholds checked: `server_errors count==0`, `unexpected_statuses count==0`,
`http_req_failed{name:checkout} rate==0`, `checks{name:checkout} rate==1`; `teardown()` stats assertions passed.

`SUM(quantity)` and negative-stock checks were run against the database after each round:

```sql
SELECT SUM(quantity), COUNT(*) FROM orders;
SELECT COUNT(*) FROM events WHERE remaining_tickets < 0;
```
