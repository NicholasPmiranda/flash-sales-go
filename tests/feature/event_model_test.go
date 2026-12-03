package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestEventHasManyOrders(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)
	other := client.Create(factories.Event)
	orders := client.CreateMany(2, factories.Order.For("event", event))
	client.Create(factories.Order.For("event", other))

	loaded, err := model.Query[models.Event]().With("orders").Find(client.Context(), event.ID)
	if err != nil {
		t.Fatalf("find event: %v", err)
	}

	if len(loaded.Orders) != 2 {
		t.Fatalf("len(Orders) = %d, want 2", len(loaded.Orders))
	}
	for i, order := range loaded.Orders {
		if order.EventID != event.ID {
			t.Errorf("Orders[%d].EventID = %d, want %d", i, order.EventID, event.ID)
		}
	}
	want := map[int64]bool{orders[0].ID: true, orders[1].ID: true}
	for _, order := range loaded.Orders {
		if !want[order.ID] {
			t.Errorf("unexpected order %d loaded", order.ID)
		}
	}
}
