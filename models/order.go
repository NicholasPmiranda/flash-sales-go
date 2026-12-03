package models

import "time"

type Order struct {
	ID         int64     `json:"id"`
	EventID    int64     `json:"event_id"`
	Email      string    `json:"email"`
	Quantity   int       `json:"quantity"`
	TotalCents int       `json:"total_cents"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Event *Event `json:"event,omitzero" model:"belongs_to"`
}
