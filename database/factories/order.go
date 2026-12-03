package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// Order makes an order for an event of its own; pass For("event", event) to attach it to an existing one.
var Order = factory.New(func(fake *factory.Faker) models.Order {
	quantity := fake.Number(1, 4)

	return models.Order{
		Email:      fake.Unique().Email(),
		Quantity:   quantity,
		TotalCents: quantity * 15000,
	}
}).For("event", Event)
