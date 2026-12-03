package events

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	event, err := model.FromRoute[models.Event](r, "event")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"id":                event.ID,
		"name":              event.Name,
		"price_cents":       event.PriceCents,
		"remaining_tickets": event.RemainingTickets,
	})
}
