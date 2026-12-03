package logger

import (
	"io"
	"os"
	"strings"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// Init initializes the global zerolog logger according to log level and environment.
func Init(levelStr, env string) zerolog.Logger {
	level := parseLevel(levelStr)
	zerolog.SetGlobalLevel(level)
	zerolog.TimeFieldFormat = time.RFC3339

	var writer io.Writer = os.Stdout

	// In development, use colored human-readable console writer
	if strings.ToLower(env) == "development" {
		writer = zerolog.ConsoleWriter{
			Out:        os.Stdout,
			TimeFormat: "15:04:05",
		}
	}

	l := zerolog.New(writer).Level(level).With().Timestamp().Caller().Logger()
	log.Logger = l
	return l
}

func parseLevel(levelStr string) zerolog.Level {
	switch strings.ToLower(strings.TrimSpace(levelStr)) {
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
	default:
		return zerolog.InfoLevel
	}
}

// Info returns a logger event with Info level.
func Info() *zerolog.Event {
	return log.Info()
}

// Warn returns a logger event with Warn level.
func Warn() *zerolog.Event {
	return log.Warn()
}

// Error returns a logger event with Error level.
func Error() *zerolog.Event {
	return log.Error()
}

// Debug returns a logger event with Debug level.
func Debug() *zerolog.Event {
	return log.Debug()
}

// Fatal returns a logger event with Fatal level.
func Fatal() *zerolog.Event {
	return log.Fatal()
}
