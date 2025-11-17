package logger

import (
	"context"
	"os"
	"strings"
	"time"

	"github.com/rs/zerolog"
	"github.com/sideDesert/go-hex/internal/config"
	"github.com/sideDesert/go-hex/internal/pkg/logger"
)

type ZeroLogger struct {
	l zerolog.Logger
}

func NewZerologLogger(cfg *config.Config) (logger.Logger, error) {
	level := parseZerologLevel(cfg.Logging.Logger)

	z := zerolog.New(os.Stdout).
		Level(level).
		With().
		Timestamp().
		Caller().
		Logger()

	if cfg.App.Env == config.ENV_DEV {
		// Pretty logging for dev mode
		z = z.Output(zerolog.ConsoleWriter{
			Out:        os.Stdout,
			TimeFormat: time.RFC3339,
		})
	}

	return &ZeroLogger{l: z}, nil
}

func (z *ZeroLogger) Debug(msg string, fields ...logger.Field) {
	z.l.Debug().Fields(convert(fields)).Msg(msg)
}

func (z *ZeroLogger) Info(msg string, fields ...logger.Field) {
	z.l.Info().Fields(convert(fields)).Msg(msg)
}

func (z *ZeroLogger) Warn(msg string, fields ...logger.Field) {
	z.l.Warn().Fields(convert(fields)).Msg(msg)
}

func (z *ZeroLogger) Error(msg string, fields ...logger.Field) {
	z.l.Error().Fields(convert(fields)).Msg(msg)
}

func (z *ZeroLogger) WithFields(fields ...logger.Field) logger.Logger {
	return &ZeroLogger{
		l: z.l.With().Fields(convert(fields)).Logger(),
	}
}

// Context-aware logger (extract request ID, user ID, etc.)
func (z *ZeroLogger) WithContext(ctx context.Context) logger.Logger {
	return &ZeroLogger{
		l: z.l.With().Fields(ctx).Logger(),
	}
}

// ----------------------------
// Helpers
// ----------------------------

// Convert []Field → map[string]any for Zerolog
func convert(fields []logger.Field) map[string]any {
	out := make(map[string]any, len(fields))
	for _, f := range fields {
		out[f.Key] = f.Value
	}
	return out
}

// ----------------------------
// Log level parsing
// ----------------------------
func parseZerologLevel(lvl string) zerolog.Level {
	switch strings.ToLower(lvl) {
	case "debug":
		return zerolog.DebugLevel
	case "info":
		return zerolog.InfoLevel
	case "warn", "warning":
		return zerolog.WarnLevel
	case "error":
		return zerolog.ErrorLevel
	case "fatal":
		return zerolog.FatalLevel
	}
	return zerolog.InfoLevel
}
