package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Event = factory.New(func(fake *factory.Faker) models.Event {
	return models.Event{
		Name:             fake.Sentence(),
		PriceCents:       15000,
		TotalTickets:     models.DefaultTotalTickets,
		RemainingTickets: models.DefaultTotalTickets,
	}
})
