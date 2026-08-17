package service

import (
	"context"
	"errors"
	"net/mail"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"hexbit-back/internal/domain"
)

type AuthResult struct {
	AccessToken string      `json:"access_token"`
	TokenType   string      `json:"token_type"`
	ExpiresIn   int64       `json:"expires_in"`
	User        domain.User `json:"user"`
}

type RegisterInput struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
}

func (s *Service) Register(ctx context.Context, input RegisterInput) (AuthResult, error) {
	email := strings.ToLower(strings.TrimSpace(input.Email))
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email || len(input.Password) < 8 || len(input.Password) > 72 {
		return AuthResult{}, domain.ErrInvalidInput
	}
	displayName := strings.TrimSpace(input.DisplayName)
	if displayName == "" || len([]rune(displayName)) > 100 {
		return AuthResult{}, domain.ErrInvalidInput
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return AuthResult{}, err
	}
	user, err := s.store.CreateUser(ctx, domain.User{
		PublicID: randomID("usr"), Email: email, PasswordHash: string(hash), DisplayName: displayName,
		Role: "owner", Status: "active",
	})
	if err != nil {
		return AuthResult{}, err
	}
	return s.authResult(user)
}

type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (s *Service) Login(ctx context.Context, input LoginInput) (AuthResult, error) {
	user, err := s.store.UserByEmail(ctx, strings.ToLower(strings.TrimSpace(input.Email)))
	if errors.Is(err, domain.ErrNotFound) {
		return AuthResult{}, domain.ErrUnauthorized
	}
	if err != nil {
		return AuthResult{}, err
	}
	if user.Status != "active" || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)) != nil {
		return AuthResult{}, domain.ErrUnauthorized
	}
	return s.authResult(user)
}

type Claims struct {
	UserID uint64 `json:"uid"`
	jwt.RegisteredClaims
}

func (s *Service) authResult(user domain.User) (AuthResult, error) {
	now := s.now().UTC()
	claims := Claims{UserID: user.ID, RegisteredClaims: jwt.RegisteredClaims{
		Issuer: s.jwtIssuer, Subject: user.PublicID, IssuedAt: jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(s.tokenTTL)), ID: randomID("jti"),
	}}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.jwtSecret)
	if err != nil {
		return AuthResult{}, err
	}
	return AuthResult{AccessToken: token, TokenType: "Bearer", ExpiresIn: int64(s.tokenTTL.Seconds()), User: user}, nil
}

func (s *Service) ParseAccessToken(raw string) (uint64, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(raw, claims, func(token *jwt.Token) (any, error) {
		if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, domain.ErrUnauthorized
		}
		return s.jwtSecret, nil
	}, jwt.WithIssuer(s.jwtIssuer), jwt.WithExpirationRequired())
	if err != nil || !token.Valid || claims.UserID == 0 {
		return 0, domain.ErrUnauthorized
	}
	return claims.UserID, nil
}

func (s *Service) Profile(ctx context.Context, userID uint64) (domain.User, error) {
	return s.store.UserByID(ctx, userID)
}
