package log

type contextKey string

func (ck contextKey) String() string {
	return string(ck)
}

var (
	requestIDContextKey contextKey = "requestID"
)
