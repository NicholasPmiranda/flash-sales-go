package models

import "time"

// DefaultTotalTickets is the stock the event starts with, shared by the seeder and the reset.
const DefaultTotalTickets = 1000

type Event struct {
	ID               int64  `json:"id"`
	Name             string `json:"name"`
	PriceCents       int    `json:"price_cents"`
	TotalTickets     int    `json:"total_tickets"`
	RemainingTickets int    `json:"remaining_tickets"`
	// PaymentLatencyMs is set by the benchmark reset to override PAYMENT_LATENCY_MS.
	PaymentLatencyMs *int      `json:"payment_latency_ms"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`

	Orders []Order `json:"orders,omitzero" model:"has_many"`
}
