package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func dropPaymentLatencyMsFromEventsTable(ctx context.Context) error {
	return schema.Alter(ctx, "events", func(table *schema.Blueprint) {
		table.DropColumn("payment_latency_ms")
	})
}
