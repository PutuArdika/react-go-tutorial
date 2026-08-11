package main

import (
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"
)

// testFiber starts a minimal Fiber server to verify the framework is working.
func testFiber() {
	app := fiber.New()

	app.Get("/test", func(c *fiber.Ctx) error {
		return c.SendString("Fiber is working!")
	})

	fmt.Println("Testing Fiber on http://localhost:3001/test")
	log.Fatal(app.Listen(":3001"))
}
