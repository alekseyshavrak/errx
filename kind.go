package errx

// Kind represents error type.
type Kind uint8

// kindTarget is used for error type checking.
type kindTarget struct{ k Kind }

// Error type constants.
const (
	kindUnknown      Kind = iota // Unknown error
	kindValidation               // Validation error
	kindUnauthorized             // Authentication error
	kindForbidden                // Access error
	kindNotFound                 // Resource not found
	kindConflict                 // Conflict error
	kindInternal                 // Internal error
	kindUnavailable              // Service unavailable
)

// Exported constants for external use
const (
	KindUnknown      = kindUnknown
	KindValidation   = kindValidation
	KindUnauthorized = kindUnauthorized
	KindForbidden    = kindForbidden
	KindNotFound     = kindNotFound
	KindConflict     = kindConflict
	KindInternal     = kindInternal
	KindUnavailable  = kindUnavailable
)

// String returns string representation of error type.
func (k Kind) String() string {
	switch k {
	case kindValidation:
		return "validation"
	case kindUnauthorized:
		return "unauthorized"
	case kindForbidden:
		return "forbidden"
	case kindNotFound:
		return "not_found"
	case kindConflict:
		return "conflict"
	case kindInternal:
		return "internal"
	case kindUnavailable:
		return "unavailable"
	default:
		return "unknown"
	}
}

// Error returns string representation of error type.
func (t kindTarget) Error() string {
	return t.k.String()
}
