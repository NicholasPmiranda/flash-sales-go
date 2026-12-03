package feature_test

import (
	"strings"
	"testing"

	"app/database/factories"
	"app/tests"
)

const checkoutURL = "/api/checkout"

func checkout(eventID int64, email string, quantity any) map[string]any {
	return map[string]any{"event_id": eventID, "email": email, "quantity": quantity}
}

func TestCheckoutRejectsInvalidEmail(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)

	client.PostJSON(checkoutURL, checkout(event.ID, "not-an-email", 1)).
		AssertUnprocessable().
		AssertInvalid("email").
		AssertValid("event_id", "quantity")
}

func TestCheckoutRejectsMissingEmail(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)

	client.PostJSON(checkoutURL, map[string]any{"event_id": event.ID, "quantity": 1}).
		AssertUnprocessable().
		AssertInvalid("email")
}

func TestCheckoutRejectsTooLongEmail(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)
	email := strings.Repeat("a", 250) + "@x.com"

	client.PostJSON(checkoutURL, checkout(event.ID, email, 1)).
		AssertUnprocessable().
		AssertInvalid("email")
}

func TestCheckoutRejectsQuantityZero(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)

	client.PostJSON(checkoutURL, checkout(event.ID, "ana@example.com", 0)).
		AssertUnprocessable().
		AssertInvalid("quantity")
}

func TestCheckoutRejectsQuantityFive(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)

	client.PostJSON(checkoutURL, checkout(event.ID, "ana@example.com", 5)).
		AssertUnprocessable().
		AssertInvalid("quantity")
}

func TestCheckoutRejectsMalformedQuantities(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)

	for _, quantity := range []any{-1, 2.5, "abc", nil} {
		client.PostJSON(checkoutURL, checkout(event.ID, "ana@example.com", quantity)).
			AssertUnprocessable().
			AssertInvalid("quantity")
	}
}

func TestCheckoutAcceptsQuantityBounds(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)

	client.PostJSON(checkoutURL, checkout(event.ID, "one@example.com", 1)).AssertCreated()
	client.PostJSON(checkoutURL, checkout(event.ID, "four@example.com", 4)).AssertCreated()
}

func TestCheckoutRejectsUnknownEvent(t *testing.T) {
	client := tests.New(t)

	client.PostJSON(checkoutURL, checkout(999999, "ana@example.com", 1)).
		AssertUnprocessable().
		AssertInvalid("event_id")
}

func TestCheckoutRejectsMissingEvent(t *testing.T) {
	client := tests.New(t)

	client.PostJSON(checkoutURL, map[string]any{"email": "ana@example.com", "quantity": 1}).
		AssertUnprocessable().
		AssertInvalid("event_id")
}

func TestCheckoutListsAllInvalidFields(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)

	client.PostJSON(checkoutURL, checkout(event.ID, "nope", 9)).
		AssertUnprocessable().
		AssertInvalid("email", "quantity").
		AssertJSONPathWhere("message", func(message string) bool {
			return strings.HasSuffix(message, "(and 1 more error)")
		})
}

func TestCheckoutRejectsMalformedBody(t *testing.T) {
	client := tests.New(t)

	client.PostBody(checkoutURL, "application/json", []byte(`{"event_id":`)).AssertClientError()
	client.PostBody(checkoutURL, "application/json", nil).AssertClientError()
	client.PostJSON(checkoutURL, nil).AssertClientError()
}

func TestCheckoutValidationDoesNotTouchStock(t *testing.T) {
	client := tests.New(t)
	event := client.Create(factories.Event)

	client.PostJSON(checkoutURL, checkout(event.ID, "bad", 0)).AssertUnprocessable()

	client.AssertDatabaseHas("events", map[string]any{"id": event.ID, "remaining_tickets": 1000}).
		AssertDatabaseCount("orders", 0)
}
