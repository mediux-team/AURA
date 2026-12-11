package httpx

import "context"

type singleAttemptKey struct{}

// WithSingleAttempt makes a media server connection test try once, for someone waiting on the answer
func WithSingleAttempt(ctx context.Context) context.Context {
	return context.WithValue(ctx, singleAttemptKey{}, true)
}

// ConnectionAttempts is how many times a media server connection test tries, more at startup when the server may still be starting
func ConnectionAttempts(ctx context.Context) int {
	if single, _ := ctx.Value(singleAttemptKey{}).(bool); single {
		return 1
	}
	return 3
}
