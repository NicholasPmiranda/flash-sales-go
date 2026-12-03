package feature_test

import (
	"testing"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/tests"
)

// The pool, not MySQL, must absorb load spikes: requests past
// DB_MAX_CONNECTIONS wait for a free connection instead of failing with
// "Too many connections" (MySQL's default max_connections is 151).
func TestDatabasePoolFollowsMaxConnectionsEnv(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"DB_MAX_CONNECTIONS": "7"}))

	if got := config.From(client.Context()).Database.MaxConnections; got != 7 {
		t.Fatalf("Database.MaxConnections = %d, want 7 from DB_MAX_CONNECTIONS", got)
	}
}

func TestDatabasePoolStaysBelowMySQLLimit(t *testing.T) {
	client := tests.New(t)

	got := db.From(client.Context()).Pool().Stats().MaxOpenConnections
	if got <= 0 || got >= 151 {
		t.Fatalf("pool MaxOpenConnections = %d, want a bounded pool below MySQL's 151", got)
	}
}
