package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func withRemaining(remaining int) func(*models.Event) {
	return func(e *models.Event) {
		e.RemainingTickets = remaining
	}
}

func TestCheckoutCreatesOrderAndDecrementsStock(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)

	client.PostJSON(checkoutURL, checkout(event.ID, "ana@example.com", 2)).AssertCreated()

	client.AssertDatabaseHas("orders", map[string]any{
		"event_id":    event.ID,
		"email":       "ana@example.com",
		"quantity":    2,
		"total_cents": 30000,
	}).AssertDatabaseHas("events", map[string]any{"id": event.ID, "remaining_tickets": 998})
}

func TestCheckoutSellsExactlyTheRemainingStock(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event, withRemaining(2))

	client.PostJSON(checkoutURL, checkout(event.ID, "ana@example.com", 2)).AssertCreated()

	client.AssertDatabaseHas("events", map[string]any{"id": event.ID, "remaining_tickets": 0})
}

func TestCheckoutReturns201WithOrderPayload(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)

	response := client.PostJSON(checkoutURL, checkout(event.ID, "ana@example.com", 3)).AssertStatus(201)
	id := response.JSON[models.Order]().ID
	if id == 0 {
		t.Fatal("checkout response has no order id")
	}

	response.AssertExactJSON(map[string]any{
		"id":          id,
		"event_id":    event.ID,
		"email":       "ana@example.com",
		"quantity":    3,
		"total_cents": 45000,
	})
	client.AssertDatabaseHas("orders", map[string]any{"id": id, "email": "ana@example.com"})
}
