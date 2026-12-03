package feature_test

import (
	"errors"
	"fmt"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/handlers/orders"
	"app/models"
	"app/tests"
)

var (
	soldOutBody = map[string]any{
		"error":   "sold_out",
		"message": "Ingressos esgotados.",
	}
	alreadyPurchasedBody = map[string]any{
		"error":   "already_purchased",
		"message": "Este e-mail já comprou ingressos para este evento.",
	}
)

func TestCheckoutSoldOutReturns409(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event, withRemaining(0))

	client.PostJSON(checkoutURL, checkout(event.ID, "ana@example.com", 1)).
		AssertConflict().
		AssertExactJSON(soldOutBody)

	client.AssertDatabaseCount("orders", 0).
		AssertDatabaseHas("events", map[string]any{"id": event.ID, "remaining_tickets": 0})
}

func TestCheckoutPartialStockReturns409(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event, withRemaining(1))

	client.PostJSON(checkoutURL, checkout(event.ID, "ana@example.com", 2)).
		AssertConflict().
		AssertExactJSON(soldOutBody)

	client.AssertDatabaseCount("orders", 0).
		AssertDatabaseHas("events", map[string]any{"id": event.ID, "remaining_tickets": 1})
}

func TestCheckoutDuplicateEmailReturns409(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)

	client.PostJSON(checkoutURL, checkout(event.ID, "ana@example.com", 2)).AssertCreated()
	client.PostJSON(checkoutURL, checkout(event.ID, "ana@example.com", 1)).
		AssertConflict().
		AssertExactJSON(alreadyPurchasedBody)

	client.AssertDatabaseCount("orders", 1).
		AssertDatabaseHas("events", map[string]any{"id": event.ID, "remaining_tickets": 998})
}

func TestCheckoutDuplicateEmailWinsOverSoldOut(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event, withRemaining(2))

	client.PostJSON(checkoutURL, checkout(event.ID, "ana@example.com", 2)).AssertCreated()
	client.PostJSON(checkoutURL, checkout(event.ID, "ana@example.com", 1)).
		AssertConflict().
		AssertExactJSON(alreadyPurchasedBody)
}

func TestCheckoutSameEmailOnAnotherEventIsAccepted(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)
	other := client.Create(factories.Event)

	client.PostJSON(checkoutURL, checkout(event.ID, "ana@example.com", 1)).AssertCreated()
	client.PostJSON(checkoutURL, checkout(other.ID, "ana@example.com", 1)).AssertCreated()
}

func TestPlaceOrderRollsBackOnFailure(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event, withRemaining(1))

	_, err := models.PlaceOrder(client.Context(), event.ID, "ana@example.com", 4)
	if !errors.Is(err, models.ErrSoldOut) {
		t.Fatalf("PlaceOrder error = %v, want ErrSoldOut", err)
	}

	client.AssertDatabaseCount("orders", 0).
		AssertDatabaseHas("events", map[string]any{"id": event.ID, "remaining_tickets": 1})
}

func TestConflictErrorsMapTo409(t *testing.T) {
	retry := orders.Conflict{Error: "conflict", Message: "Não foi possível concluir a compra. Tente novamente."}
	sold := orders.Conflict{Error: "sold_out", Message: "Ingressos esgotados."}
	purchased := orders.Conflict{Error: "already_purchased", Message: "Este e-mail já comprou ingressos para este evento."}

	cases := map[string]struct {
		err  error
		want orders.Conflict
	}{
		"deadlock":           {queryError(db.Deadlock, "1213"), retry},
		"lock timeout":       {queryError(db.LockTimeout, "1205"), retry},
		"unique violation":   {queryError(db.UniqueViolation, "1062"), purchased},
		"wrapped deadlock":   {fmt.Errorf("commit: %w", queryError(db.Deadlock, "1213")), retry},
		"sold out":           {models.ErrSoldOut, sold},
		"already purchased":  {models.ErrAlreadyPurchased, purchased},
		"domain conflict":    {models.ErrConflict, retry},
		"joined domain race": {errors.Join(models.ErrConflict, queryError(db.LockTimeout, "1205")), retry},
	}

	for name, c := range cases {
		got, ok := orders.ConflictFor(c.err)
		if !ok || got != c.want {
			t.Errorf("%s: ConflictFor = %+v, %v; want %+v, true", name, got, ok, c.want)
		}
	}

	for _, err := range []error{nil, errors.New("boom"), queryError(db.ForeignKeyViolation, "1452")} {
		if got, ok := orders.ConflictFor(err); ok {
			t.Errorf("ConflictFor(%v) = %+v, want no conflict", err, got)
		}
	}
}

func queryError(failure db.Failure, code string) error {
	return &db.QueryError{SQL: "insert into orders ...", Err: errors.New("mysql " + code), Failure: failure, Code: code}
}
