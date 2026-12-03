package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addPaymentLatencyMsToEventsTable(ctx context.Context) error {
	return schema.Alter(ctx, "events", func(table *schema.Blueprint) {
		table.Integer("payment_latency_ms").Unsigned().Nullable()
	})
}
