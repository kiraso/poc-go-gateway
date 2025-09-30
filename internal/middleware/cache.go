package middleware

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
)

func CacheMiddleware(c *fiber.Ctx) error {
	ctx := context.Background()
	key := "cache:" + c.Path()

	cached, err := rdb.Get(ctx, key).Result()
	if err == nil {
		return c.SendString(cached + " (from cache)")
	}

	resp := "Response from backend"
	rdb.Set(ctx, key, resp, 60*time.Second)

	return c.SendString(resp)
}
