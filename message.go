package errx

// PublicMessage returns the public error message.
// If error is nil, returns an empty string.
func PublicMessage(err error) string {
	if err == nil {
		return ""
	}
	e := Normalize(err)
	return e.PublicMessage()
}

// Op returns the operation where the error occurred.
// If error is nil, returns an empty string.
func Op(err error) string {
	if err == nil {
		return ""
	}
	e := Normalize(err)
	return e.Op()
}
