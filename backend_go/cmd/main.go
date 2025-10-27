package main

import(
	"log"

	"backend_go/config"
	"backend_go/database"
	"backend_go/handlers"
	"backend_go/models"
	"backend_go/routes"
	"backend_go/services"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	// Load configuration
	config.LoadEnv()

	// Connect to database
	db := database.ConnectDB()

	if err := db.AutoMigrate(&models.User{}, &models.UserSession{}, &models.Follow{}, &models.Post{}); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	authService := services.NewAuthService(db)
	followService := services.NewFollowService(db)
	postService := services.NewPostService(db)
	userService := services.NewUserService(db)

	authHandler := handlers.NewAuthHandler(authService)
	followHandler := handlers.NewFollowHandler(followService)
	postHandler := handlers.NewPostHandler(postService)
	userHandler := handlers.NewUserHandler(userService)

	app := fiber.New()

	app.Use(cors.New()) 
	app.Use(logger.New())

	routes.SetupRoutes(app, authHandler, followHandler, postHandler, userHandler)

	port := config.GetEnv("PORT")
	if port == "" {
		port = "8080" // Default port
	}

	log.Printf("Server is starting on port %s", port)
	log.Fatal(app.Listen(":" + port))

	if err := app.Listen(":" + port); err != nil {
		log.Fatalf("❌ Failed to start server: %v", err)
	}
}