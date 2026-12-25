package main

import (
	"context"
	"errors"
	"log"
	"os"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Article struct {
	Slug        string     `json:"slug"`
	Title       string     `json:"title"`
	Summary     string     `json:"summary"`
	Category    string     `json:"category"`
	PublishedAt *time.Time `json:"published_at"`
}

type ArticleDetail struct {
	Article
	Body string `json:"body"`
}

func locale(c fiber.Ctx) string {
	if c.Query("locale") == "en" {
		return "en"
	}
	return "id"
}

func main() {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		log.Fatal(err)
	}
	secret := os.Getenv("JWT_SECRET")
	if len(secret) < 32 {
		log.Fatal("JWT_SECRET must be at least 32 characters")
	}

	app := fiber.New()
	app.Get("/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	v1 := app.Group("/v1")

	v1.Post("/auth/login", loginHandler(pool, []byte(secret)))

	admin := v1.Group("/admin", requireAuth([]byte(secret)))
	admin.Get("/me", func (c fiber.Ctx) error {
		return c.JSON(fiber.Map{"id": c.Locals("uid"), "role": c.Locals("role")})
	})

	v1.Get("/articles", func(c fiber.Ctx) error {
		rows, err := pool.Query(c, `
			SELECT t.slug, t.title, t.summary, a.category, a.published_at
			FROM articles a
			JOIN article_translations t ON t.article_id = a.id
			WHERE a.status = 'PUBLISHED' AND t.locale = $1
			ORDER BY a.published_at DESC
			LIMIT 20`, locale(c))
		if err != nil {
			return fiber.ErrInternalServerError
		}
		defer rows.Close()

		items := []Article{}
		for rows.Next() {
			var a Article
			if err := rows.Scan(&a.Slug, &a.Title, &a.Summary, &a.Category, &a.PublishedAt); err != nil {
				return fiber.ErrInternalServerError
			}
			items = append(items, a)
		}
		return c.JSON(items)
	})

	v1.Get("/articles/:slug", func(c fiber.Ctx) error {
		var a ArticleDetail
		err := pool.QueryRow(c, `
			SELECT t.slug, t.title, t.summary, a.category, a.published_at, t.body
			FROM articles a
			JOIN article_translations t ON t.article_id = a.id
			WHERE a.status = 'PUBLISHED' AND t.locale = $1 AND t.slug = $2`,
			locale(c), c.Params("slug")).
			Scan(&a.Slug, &a.Title, &a.Summary, &a.Category, &a.PublishedAt, &a.Body)
		if errors.Is(err, pgx.ErrNoRows) {
			return fiber.ErrNotFound
		}
		if err != nil {
			return fiber.ErrInternalServerError
		}
		return c.JSON(a)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Fatal(app.Listen(":" + port))
}