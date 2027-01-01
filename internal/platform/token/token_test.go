package token

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/Binh-2060/echo-template-api/internal/platform/config"
)

var (
	testKey  = newKey()
	testUser = User{ID: "7", Username: "ATP-01", Role: "AGENCY"}
)

func newKey() *rsa.PrivateKey {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}
	return key
}

func TestCreateAndVerify(t *testing.T) {
	m := NewManager(config.JWT{PrivateKey: testKey, ExpiresIn: time.Hour})

	signed, expiresAt, err := m.Create(testUser)
	if err != nil {
		t.Fatal(err)
	}
	if left := time.Until(expiresAt); left < 59*time.Minute || left > time.Hour {
		t.Errorf("expires in %s, want about 1h", left)
	}
	if got, err := m.Verify(signed); err != nil || got != testUser {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestCreateNeedsUserID(t *testing.T) {
	m := NewManager(config.JWT{PrivateKey: testKey, ExpiresIn: time.Hour})
	if _, _, err := m.Create(User{Username: "ATP-01"}); err == nil {
		t.Error("want an error")
	}
}

func TestVerifyRejects(t *testing.T) {
	sign := func(method jwt.SigningMethod, key any, c jwt.MapClaims) string {
		t.Helper()
		s, err := jwt.NewWithClaims(method, c).SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	otherKey := newKey()
	der, err := x509.MarshalPKIXPublicKey(&testKey.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	publicPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})
	later, before := time.Now().Add(time.Hour).Unix(), time.Now().Add(-time.Hour).Unix()

	tests := []struct {
		name, token string
		want        error
	}{
		{"expired", sign(jwt.SigningMethodRS256, testKey, jwt.MapClaims{"sub": "7", "exp": before}), ErrExpired},
		{"expired with wrong key", sign(jwt.SigningMethodRS256, otherKey, jwt.MapClaims{"sub": "7", "exp": before}), ErrInvalid},
		{"wrong key", sign(jwt.SigningMethodRS256, otherKey, jwt.MapClaims{"sub": "7", "exp": later}), ErrInvalid},
		{"unsigned", sign(jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, jwt.MapClaims{"sub": "7", "exp": later}), ErrInvalid},
		{"other algorithm", sign(jwt.SigningMethodRS512, testKey, jwt.MapClaims{"sub": "7", "exp": later}), ErrInvalid},
		// The public key is not secret, so it must never work as an HMAC key.
		{"HS256 with the public key", sign(jwt.SigningMethodHS256, publicPEM, jwt.MapClaims{"sub": "7", "exp": later}), ErrInvalid},
		{"no expiry", sign(jwt.SigningMethodRS256, testKey, jwt.MapClaims{"sub": "7"}), ErrInvalid},
		{"no user", sign(jwt.SigningMethodRS256, testKey, jwt.MapClaims{"exp": later}), ErrInvalid},
		{"not a token", "abc", ErrInvalid},
		{"empty", "", ErrInvalid},
	}
	m := NewManager(config.JWT{PrivateKey: testKey, ExpiresIn: time.Hour})
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := m.Verify(tt.token); !errors.Is(err, tt.want) || got != (User{}) {
				t.Errorf("got %+v, %v, want %v", got, err, tt.want)
			}
		})
	}
}
