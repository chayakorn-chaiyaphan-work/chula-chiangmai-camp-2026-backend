package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/models"
)

const tokenIssuer = "chula-chiangmai-camp-api"

type jwtClaims struct {
	ViewAs         *uuid.UUID `json:"viewAs,omitempty"`
	SessionVersion int32      `json:"sv"`
	jwt.RegisteredClaims
}

type TokenManager struct {
	secret   []byte
	duration time.Duration
}

func NewTokenManager(secret []byte, duration time.Duration) *TokenManager {
	return &TokenManager{secret: secret, duration: duration}
}

func (m *TokenManager) Issue(userID uuid.UUID, sessionVersion int32) (string, time.Time, error) {
	now := time.Now().UTC()
	expiresAt := now.Add(m.duration)
	claims := jwtClaims{
		SessionVersion: sessionVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    tokenIssuer,
			Subject:   userID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("sign JWT: %w", err)
	}
	return token, expiresAt, nil
}

func (m *TokenManager) Parse(raw string) (models.TokenClaims, error) {
	claims := jwtClaims{}
	token, err := jwt.ParseWithClaims(raw, &claims, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected JWT signing method")
		}
		return m.secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithIssuer(tokenIssuer), jwt.WithExpirationRequired())
	if err != nil || !token.Valid {
		return models.TokenClaims{}, errors.New("invalid JWT")
	}
	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return models.TokenClaims{}, errors.New("invalid JWT subject")
	}
	return models.TokenClaims{ViewAs: claims.ViewAs, UserID: userID, SessionVersion: claims.SessionVersion}, nil
}
