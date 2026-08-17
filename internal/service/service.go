package service

import (
	"time"

	"hexbit-back/internal/store"
)

type Service struct {
	store     *store.Store
	jwtSecret []byte
	jwtIssuer string
	tokenTTL  time.Duration
	now       func() time.Time
}

func New(store *store.Store, jwtSecret, jwtIssuer string, tokenTTL time.Duration) *Service {
	return &Service{
		store:     store,
		jwtSecret: []byte(jwtSecret),
		jwtIssuer: jwtIssuer,
		tokenTTL:  tokenTTL,
		now:       time.Now,
	}
}
