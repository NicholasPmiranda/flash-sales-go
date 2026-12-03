package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"app/services"
	"app/tests"
)

func TestPaymentLatencyDefaultsTo50ms(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"PAYMENT_LATENCY_MS": ""}))

	if got := services.From(client.Context()).Payment.Latency; got != 50*time.Millisecond {
		t.Fatalf("Payment.Latency = %v, want 50ms", got)
	}
}

func TestPaymentLatencyReadsEnv(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"PAYMENT_LATENCY_MS": "0"}))

	if got := services.From(client.Context()).Payment.Latency; got != 0 {
		t.Fatalf("Payment.Latency = %v, want 0", got)
	}
}
