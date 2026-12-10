package auth

import (
	"errors"

	"github.com/gofiber/fiber/v2"

	"github.com/zolido/backend/internal/httpx"
)

// AccountStatusGuard re-reads users.status on every request so a blocked /
// suspended / disabled customer or seller loses API access immediately instead
// of waiting for the access JWT to expire (~30m). Admin routes already use the
// stronger AdminGuard; this is the lighter equivalent for other portals.
func AccountStatusGuard(repo *Repository) fiber.Handler {
	return func(c *fiber.Ctx) error {
		p := From(c)
		if p == nil {
			return httpx.Unauthorized("unauthenticated", "Authentication required")
		}
		status, err := repo.UserStatus(c.Context(), p.UserID)
		if errors.Is(err, ErrNotFound) {
			return httpx.Unauthorized("invalid_token", "Invalid or expired token")
		}
		if err != nil {
			return err
		}
		switch status {
		case "active":
			return c.Next()
		case "suspended":
			return httpx.Forbidden("account_suspended", "This account is suspended")
		case "blocked":
			return httpx.Forbidden("account_blocked", "This account has been blocked")
		default:
			return httpx.Forbidden("account_inactive", "This account is inactive")
		}
	}
}
