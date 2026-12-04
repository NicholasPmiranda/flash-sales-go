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
	TotalTickets validation.Sometimes[int] `json:"total_tickets"`
}

func (f *ResetBenchmark) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.TotalTickets, rule.Required, rule.Min(1)),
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

	if err := restock(r, total); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"total_tickets":     total,
		"sold_tickets":      0,
		"orders_count":      0,
		"remaining_tickets": total,
	})
}

func restock(ctx context.Context, total int) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Table("orders").Delete(ctx); err != nil {
			return err
		}

		_, err := db.Table("events").Update(ctx, db.Values{
			"total_tickets":     total,
			"remaining_tickets": total,
		})
		return err
	})
}
