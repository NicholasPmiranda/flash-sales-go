package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/admin/reset"
	"app/handlers/events"
	"app/handlers/events/stats"
	"app/handlers/orders"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/events/{event}", events.Show)
	route.Get("/events/{event}/stats", stats.Show)
	route.Post("/checkout", orders.Store)
	route.Post("/admin/reset", reset.Store)
}
