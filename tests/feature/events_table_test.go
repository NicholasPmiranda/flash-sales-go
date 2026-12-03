package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

func TestEventsTableRejectsNegativeStock(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	_, err := db.Exec(ctx, `INSERT INTO events (id, name, price_cents, total_tickets, remaining_tickets) VALUES (1, 'Conf', 15000, 100, 2)`)
	if err != nil {
		t.Fatalf("insert event: %v", err)
	}

	_, err = db.Exec(ctx, `UPDATE events SET remaining_tickets = remaining_tickets - 3 WHERE id = 1`)
	if err == nil {
		t.Fatal("decrementing remaining_tickets below zero succeeded, want an error")
	}

	client.AssertDatabaseHas("events", db.Values{"id": 1, "remaining_tickets": 2})
}
