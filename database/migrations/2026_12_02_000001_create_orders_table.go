package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOrdersTable(ctx context.Context) error {
	return schema.Create(ctx, "orders", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("event_id").Constrained()
		table.String("email")
		table.TinyInteger("quantity").Unsigned()
		table.Integer("total_cents").Unsigned()
		table.Timestamps()

		table.Unique("event_id", "email").Name("orders_event_id_email_unique")
	})
}
