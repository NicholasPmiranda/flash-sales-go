package feature_test

import (
	"fmt"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestShowEventReturnsPublicData(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)

	client.GetJSON(eventURL(event.ID)).AssertOK().AssertExactJSON(map[string]any{
		"id":                event.ID,
		"name":              event.Name,
		"price_cents":       15000,
		"remaining_tickets": 1000,
	})
}

func TestShowEventReflectsRemainingTickets(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event, func(e *models.Event) {
		e.RemainingTickets = 37
	})

	client.GetJSON(eventURL(event.ID)).AssertOK().AssertJSONPath("remaining_tickets", 37)
}

func TestShowMissingEventReturns404(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/events/999999").AssertNotFound()
	client.GetJSON("/api/events/abc").AssertNotFound()
}

func eventURL(id int64) string {
	return fmt.Sprintf("/api/events/%d", id)
}

func TestScaffoldVersionRouteIsGone(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/version").AssertNotFound()
	client.Get("/up").AssertOK()
}
