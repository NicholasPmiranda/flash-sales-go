package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestEventFactoryDefaultsAndOverrides(t *testing.T) {
	client := tests.New(t)

	event := client.Create(factories.Event)
	if event.Name == "" || event.PriceCents != 15000 || event.TotalTickets != 1000 || event.RemainingTickets != 1000 {
		t.Fatalf("event = %+v, want a name, 15000 cents and 1000/1000 tickets", event)
	}

	soldOut := client.Create(factories.Event, func(e *models.Event) {
		e.RemainingTickets = 0
	})
	client.AssertModelExists(&soldOut)
	if soldOut.RemainingTickets != 0 {
		t.Fatalf("RemainingTickets = %d, want 0", soldOut.RemainingTickets)
	}
}

func TestOrderFactoryCreatesValidOrdersWithTheirOwnEvent(t *testing.T) {
	client := tests.New(t)

	orders := client.CreateMany(10, factories.Order)

	emails := map[string]bool{}
	for _, order := range orders {
		if order.Quantity < 1 || order.Quantity > 4 {
			t.Errorf("Quantity = %d, want 1..4", order.Quantity)
		}
		if order.TotalCents != order.Quantity*15000 {
			t.Errorf("TotalCents = %d, want %d", order.TotalCents, order.Quantity*15000)
		}
		if order.Event == nil || order.EventID != order.Event.ID {
			t.Errorf("order %d has no event of its own", order.ID)
		}
		if emails[order.Email] {
			t.Errorf("duplicate email %q", order.Email)
		}
		emails[order.Email] = true
	}
	client.AssertDatabaseCount("events", 10)
}
