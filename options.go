package clog

import (
	"log/slog"
	"net/http"
)

type (
	options struct {
		logCookieNames bool
		logger         *slog.Logger
		extractors     []Extactor
	}

	Option func(*options)

	// Extactor is an anonymous function that extract slog Attrs from a http request
	Extactor func(r *http.Request) []slog.Attr
)

// LogCookieNames configures clog to log the names of all cookies sent on the request, or set by the response.
func LogCookieNames(o *options) {
	o.logCookieNames = true
}

// WithLogger uses the supplied *slog.Logger, instead of the default log/slog logger
func WithLogger(l *slog.Logger) func(*options) {
	return func(o *options) {
		o.logger = l
	}
}

// WithExtractor adds an extractor to log additional attrs from the request in the middleware
func WithExtractor(fn Extactor) func(*options) {
	return func(o *options) {
		o.extractors = append(o.extractors, fn)
	}
}
