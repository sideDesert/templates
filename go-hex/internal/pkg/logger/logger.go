package logger

import (
	"context"
)

// Field is a structured log field (key-value pair)
type Field struct {
	Key   string
	Value any
}

// Logger is the interface used across ALL features & adapters.
type Logger interface {
	Debug(msg string, fields ...Field)
	Info(msg string, fields ...Field)
	Warn(msg string, fields ...Field)
	Error(msg string, fields ...Field)

	// WithFields returns a logger enriched with static fields.
	WithFields(fields ...Field) Logger

	// WithContext extracts contextual fields (request ID, user ID, etc.)
	// and returns a logger enriched with them.
	WithContext(ctx context.Context) Logger
}
