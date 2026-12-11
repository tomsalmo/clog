# Clog is a Canonical Log

## Middleware
 
The middleware captures the request metadata (path, method, and remote address), and response metadata (status code, duration) and logs a single line.

### Panics

The middleware wraps the next handler with a `recover()` to log a line even when the downstream handlers panic, then re-panics. If you want to recover from panics you must add another recoverer middleware upstream of clog.

### Skippers

You can use `WithSkipper` to skip logging a request based on the http request, or the response status code. If any skipper evaluates true, the log is skipped for that request.

### Extractors

Use `WithExtractor` to invoke extractors on every request. These are functions that are given the request as a parameter, and allow you to log additional details such as request headers during middleware, instead of having to add an additional middleware to attach the attr via context.
