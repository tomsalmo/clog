package clog

import (
	"log/slog"
	"net/http"
)

type (
	options struct {
		logCookieNames bool
		logger         *slog.Logger
		extractors     []Extractor
		skippers       []Skipper
	}

	Option func(*options)

	// Extractor is an anonymous function that extract slog Attrs from a http request
	Extractor func(r *http.Request) []slog.Attr

	// Skipper is an anonymous function to skip logging a request based on its request or response HTTP status code
	Skipper func(r *http.Request, statusCode int) bool
)

// LogCookieNames configures clog to log the names of all cookies sent on the request, or set by the response.
func LogCookieNames(o *options) {
	o.logCookieNames = true
}

// WithLogger uses the supplied *slog.Logger, instead of the default log/slog logger
func WithLogger(l *slog.Logger) Option {
	return func(o *options) {
		if l == nil {
			return
		}
		o.logger = l
	}
}

// WithExtractor adds an extractor to log additional attrs from the request in the middleware
func WithExtractor(fn Extractor) Option {
	return func(o *options) {
		if fn == nil {
			return
		}
		o.extractors = append(o.extractors, fn)
	}
}

// WithSkipper allows to skip a line based on the request and response status.
//
// If any skipper returns true, the request will not be logged.
func WithSkipper(fn Skipper) Option {
	return func(o *options) {
		if fn == nil {
			return
		}
		o.skippers = append(o.skippers, fn)
	}
}
