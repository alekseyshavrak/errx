package errx

// Fields returns additional error fields.
// If error is nil or fields are missing, returns nil.
func Fields(err error) map[string]any {
	e := Normalize(err)
	return e.Fields()
}
