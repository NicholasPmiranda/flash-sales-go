package checkout

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	event, err := model.Query[models.Event]().OrderBy("id").First(r)
	if err != nil {
		return web.Fail(err)
	}

	stats, err := models.StatsOf(r, event)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Checkout", inertia.Props{
		"event": map[string]any{
			"id":          event.ID,
			"name":        event.Name,
			"price_cents": event.PriceCents,
		},
		"stats": stats,
	})
}
