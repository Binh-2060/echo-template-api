package config

import (
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// setEnv clears every database variable, then sets the given ones.
func setEnv(t *testing.T, env map[string]string) {
	t.Helper()
	for _, key := range []string{
		"DATABASE_URL", "DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_NAME", "DB_SSLMODE", "DB_SCHEMA",
		"DB_MAX_CONNS", "DB_MIN_CONNS", "DB_MAX_CONN_LIFETIME", "DB_MAX_CONN_IDLE_TIME",
	} {
		t.Setenv(key, env[key])
	}
}

func TestDatabaseFromParts(t *testing.T) {
	const password = `p@ss:w/rd?#$% 1`
	setEnv(t, map[string]string{
		"DB_HOST": "localhost", "DB_PORT": "9000", "DB_USER": "me",
		"DB_PASSWORD": password, "DB_NAME": "shop", "DB_SSLMODE": "disable", "DB_SCHEMA": "sales",
	})

	db, err := loadDatabase()
	if err != nil {
		t.Fatal(err)
	}
	if db.Schema != "sales" {
		t.Errorf("Schema = %q, want sales", db.Schema)
	}
	// Parse with pgx to check that the special characters survive.
	pc, err := pgxpool.ParseConfig(db.URL)
	if err != nil {
		t.Fatal(err)
	}
	c := pc.ConnConfig
	if c.Host != "localhost" || c.Port != 9000 || c.User != "me" || c.Password != password || c.Database != "shop" {
		t.Errorf("got host=%q port=%d user=%q password=%q database=%q", c.Host, c.Port, c.User, c.Password, c.Database)
	}
}

func TestDatabaseURLWins(t *testing.T) {
	const want = "postgres://a:b@db:5432/x"
	setEnv(t, map[string]string{"DATABASE_URL": want, "DB_HOST": "other"})

	db, err := loadDatabase()
	if err != nil || db.URL != want {
		t.Errorf("got %q, %v", db.URL, err)
	}
}

func TestDatabaseErrors(t *testing.T) {
	const u = "postgres://a:b@db:5432/x"
	tests := []struct {
		name, wantKey string
		env           map[string]string
	}{
		{"nothing set", "DB_HOST", nil},
		{"bad port", "DB_PORT", map[string]string{"DB_HOST": "h", "DB_USER": "u", "DB_NAME": "n", "DB_PORT": "x"}},
		{"zero max", "DB_MAX_CONNS", map[string]string{"DATABASE_URL": u, "DB_MAX_CONNS": "0"}},
		{"min above max", "DB_MIN_CONNS", map[string]string{"DATABASE_URL": u, "DB_MAX_CONNS": "2", "DB_MIN_CONNS": "3"}},
		{"duration without unit", "DB_MAX_CONN_LIFETIME", map[string]string{"DATABASE_URL": u, "DB_MAX_CONN_LIFETIME": "60"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, tt.env)
			if _, err := loadDatabase(); err == nil || !strings.Contains(err.Error(), tt.wantKey) {
				t.Errorf("got error %v, want one naming %s", err, tt.wantKey)
			}
		})
	}
}
