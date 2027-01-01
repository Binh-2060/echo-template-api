// Package token creates and checks the JWT access tokens.
package token

import (
	"crypto/rsa"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/Binh-2060/echo-template-api/internal/platform/config"
)

var (
	ErrExpired = errors.New("token expired")
	ErrInvalid = errors.New("invalid token")
)

// User is the signed-in user carried by a token. Clients can read the token,
// so never add secrets here.
type User struct {
	ID       string
	Username string
	Role     string
}

// claims is the JSON inside the token. The user ID is the standard "sub" claim.
type claims struct {
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

// Manager signs tokens with the RSA private key and checks them with its public
// key (RS256). Other services need only the public key to check a token.
type Manager struct {
	privateKey *rsa.PrivateKey
	expiresIn  time.Duration
	parser     *jwt.Parser
}

func NewManager(cfg config.JWT) *Manager {
	return &Manager{
		privateKey: cfg.PrivateKey,
		expiresIn:  cfg.ExpiresIn,
		parser: jwt.NewParser(
			// Accept only our own algorithm, never the one the token asks for.
			jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}),
			jwt.WithExpirationRequired(),
		),
	}
}

// Create returns a signed token for the user and the time it expires. Call it
// after the user's password has been checked.
func (m *Manager) Create(user User) (string, time.Time, error) {
	if user.ID == "" {
		return "", time.Time{}, errors.New("create token: user ID is empty")
	}

	now := time.Now()
	expiresAt := jwt.NewNumericDate(now.Add(m.expiresIn))
	signed, err := jwt.NewWithClaims(jwt.SigningMethodRS256, claims{
		Username: user.Username,
		Role:     user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.ID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: expiresAt,
		},
	}).SignedString(m.privateKey)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("create token: %w", err)
	}
	return signed, expiresAt.Time, nil
}

// Verify checks the signature and expiry and returns the user in the token.
// The error is always ErrExpired or ErrInvalid.
func (m *Manager) Verify(signed string) (User, error) {
	var c claims
	_, err := m.parser.ParseWithClaims(signed, &c, func(*jwt.Token) (any, error) {
		return &m.privateKey.PublicKey, nil
	})
	switch {
	case errors.Is(err, jwt.ErrTokenExpired):
		return User{}, ErrExpired
	case err != nil || c.Subject == "":
		return User{}, ErrInvalid
	}
	return User{ID: c.Subject, Username: c.Username, Role: c.Role}, nil
}
