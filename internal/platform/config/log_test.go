package config

import "testing"

func TestLog(t *testing.T) {
	tests := []struct {
		name, service string
		want          Log
	}{
		{"default", "", Log{"echoTemplateApi", "info"}},
		{"service name set", "shop", Log{"shop", "info"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("SERVICE_NAME", tt.service)
			if got, err := loadLog(); err != nil || got != tt.want {
				t.Errorf("got %+v, %v", got, err)
			}
		})
	}
}
