package config

import "fmt"

// Log holds the logger settings.
type Log struct {
	ServiceName string // tells services apart in shared logs
	Level       string // debug, info, warn or error
}

func loadLog() (Log, error) {
	l := Log{
		ServiceName: envOr("SERVICE_NAME", "echoTemplateApi"),
		Level:       "info",
	}
	switch l.Level {
	case "debug", "info", "warn", "error":
		return l, nil
	default:
		return Log{}, fmt.Errorf("LOG_LEVEL %q must be debug, info, warn or error", l.Level)
	}
}
