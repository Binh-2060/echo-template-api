package config

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestJWT(t *testing.T) {
	dir := t.TempDir()
	writePEM := func(name, kind string, der []byte) string {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: kind, Bytes: der}), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	newKey := func(bits int) *rsa.PrivateKey {
		t.Helper()
		key, err := rsa.GenerateKey(rand.Reader, bits)
		if err != nil {
			t.Fatal(err)
		}
		return key
	}

	key := newKey(2048)
	pkcs8, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	good := writePEM("pkcs8.pem", "PRIVATE KEY", pkcs8)
	goodOld := writePEM("pkcs1.pem", "RSA PRIVATE KEY", x509.MarshalPKCS1PrivateKey(key))
	public := writePEM("public.pem", "RSA PUBLIC KEY", x509.MarshalPKCS1PublicKey(&key.PublicKey))
	short := writePEM("short.pem", "RSA PRIVATE KEY", x509.MarshalPKCS1PrivateKey(newKey(1024)))

	tests := []struct {
		name, file, expiresIn string
		want                  time.Duration
		wantErr               string
	}{
		{"default expiry", good, "", time.Hour, ""},
		{"expiry set", good, "15m", 15 * time.Minute, ""},
		{"PKCS1 key", goodOld, "", time.Hour, ""},
		{"not set", "", "", 0, "JWT_PRIVATE_KEY_FILE"},
		{"missing file", filepath.Join(dir, "nope.pem"), "", 0, "JWT_PRIVATE_KEY_FILE"},
		{"public key", public, "", 0, "JWT_PRIVATE_KEY_FILE"},
		{"short key", short, "", 0, "1024 bits"},
		{"bad expiry", good, "soon", 0, "JWT_EXPIRES_IN"},
		{"negative expiry", good, "-1h", 0, "JWT_EXPIRES_IN"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("JWT_PRIVATE_KEY_FILE", tt.file)
			t.Setenv("JWT_EXPIRES_IN", tt.expiresIn)

			got, err := loadJWT()
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("error = %v, want it to mention %s", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !key.Equal(got.PrivateKey) || got.ExpiresIn != tt.want {
				t.Errorf("wrong key or expiry: %s", got.ExpiresIn)
			}
		})
	}
}
