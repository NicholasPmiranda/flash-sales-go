package orders

import (
	"errors"

	"go.laravel.com/db"

	"app/models"
)

// Conflict is the 409 body of the checkout contract shared by every stack.
type Conflict struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

var (
	soldOut          = Conflict{"sold_out", "Ingressos esgotados."}
	alreadyPurchased = Conflict{"already_purchased", "Este e-mail já comprou ingressos para este evento."}
	retryable        = Conflict{"conflict", "Não foi possível concluir a compra. Tente novamente."}
)

// ConflictFor reports whether err is a lost race for stock or for the
// (event_id, email) unique index, which buyers see as a 409 rather than a 500.
func ConflictFor(err error) (Conflict, bool) {
	switch {
	case err == nil:
		return Conflict{}, false
	case errors.Is(err, models.ErrSoldOut):
		return soldOut, true
	case errors.Is(err, models.ErrAlreadyPurchased):
		return alreadyPurchased, true
	case errors.Is(err, models.ErrConflict):
		return retryable, true
	}

	switch db.FailureOf(err) {
	case db.UniqueViolation:
		return alreadyPurchased, true
	case db.Deadlock, db.LockTimeout:
		return retryable, true
	}

	return Conflict{}, false
}
