package feature_test

import (
	"context"
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

func insertEvent(t *testing.T, ctx context.Context, id int) {
	t.Helper()

	_, err := db.Exec(ctx, `INSERT INTO events (id, name, price_cents, total_tickets, remaining_tickets) VALUES (?, 'Conf', 15000, 100, 100)`, id)
	if err != nil {
		t.Fatalf("insert event %d: %v", id, err)
	}
}

func insertOrder(ctx context.Context, eventID int, email string) error {
	_, err := db.Exec(ctx, `INSERT INTO orders (event_id, email, quantity, total_cents) VALUES (?, ?, 1, 15000)`, eventID, email)

	return err
}

func TestOrdersTableRejectsDuplicateEmailPerEvent(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	insertEvent(t, ctx, 1)

	if err := insertOrder(ctx, 1, "ana@example.com"); err != nil {
		t.Fatalf("first order: %v", err)
	}

	err := insertOrder(ctx, 1, "ana@example.com")
	if db.FailureOf(err) != db.UniqueViolation {
		t.Fatalf("second order: err = %v, want a unique violation", err)
	}

	client.AssertDatabaseCount("orders", 1)
}

func TestOrdersTableAllowsSameEmailOnDifferentEvents(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	insertEvent(t, ctx, 1)
	insertEvent(t, ctx, 2)

	if err := insertOrder(ctx, 1, "ana@example.com"); err != nil {
		t.Fatalf("order on event 1: %v", err)
	}
	if err := insertOrder(ctx, 2, "ana@example.com"); err != nil {
		t.Fatalf("order on event 2: %v", err)
	}

	client.AssertDatabaseCount("orders", 2)
}
