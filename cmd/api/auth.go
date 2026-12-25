package main

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type loginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func loginHandler(pool *pgxpool.Pool, secret []byte) func(fiber.Ctx) error {
	return func(c fiber.Ctx) error {
		var in loginReq
		if err := json.Unmarshal(c.Body(), &in); err != nil {
			return fiber.ErrBadRequest
		}

		var id int64
		var hash, role string
		err := pool.QueryRow(c,
			`SELECT id, password_hash, role FROM users WHERE email = $1`,
			strings.ToLower(strings.TrimSpace(in.Email)),
		).Scan(&id, &hash, &role)
		if err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Password)) != nil {
			return fiber.NewError(fiber.StatusUnauthorized, "invalid credentials")
		}

		token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"sub":  strconv.FormatInt(id, 10),
			"role": role,
			"exp":  time.Now().Add(8 * time.Hour).Unix(),
		}).SignedString(secret)
		if err != nil {
			return fiber.ErrInternalServerError
		}
		return c.JSON(fiber.Map{"token": token})
	}
}

func requireAuth(secret []byte) func(fiber.Ctx) error {
	return func(c fiber.Ctx) error {
		raw, ok := strings.CutPrefix(c.Get("Authorization"), "Bearer ")
		if !ok {
			return fiber.ErrUnauthorized
		}
		token, err := jwt.Parse(raw,
			func(*jwt.Token) (any, error) { return secret, nil },
			jwt.WithValidMethods([]string{"HS256"}),
		)
		if err != nil || !token.Valid {
			return fiber.ErrUnauthorized
		}
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			return fiber.ErrUnauthorized
		}
		c.Locals("uid", claims["sub"])
		c.Locals("role", claims["role"])
		return c.Next()
	}
}