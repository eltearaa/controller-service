package context

import "context"

type contextKey string

func (ck contextKey) String() string {
	return string(ck)
}

var (
	RequestIDContextKey contextKey = "requestID"
)

func GetRequestIDFromContext(ctx context.Context) string {
	if requestID, ok := ctx.Value(RequestIDContextKey).(string); ok {
		return requestID
	}

	return ""
}
