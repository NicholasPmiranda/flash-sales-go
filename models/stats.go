package models

import (
	"context"

	"go.laravel.com/db"
)

type EventStats struct {
	TotalTickets     int   `json:"total_tickets"`
	SoldTickets      int64 `json:"sold_tickets"`
	OrdersCount      int   `json:"orders_count"`
	RemainingTickets int   `json:"remaining_tickets"`
}

func StatsOf(ctx context.Context, event Event) (EventStats, error) {
	orders := db.Table("orders").WhereEq("event_id", event.ID)

	sold, err := orders.Sum[int64](ctx, "quantity")
	if err != nil {
		return EventStats{}, err
	}

	count, err := orders.Count(ctx)
	if err != nil {
		return EventStats{}, err
	}

	return EventStats{
		TotalTickets:     event.TotalTickets,
		SoldTickets:      sold,
		OrdersCount:      count,
		RemainingTickets: event.RemainingTickets,
	}, nil
}
