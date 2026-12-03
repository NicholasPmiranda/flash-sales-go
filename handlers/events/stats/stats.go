package stats

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	event, err := model.FromRoute[models.Event](r, "event")
	if err != nil {
		return web.Fail(err)
	}

	orders := db.Table("orders").WhereEq("event_id", event.ID)

	sold, err := orders.Sum[int64](r, "quantity")
	if err != nil {
		return web.Fail(err)
	}

	count, err := orders.Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"total_tickets":     event.TotalTickets,
		"sold_tickets":      sold,
		"orders_count":      count,
		"remaining_tickets": event.RemainingTickets,
	})
}
