package errx

// Option represents an option for configuring an error.
type Option func(*Error)

// WithOp sets the operation where the error occurred.
func WithOp(op string) Option {
	return func(e *Error) { e.op = op }
}

// WithPublicMessage sets the public error message.
func WithPublicMessage(msg string) Option {
	return func(e *Error) {
		e.publicMsg = msg
	}
}

// WithField adds an additional field to the error.
func WithField(k string, v any) Option {
	return func(e *Error) {
		if e == nil {
			return
		}
		if e.fields == nil {
			e.fields = make(map[string]any, 4)
		}
		e.fields[k] = v
	}
}
