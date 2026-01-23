package errs

import (
	"fmt"
	"strings"
)

type ErrorBuilder struct {
	StatusCode  int
	Message     string
	OriginError error
}

func New(statusCode int, message string, err error) *ErrorBuilder {
	return &ErrorBuilder{
		StatusCode:  statusCode,
		Message:     message,
		OriginError: err,
	}
}

func (eb *ErrorBuilder) SetStatusCode(statusCode int) {
	eb.StatusCode = statusCode
}

func (eb *ErrorBuilder) SetMessage(message string) {
	eb.Message = message
}

func (eb *ErrorBuilder) SetOriginError(err error) {
	eb.OriginError = err
}

func (eb *ErrorBuilder) Error() string {
	var sb strings.Builder
	sb.Grow(512)

	sb.WriteString("status=")
	sb.WriteString(fmt.Sprint(eb.StatusCode))
	sb.WriteString("; message=")
	sb.WriteString(fmt.Sprint(eb.Message))

	if eb.OriginError != nil {
		sb.WriteString("; error=")
		sb.WriteString(fmt.Sprint(eb.OriginError))
	}

	return sb.String()
}
