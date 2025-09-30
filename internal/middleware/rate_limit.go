package middleware

import (
	"context"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/gofiber/fiber/v2"
)

var rdb = redis.NewClient(&redis.Options{
	Addr: "localhost:6379",
})

func RateLimit(c *fiber.Ctx) error {
	ip := c.IP()
	ctx := context.Background()

	count, _ := rdb.Incr(ctx, ip).Result()
	if count == 1 {
		rdb.Expire(ctx, ip, time.Minute)
	}

	if count > 100 {
		return c.Status(fiber.StatusTooManyRequests).SendString("Too many requests")
	}

	return c.Next()
}
