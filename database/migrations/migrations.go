package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_02_000000_create_events_table", Run: createEventsTable},
	{Name: "2026_12_02_000001_create_orders_table", Run: createOrdersTable},
	{Name: "2026_12_03_000000_add_payment_latency_ms_to_events_table", Run: addPaymentLatencyMsToEventsTable},
	{Name: "2026_12_04_000000_drop_payment_latency_ms_from_events_table", Run: dropPaymentLatencyMsFromEventsTable},
}
