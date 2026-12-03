package reset

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type ResetBenchmark struct {
	TotalTickets     validation.Sometimes[int] `json:"total_tickets"`
	PaymentLatencyMs validation.Sometimes[int] `json:"payment_latency_ms"`
}

func (f *ResetBenchmark) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.TotalTickets, rule.Required, rule.Min(1)),
		rule.Field(&f.PaymentLatencyMs, rule.Required, rule.Between(0, 10000)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ResetBenchmark]()
	if err != nil {
		return web.Fail(err)
	}

	total := models.DefaultTotalTickets
	if form.TotalTickets.Present {
		total = form.TotalTickets.Value
	}

	// Each round states its latency; a reset without it goes back to PAYMENT_LATENCY_MS.
	var latency *int
	if form.PaymentLatencyMs.Present {
		latency = &form.PaymentLatencyMs.Value
	}

	if err := restock(r, total, latency); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"total_tickets":      total,
		"sold_tickets":       0,
		"orders_count":       0,
		"remaining_tickets":  total,
		"payment_latency_ms": models.PaymentLatency(r, latency).Milliseconds(),
	})
}

func restock(ctx context.Context, total int, latency *int) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Table("orders").Delete(ctx); err != nil {
			return err
		}

		_, err := db.Table("events").Update(ctx, db.Values{
			"total_tickets":      total,
			"remaining_tickets":  total,
			"payment_latency_ms": nullable(latency),
		})
		return err
	})
}

// nullable turns a missing value into SQL NULL rather than a typed nil pointer.
func nullable(v *int) any {
	if v == nil {
		return nil
	}

	return *v
}
