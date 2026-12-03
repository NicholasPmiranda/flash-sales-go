package models

import "time"

// DefaultTotalTickets is the stock the event starts with, shared by the seeder and the reset.
const DefaultTotalTickets = 100

type Event struct {
	ID               int64     `json:"id"`
	Name             string    `json:"name"`
	PriceCents       int64     `json:"price_cents"`
	TotalTickets     int64     `json:"total_tickets"`
	RemainingTickets int64     `json:"remaining_tickets"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}
