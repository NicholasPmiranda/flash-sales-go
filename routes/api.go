package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/events"
	"app/handlers/events/stats"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/events/{event}", events.Show)
	route.Get("/events/{event}/stats", stats.Show)
}
