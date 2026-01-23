package context

type contextKey string

func (ck contextKey) String() string {
	return string(ck)
}

var (
	RequestIDContextKey contextKey = "requestID"
)
