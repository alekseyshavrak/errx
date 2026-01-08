package errx

import (
	"fmt"
	"strings"
	"unicode"
)

// Op returns the operation where the error occurred.
func (e *Error) Op() string {
	if e == nil {
		return "unknown"
	}
	if e.op != "" {
		return e.op
	}
	return "unknown"
}

// PublicMessage returns the public error message.
func (e *Error) PublicMessage() string {
	if e == nil {
		return "Unknown Error"
	}
	if e.publicMsg != "" {
		return e.publicMsg
	}
	return messageFormatter(fmt.Sprintf("%s error", e.kind))
}

// Fields returns additional error fields.
func (e *Error) Fields() map[string]any {
	if e == nil || len(e.fields) == 0 {
		return nil
	}
	out := make(map[string]any, len(e.fields))
	for k, v := range e.fields {
		out[k] = v
	}
	return out
}

// messageFormatter formats the message, making the first letter of each word uppercase.
func messageFormatter(s string) string {
	words := strings.Fields(s)

	for i, w := range words {
		r := []rune(w)
		if len(r) == 0 {
			continue
		}
		r[0] = unicode.ToUpper(r[0])
		words[i] = string(r)
	}

	return strings.Join(words, " ")
}
