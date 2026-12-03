package orders

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type StoreOrder struct {
	EventID  int64  `json:"event_id"`
	Email    string `json:"email"`
	Quantity int    `json:"quantity"`
}

func (f *StoreOrder) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.EventID, rule.Required, model.Exists[models.Event]()),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Quantity, rule.Required, rule.Between(1, 4)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreOrder]()
	if err != nil {
		return web.Fail(err)
	}

	order, err := models.PlaceOrder(r, form.EventID, form.Email, form.Quantity)
	if conflict, ok := ConflictFor(err); ok {
		return web.JSON(conflict).WithStatus(http.StatusConflict)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"id":          order.ID,
		"event_id":    order.EventID,
		"email":       order.Email,
		"quantity":    order.Quantity,
		"total_cents": order.TotalCents,
	}).WithStatus(http.StatusCreated)
}
