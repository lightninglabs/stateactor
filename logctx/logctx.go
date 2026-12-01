// Package logctx carries a btclog logger through a context. The actor runtime
// attaches its configured logger here, and handlers read it back. Consumers
// that keep their own context-logger helpers must delegate to this package so
// that both sides use the same context key.
package logctx

import (
	"context"

	"github.com/btcsuite/btclog/v2"
)

// loggerKey is the context key for storing a logger. Using an unexported empty
// struct as the key type ensures that only this package can create the key.
type loggerKey struct{}

// ContextWithLogger returns a new context with the given logger attached.
func ContextWithLogger(ctx context.Context, log btclog.Logger) context.Context {
	return context.WithValue(ctx, loggerKey{}, log)
}

// LoggerFromContext extracts the logger from the context. If no logger is
// present, it returns btclog.Disabled, which safely discards all log calls.
func LoggerFromContext(ctx context.Context) btclog.Logger {
	log, ok := ctx.Value(loggerKey{}).(btclog.Logger)
	if !ok || log == nil {
		return btclog.Disabled
	}

	return log
}

// MustLoggerFromContext extracts the logger from the context and panics if
// none is present.
func MustLoggerFromContext(ctx context.Context) btclog.Logger {
	log, ok := ctx.Value(loggerKey{}).(btclog.Logger)
	if !ok || log == nil {
		panic("no logger in context")
	}

	return log
}
