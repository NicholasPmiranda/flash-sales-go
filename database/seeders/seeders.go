package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database},
}

func database(ctx context.Context) error {
	_, _, err := model.UpdateOrCreate[models.Event](ctx,
		db.Values{"id": 1},
		db.Values{
			"name":              "Beer and Code Conf 2026",
			"price_cents":       15000,
			"total_tickets":     models.DefaultTotalTickets,
			"remaining_tickets": models.DefaultTotalTickets,
		},
	)

	return err
}
