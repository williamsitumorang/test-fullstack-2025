package main

import (
	"encoding/json"
	"log"
	"os"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	addr := os.Getenv("REDIS_ADDR")     
	user := os.Getenv("REDIS_USERNAME") 
	pass := os.Getenv("REDIS_PASSWORD") 
	useTLS := os.Getenv("REDIS_TLS") == "true"

	if err := InitRedisWithOptions(addr, 0, user, pass, useTLS); err != nil {
		log.Fatalf("redis init error: %v", err)
	}

	seed := userRecord{
		Realname: "Aberto Doni Sianturi",
		Email:    "adss@gmail.com",
		Password: "7c4a8d09ca3762af61e59520943dc26494f8941b", // sha1("123456")
	}
	b, _ := json.Marshal(seed)
	if err := rdb.Set(ctx, "login_aberto", b, 0).Err(); err != nil {
		log.Fatalf("failed to seed: %v", err)
	}


	app := fiber.New()

	app.Get("/f/:n", func(c *fiber.Ctx) error {
		n, err := strconv.Atoi(c.Params("n"))
		if err != nil || n < 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "n must be non-negative integer",
			})
		}
		return c.JSON(fiber.Map{"n": n, "result": F(n).String()})
	})

	app.Post("/login", LoginHandler)

	log.Fatal(app.Listen(":8080"))
}
