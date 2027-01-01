package config

import (
	"crypto/rsa"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const minRSABits = 2048 // the smallest key RS256 allows

// JWT holds the access token settings.
type JWT struct {
	PrivateKey *rsa.PrivateKey // signs the tokens: do not log it; it also contains the public key
	ExpiresIn  time.Duration
}

func loadJWT() (JWT, error) {
	key, err := loadRSAKey("JWT_PRIVATE_KEY_FILE")
	if err != nil {
		return JWT{}, err
	}
	expiresIn, err := envDuration("JWT_EXPIRES_IN", "1h")
	if err != nil {
		return JWT{}, err
	}
	return JWT{PrivateKey: key, ExpiresIn: expiresIn}, nil
}

// loadRSAKey reads the PEM private key from the file named by the variable.
func loadRSAKey(env string) (*rsa.PrivateKey, error) {
	path := os.Getenv(env)
	if path == "" {
		return nil, fmt.Errorf("%s is required: the path of an RSA private key in PEM format", env)
	}
	pem, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", env, err)
	}
	key, err := jwt.ParseRSAPrivateKeyFromPEM(pem)
	if err != nil {
		return nil, fmt.Errorf("%s: %q is not an RSA private key: %w", env, path, err)
	}
	if bits := key.N.BitLen(); bits < minRSABits {
		return nil, fmt.Errorf("%s: key has %d bits, need at least %d", env, bits, minRSABits)
	}
	return key, nil
}
