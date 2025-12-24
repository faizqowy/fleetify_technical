package main

import (
	"log"
	"os"
	"technical-test-backend/controllers"
	"technical-test-backend/database"
	"technical-test-backend/middleware"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/joho/godotenv"
)

func main() {
	// Load Env
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Connect Database
	database.Connect()

	app := fiber.New()

	// CORS
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
	}))

	// Routes
	api := app.Group("/api")

	// Auth
	api.Post("/register", controllers.Register)
	api.Post("/login", controllers.Login)

	// Protected Routes
	api.Use(middleware.Protected())

	// Master Data
	api.Get("/suppliers", controllers.GetSuppliers)
	api.Post("/suppliers", controllers.CreateSupplier)
	api.Put("/suppliers/:id", controllers.UpdateSupplier)
	api.Delete("/suppliers/:id", controllers.DeleteSupplier)

	api.Get("/items", controllers.GetItems)
	api.Post("/items", controllers.CreateItem)
	api.Put("/items/:id", controllers.UpdateItem)
	api.Delete("/items/:id", controllers.DeleteItem)

	// Purchasing
	api.Post("/purchase", controllers.CreatePurchase)
	api.Get("/purchase", controllers.GetPurchases)

	// Start Server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Fatal(app.Listen(":" + port))
}
