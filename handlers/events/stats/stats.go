package stats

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

	stats, err := models.StatsOf(r, event)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(stats)
}
