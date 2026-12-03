package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestEventsTableRejectsNegativeStock(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event, withRemaining(2))

	_, err := db.Exec(client.Context(), `UPDATE events SET remaining_tickets = remaining_tickets - 3 WHERE id = ?`, event.ID)
	if err == nil {
		t.Fatal("decrementing remaining_tickets below zero succeeded, want an error")
	}

	client.AssertDatabaseHas("events", db.Values{"id": event.ID, "remaining_tickets": 2})
}
