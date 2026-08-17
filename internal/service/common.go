package service

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"hexbit-back/internal/domain"
)

func randomID(prefix string) string {
	random := make([]byte, 8)
	if _, err := rand.Read(random); err != nil {
		panic(err)
	}
	return fmt.Sprintf("%s_%x_%s", prefix, time.Now().UTC().UnixMilli(), hex.EncodeToString(random))
}

func IsKnownError(err error) bool {
	return errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.ErrConflict) ||
		errors.Is(err, domain.ErrUnauthorized) || errors.Is(err, domain.ErrForbidden) ||
		errors.Is(err, domain.ErrInvalidInput) || errors.Is(err, domain.ErrInsufficientFunds) ||
		errors.Is(err, domain.ErrOutOfStock)
}
