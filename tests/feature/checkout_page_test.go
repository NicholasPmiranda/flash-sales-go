package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestCheckoutPageRenders(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event, func(e *models.Event) {
		e.Name = "Beer and Code Conf 2026"
		e.RemainingTickets = 98
	})
	client.Create(factories.Order.For("event", event), withQuantity(2))

	client.Get("/").AssertOK().AssertInertia("Checkout").
		AssertProp("event.id", event.ID).
		AssertProp("event.name", "Beer and Code Conf 2026").
		AssertProp("event.price_cents", 15000).
		AssertProp("stats.total_tickets", 1000).
		AssertProp("stats.sold_tickets", 2).
		AssertProp("stats.orders_count", 1).
		AssertProp("stats.remaining_tickets", 98)
}

func TestCheckoutPageWithoutEventReturns404(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertNotFound()
}
