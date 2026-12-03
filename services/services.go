package services

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Payment Payment
}

type Payment struct {
	// Latency is how long the simulated payment gateway takes to answer.
	Latency time.Duration
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Payment: Payment{
			Latency: time.Duration(env.Int("PAYMENT_LATENCY_MS", 50)) * time.Millisecond,
		},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
