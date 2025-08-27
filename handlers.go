package main

import (
	"context"
	"crypto/sha1"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

var (
	rdb *redis.Client
	ctx = context.Background()
)

func InitRedisWithOptions(addr string, db int, username, password string, tlsEnabled bool) error {
	opts := &redis.Options{
		Addr:     addr,
		DB:       db,
		Username: username,
		Password: password,
	}
	if tlsEnabled {
		opts.TLSConfig = &tls.Config{MinVersion: tls.VersionTLS12}
	}
	rdb = redis.NewClient(opts)
	_, err := rdb.Ping(ctx).Result()
	return err
}

func InitRedis(addr string, db int, password string) error {
	return InitRedisWithOptions(addr, db, "", password, false)
}

type userRecord struct {
	Realname string `json:"realname"`
	Email    string `json:"email"`
	Password string `json:"password"` // simpan SHA1 hex
}

func LoginHandler(c *fiber.Ctx) error {
	var req struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid body"})
	}
	if req.Username == "" || req.Email == "" || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "username, email, and password are required",
		})
	}

	key := "login_" + req.Username
	val, err := rdb.Get(ctx, key).Result()
	if err == redis.Nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "user not found"})
	} else if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "redis error"})
	}

	var rec userRecord
	if err := json.Unmarshal([]byte(val), &rec); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "invalid stored data"})
	}

	if req.Email != rec.Email {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "wrong email"})
	}

	// Cek password (SHA1)
	h := sha1.New()
	h.Write([]byte(req.Password))
	hashed := hex.EncodeToString(h.Sum(nil))
	if hashed != rec.Password {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "wrong password"})
	}

	return c.JSON(fiber.Map{
		"message":  "login success",
		"realname": rec.Realname,
		"email":    rec.Email,
	})
}
