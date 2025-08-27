package main

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"log"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/gofiber/fiber/v2"
)

var ctx = context.Background()
var redisClient *redis.Client

type UserData struct {
	Realname string `json:"realname"`
	Email    string `json:"email"`
	Password string `json:"password"` 
}

func initRedis() {
	redisClient = redis.NewClient(&redis.Options{
		Addr:     "localhost:6379", 
		Password: "",             
		DB:       0,                
	})

	
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := redisClient.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("Gagal terhubung ke Redis: %v", err)
	}
	log.Println("Berhasil terhubung ke Redis!")
}

func hashPassword(password string) string {
	sha1Hash := sha1.New()
	sha1Hash.Write([]byte(password))
	return hex.EncodeToString(sha1Hash.Sum(nil))
}

func main() {
	
	initRedis()

	app := fiber.New()

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Selamat Datang!")
	})

	
	app.Post("/register", func(c *fiber.Ctx) error {
		type RegisterRequest struct {
			Username string `json:"username"`
			Password string `json:"password"`
			Realname string `json:"realname"`
			Email    string `json:"email"`
		}

		req := new(RegisterRequest)

		if err := c.BodyParser(req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "request body tidak valid",
			})
		}

		hashedPassword := hashPassword(req.Password)

		userData := UserData{
			Realname: req.Realname,
			Email:    req.Email,
			Password: hashedPassword,
		}

		userJSON, err := json.Marshal(userData)
		if err != nil {
			log.Printf("Error pada user data: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Gagal untuk mendaftarkan user",
			})
		}

		key := "login_" + req.Username
		err = redisClient.Set(ctx, key, userJSON, 0).Err()
		if err != nil {
			log.Printf("Gagal menyimpan user ke Redis: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Gagal untuk mendaftarkan user",
			})
		}

		return c.Status(fiber.StatusCreated).JSON(fiber.Map{
			"message": "User berhasil didaftarkan",
		})
	})

	
	app.Post("/login", func(c *fiber.Ctx) error {
		type LoginRequest struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}

		req := new(LoginRequest)

		if err := c.BodyParser(req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "request body tidak valid",
			})
		}

		hashedPassword := hashPassword(req.Password)
		key := "login_" + req.Username

		storedUserJSON, err := redisClient.Get(ctx, key).Result()
		if err == redis.Nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"message": "username atau password tidak valid",
			})
		} else if err != nil {
			log.Printf("Gagal menerima user dari Redis: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Login gagal",
			})
		}

		var storedUserData UserData
		err = json.Unmarshal([]byte(storedUserJSON), &storedUserData)
		if err != nil {
			log.Printf("Terjadi kesalahan data: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Login gagal",
			})
		}

		if hashedPassword == storedUserData.Password {
			return c.Status(fiber.StatusOK).JSON(fiber.Map{
				"message": "Login berhasil",
				"user": fiber.Map{
					"realname": storedUserData.Realname,
					"email":    storedUserData.Email,
				},
			})
		} else {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"message": "username atau password tidak valid",
			})
		}
	})

	log.Fatal(app.Listen(":3000"))
}