package errs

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
	return eb.OriginError.Error()
}

func (eb *ErrorBuilder) ErrorMessage() string {
	return eb.Message
}
