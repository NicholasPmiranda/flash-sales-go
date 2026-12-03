package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEventsTable(ctx context.Context) error {
	return schema.Create(ctx, "events", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Integer("price_cents").Unsigned()
		table.Integer("total_tickets").Unsigned()
		table.Integer("remaining_tickets").Unsigned()
		table.Timestamps()
	})
}
