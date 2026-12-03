package feature_test

import (
	"fmt"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestStatsWithoutOrders(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)

	client.GetJSON(statsURL(event.ID)).AssertOK().AssertExactJSON(map[string]any{
		"total_tickets":     1000,
		"sold_tickets":      0,
		"orders_count":      0,
		"remaining_tickets": 1000,
	})
}

func TestStatsSumsQuantitiesAndCountsOrders(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event, func(e *models.Event) {
		e.RemainingTickets = 995
	})
	client.Create(factories.Order.For("event", event), withQuantity(2))
	client.Create(factories.Order.For("event", event), withQuantity(3))

	client.GetJSON(statsURL(event.ID)).AssertOK().AssertExactJSON(map[string]any{
		"total_tickets":     1000,
		"sold_tickets":      5,
		"orders_count":      2,
		"remaining_tickets": 995,
	})
}

func TestStatsIgnoresOrdersOfOtherEvents(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)
	other := client.Create(factories.Event)
	client.Create(factories.Order.For("event", event), withQuantity(1))
	client.CreateMany(3, factories.Order.For("event", other), withQuantity(4))

	client.GetJSON(statsURL(event.ID)).AssertOK().
		AssertJSONPath("sold_tickets", 1).
		AssertJSONPath("orders_count", 1)
}

func TestStatsMissingEventReturns404(t *testing.T) {
	client := tests.New(t)

	client.GetJSON(statsURL(999999)).AssertNotFound()
}

func statsURL(id int64) string {
	return fmt.Sprintf("/api/events/%d/stats", id)
}

func withQuantity(quantity int) func(*models.Order) {
	return func(o *models.Order) {
		o.Quantity = quantity
		o.TotalCents = quantity * 15000
	}
}
