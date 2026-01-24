package interceptors

import (
	"log"

	"github.com/gofiber/fiber/v2"
)

func PanicInterceptor() fiber.Handler {
	return func(c *fiber.Ctx) (err error) {
		defer func() {
			if r := recover(); r != nil {
				log.Println("Recovered from panic:", r)
				err = fiber.ErrInternalServerError
			}
		}()
		return c.Next()
	}
}
