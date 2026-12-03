package models

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/services"
)

var (
	ErrSoldOut          = errors.New("checkout: not enough tickets left")
	ErrAlreadyPurchased = errors.New("checkout: email already bought tickets for this event")
	ErrConflict         = errors.New("checkout: concurrent purchase could not complete")
)

// PlaceOrder buys quantity tickets for email. The event row stays locked from
// the stock check until commit, so concurrent buyers queue on it and stock
// can never be oversold.
func PlaceOrder(ctx context.Context, eventID int64, email string, quantity int) (Order, error) {
	order, err := db.TransactionValue(ctx, func(ctx context.Context) (Order, error) {
		event, err := db.Table("events").
			Select("remaining_tickets", "price_cents", "payment_latency_ms").
			WhereEq("id", eventID).
			LockForUpdate().
			First[lockedEvent](ctx)
		if err != nil {
			return Order{}, err
		}

		purchased, err := db.Table("orders").WhereEq("event_id", eventID).WhereEq("email", email).Exists(ctx)
		if err != nil {
			return Order{}, err
		}
		if purchased {
			return Order{}, ErrAlreadyPurchased
		}

		if quantity > event.RemainingTickets {
			return Order{}, ErrSoldOut
		}

		if err := awaitPayment(ctx, event.PaymentLatencyMs); err != nil {
			return Order{}, err
		}

		if _, err := db.Table("events").WhereEq("id", eventID).Decrement(ctx, "remaining_tickets", quantity); err != nil {
			return Order{}, err
		}

		order := Order{
			EventID:    eventID,
			Email:      email,
			Quantity:   quantity,
			TotalCents: quantity * event.PriceCents,
		}
		if err := model.Create(ctx, &order); err != nil {
			return Order{}, err
		}

		return order, nil
	})

	return order, raceFailure(err)
}

// raceFailure names the ways a concurrent buyer can beat this one: a twin
// request inserting the same email first, or MySQL cancelling the transaction.
func raceFailure(err error) error {
	switch db.FailureOf(err) {
	case db.UniqueViolation:
		return errors.Join(ErrAlreadyPurchased, err)
	case db.Deadlock, db.LockTimeout:
		return errors.Join(ErrConflict, err)
	}

	return err
}

type lockedEvent struct {
	RemainingTickets int  `json:"remaining_tickets"`
	PriceCents       int  `json:"price_cents"`
	PaymentLatencyMs *int `json:"payment_latency_ms"`
}

// PaymentLatency is how long the simulated payment takes: the event's own
// latency when the benchmark reset set one, PAYMENT_LATENCY_MS otherwise.
func PaymentLatency(ctx context.Context, override *int) time.Duration {
	if override != nil {
		return time.Duration(*override) * time.Millisecond
	}

	return services.From(ctx).Payment.Latency
}

func awaitPayment(ctx context.Context, override *int) error {
	latency := PaymentLatency(ctx, override)
	if latency <= 0 {
		return nil
	}

	timer := time.NewTimer(latency)
	defer timer.Stop()

	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
