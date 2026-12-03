package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestOrderBelongsToEvent(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)
	order := client.Create(factories.Order.For("event", event))

	loaded, err := model.Query[models.Order]().With("event").Find(client.Context(), order.ID)
	if err != nil {
		t.Fatalf("find order: %v", err)
	}

	if loaded.Event == nil {
		t.Fatal("Event not loaded")
	}
	if loaded.Event.ID != event.ID || loaded.Event.Name != event.Name {
		t.Fatalf("Event = {%d %q}, want {%d %q}", loaded.Event.ID, loaded.Event.Name, event.ID, event.Name)
	}
}
