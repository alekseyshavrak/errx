# errx

The ```errx``` package delivers a powerful, flexible typed error system for Go applications, designed to make error handling clear, expressive, and production-ready. It enables developers to enrich errors with structured metadata, user-facing messages, and custom fields, improving observability, debuggability, and overall code quality.

![errx logo](./assets/logo.jpg)

---

## Features

- Typed sentinel errors (`ErrInternal`, `ErrValidation`, etc.)
- Compatible with `errors.Is` / `errors.As`
- Wraps original cause
- Public (user-facing) messages safe for API responses
- Structured key-value fields for logs and observability
- Operation (`op`) tagging to identify failure points
- Designed for production use in HTTP / gRPC services

---

## Installation

```bash
go get github.com/alekseyshavrak/errx
```

---

## Quick start
```go
err := errx.Internal(io.ErrUnexpectedEOF,
    errx.WithOp("repo.user.insert"),
    errx.WithPublicMessage("Something went wrong"),
    errx.WithField("user_id", id),
)

if errors.Is(err, errx.ErrInternal) {
    log.Error(err)
}
```

## Example
Suppose you have a use case responsible for creating new users.
```go
// internal/usecase/create_user.go
user, err := uc.userRepo.GetByEmail(ctx, payload.Email)

// Internal error
if err != nil {
    return errx.Internal(err,
        errx.WithOp("usecase.create-user"),
        errx.WithPublicMessage("Failed to create user"),
        errx.WithField("email", payload.Email),
    )
}

// Validation error
if user != nil {
    return errx.Validation(nil,
        errx.WithOp("usecase.create-user"),
        errx.WithPublicMessage("User already exists"),
        errx.WithField("email", payload.Email),
    )
}
```

Handling the error in an HTTP handler:
```go
// internal/http/user/handler.go
if errors.Is(err, errx.ErrInternal) {
    log.Error(err, "failed to create user")
    return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
        "error": errx.PublicMessage(err),
    })
}

if errors.Is(err, errx.ErrValidation) {
    log.Warn(err, "failed to create user")
    return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
        "message": errx.PublicMessage(err),
    })
}
```

---

## Concepts
- **Type** – error category (internal, validation, etc.)
- **Cause** – original wrapped error
- **PublicMessage** – safe message for client responses
- **Fields** – structured metadata for logs and metrics
- **Op** – operation identifier where the error occurred

---

## Logging
```go
log.Error("request failed",
    "err", err,
    "type", errx.Type(err),
    "op", errx.Op(err),
    "fields", errx.Fields(err),
)
```

---

## Recommended HTTP mapping
| Type            | HTTP | Description                   |
|:----------------|:-----|:------------------------------|
| ErrValidation   | 400  | Invalid user input            |
| ErrUnauthorized | 401  | Authentication failed         |
| ErrForbidden    | 403  | Access denied                 |
| ErrNotFound     | 404  | Resource not found            |
| ErrConflict     | 409  | Conflict / already exists     |
| ErrInternal     | 500  | Internal server error         |

---

## Compatibility
- Go 1.22+
- Semantic Versioning (semver)

