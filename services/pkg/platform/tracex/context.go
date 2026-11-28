package tracex

import "context"

type traceIDKey struct{}

// WithTraceID returns a child context carrying traceID.
// ctx must be non-nil.
func WithTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, traceIDKey{}, traceID)
}

// TraceID returns the trace ID in ctx, or an empty string if absent.
// ctx must be non-nil.
func TraceID(ctx context.Context) string {
	traceID, _ := ctx.Value(traceIDKey{}).(string)
	return traceID
}
