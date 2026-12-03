package feature_test

import (
	"testing"
	"time"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const resetURL = "/api/admin/reset"

func TestResetWithTotalTickets(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event, func(e *models.Event) {
		e.RemainingTickets = 95
	})
	client.Create(factories.Order.For("event", event), withQuantity(2))
	client.Create(factories.Order.For("event", event), withQuantity(3))

	client.PostJSON(resetURL, map[string]any{"total_tickets": 100}).AssertOK().AssertExactJSON(map[string]any{
		"total_tickets":      100,
		"sold_tickets":       0,
		"orders_count":       0,
		"remaining_tickets":  100,
		"payment_latency_ms": 0,
	})

	client.AssertDatabaseCount("orders", 0).
		AssertDatabaseHas("events", map[string]any{"id": event.ID, "total_tickets": 100, "remaining_tickets": 100})
}

func TestResetAppliesCustomTotalTickets(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)

	client.PostJSON(resetURL, map[string]any{"total_tickets": 7}).AssertOK().
		AssertJSONPath("total_tickets", 7).
		AssertJSONPath("remaining_tickets", 7)

	client.GetJSON(statsURL(event.ID)).AssertOK().AssertExactJSON(map[string]any{
		"total_tickets":     7,
		"sold_tickets":      0,
		"orders_count":      0,
		"remaining_tickets": 7,
	})
}

func TestResetWithoutBodyUsesSeedDefault(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event, func(e *models.Event) {
		e.TotalTickets = 5
		e.RemainingTickets = 5
	})

	client.PostBody(resetURL, "application/json", nil).AssertOK().
		AssertJSONPath("total_tickets", models.DefaultTotalTickets)

	client.AssertDatabaseHas("events", map[string]any{
		"id":                event.ID,
		"total_tickets":     models.DefaultTotalTickets,
		"remaining_tickets": models.DefaultTotalTickets,
	})
}

func TestResetWithEmptyObjectUsesSeedDefault(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event, func(e *models.Event) {
		e.TotalTickets = 5
		e.RemainingTickets = 5
	})

	client.PostJSON(resetURL, map[string]any{}).AssertOK().
		AssertJSONPath("total_tickets", models.DefaultTotalTickets).
		AssertJSONPath("remaining_tickets", models.DefaultTotalTickets)

	client.AssertDatabaseHas("events", map[string]any{"id": event.ID, "total_tickets": models.DefaultTotalTickets})
}

func TestResetRejectsInvalidTotalTickets(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event, func(e *models.Event) {
		e.RemainingTickets = 98
	})
	client.Create(factories.Order.For("event", event), withQuantity(2))

	for _, total := range []any{0, -1, 2.5, "abc"} {
		client.PostJSON(resetURL, map[string]any{"total_tickets": total}).
			AssertUnprocessable().
			AssertInvalid("total_tickets")
	}

	client.AssertDatabaseCount("orders", 1).
		AssertDatabaseHas("events", map[string]any{"id": event.ID, "total_tickets": 1000, "remaining_tickets": 98})
}

func TestResetAllowsRepurchaseWithSameEmail(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)

	client.PostJSON(checkoutURL, checkout(event.ID, "ana@example.com", 2)).AssertCreated()
	client.PostJSON(checkoutURL, checkout(event.ID, "ana@example.com", 2)).AssertConflict()

	client.PostJSON(resetURL, nil).AssertOK()

	client.PostJSON(checkoutURL, checkout(event.ID, "ana@example.com", 2)).AssertCreated()
	client.AssertDatabaseHas("events", map[string]any{"id": event.ID, "remaining_tickets": 998})
}

func TestResetSetsPaymentLatencyUntilTheNextReset(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)

	client.PostJSON(resetURL, map[string]any{"payment_latency_ms": 120}).AssertOK().
		AssertJSONPath("payment_latency_ms", 120)
	client.AssertDatabaseHas("events", map[string]any{"id": event.ID, "payment_latency_ms": 120})

	client.PostJSON(resetURL, map[string]any{}).AssertOK().
		AssertJSONPath("payment_latency_ms", 0)
	client.AssertDatabaseHas("events", map[string]any{"id": event.ID, "payment_latency_ms": nil})
}

func TestResetRejectsInvalidPaymentLatency(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)

	for _, latency := range []any{-1, 10001, 1.5, "abc"} {
		client.PostJSON(resetURL, map[string]any{"payment_latency_ms": latency}).
			AssertUnprocessable().
			AssertInvalid("payment_latency_ms")
	}

	client.AssertDatabaseHas("events", map[string]any{"id": event.ID, "payment_latency_ms": nil})
}

func TestCheckoutWaitsThePaymentLatencySetByReset(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)
	client.PostJSON(resetURL, map[string]any{"payment_latency_ms": 150}).AssertOK()

	started := time.Now()
	client.PostJSON(checkoutURL, checkout(event.ID, "ana@example.com", 2)).AssertCreated()

	if elapsed := time.Since(started); elapsed < 150*time.Millisecond {
		t.Fatalf("checkout took %v, want at least 150ms", elapsed)
	}
}
