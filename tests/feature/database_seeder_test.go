package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

func TestDatabaseSeederCreatesTheEvent(t *testing.T) {
	client := tests.New(t)

	client.Seed()

	client.AssertDatabaseHas("events", db.Values{
		"id":                1,
		"name":              "Beer and Code Conf 2026",
		"price_cents":       15000,
		"total_tickets":     1000,
		"remaining_tickets": 1000,
	})
	client.AssertDatabaseEmpty("users")
}

func TestDatabaseSeederIsIdempotent(t *testing.T) {
	client := tests.New(t)

	client.Seed()
	client.Seed()

	client.AssertDatabaseCount("events", 1)
}
