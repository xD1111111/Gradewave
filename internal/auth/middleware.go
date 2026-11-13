package auth

import (
	"crypto/sha256"
	"encoding/json/v2"
	"errors"
	"regexp"
	"slices"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/keyauth"
)

type Role string

const (
	Admin   Role = "admin"
	Teacher Role = "teacher"
	Student Role = "student"
)

type Principal struct {
	Role Role
	ID   int64
}

type Tokens map[[sha256.Size]byte]Principal

var tokenPattern = regexp.MustCompile(`^[a-f0-9]{64}$`)

func ParseTokens(raw string) (Tokens, error) {
	var entries []struct {
		Token string `json:"token"`
		Role  Role   `json:"role"`
		ID    int64  `json:"id"`
	}
	if err := json.Unmarshal([]byte(raw), &entries, json.RejectUnknownMembers(true)); err != nil {
		return nil, errors.New("AUTH_TOKENS contains invalid JSON or unexpected fields")
	}
	if len(entries) == 0 {
		return nil, errors.New("AUTH_TOKENS must be a non-empty JSON array")
	}
	tokens := make(Tokens, len(entries))
	for _, entry := range entries {
		if !tokenPattern.MatchString(entry.Token) {
			return nil, errors.New("tokens must contain 64 lowercase hex digits")
		}
		switch {
		case entry.Role == Admin && entry.ID == 0:
		case (entry.Role == Teacher || entry.Role == Student) && entry.ID > 0:
		default:
			return nil, errors.New("invalid token role or profile ID")
		}
		digest := sha256.Sum256([]byte(entry.Token))
		if _, exists := tokens[digest]; exists {
			return nil, errors.New("duplicate token")
		}
		tokens[digest] = Principal{Role: entry.Role, ID: entry.ID}
	}
	return tokens, nil
}

type principalKey struct{}

func (tokens Tokens) Middleware() fiber.Handler {
	return keyauth.New(keyauth.Config{
		Validator: func(c fiber.Ctx, token string) (bool, error) {
			principal, ok := tokens[sha256.Sum256([]byte(token))]
			if ok {
				c.Locals(principalKey{}, principal)
				c.Set(fiber.HeaderCacheControl, "no-store")
			}
			return ok, nil
		},
		ErrorHandler: func(fiber.Ctx, error) error {
			return fiber.ErrUnauthorized
		},
	})
}

func Current(c fiber.Ctx) Principal {
	principal, _ := c.Locals(principalKey{}).(Principal)
	return principal
}

func Require(roles ...Role) fiber.Handler {
	return func(c fiber.Ctx) error {
		if slices.Contains(roles, Current(c).Role) {
			return c.Next()
		}
		return fiber.ErrForbidden
	}
}
