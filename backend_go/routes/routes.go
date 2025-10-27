package routes

import (
	"backend_go/handlers"
	"backend_go/middlewares"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App, 
	authHandler *handlers.AuthHandler, 
	followHandler *handlers.FollowHandler, 
	postHandler *handlers.PostHandler, 
	userHandler *handlers.UserHandler) {

	api := app.Group("/api")

	auth := api
	auth.Post("/register", authHandler.Register)
	auth.Post("/login", authHandler.Login)
	auth.Post("/logout", authHandler.Logout)
	auth.Post("/refresh", authHandler.RefreshToken)

	follow := api.Group("/follow")
	follow.Use(middlewares.AuthRequired)
	follow.Post("/:id", followHandler.HandleFollowUser)
	follow.Delete("/:id", followHandler.HandleUnfollowUser)

	api.Post("/post", middlewares.AuthRequired, postHandler.HandleCreatePost )
	api.Get("/feed", middlewares.AuthRequired, postHandler.HandleGetFeeds )

	api.Get("/suggestions", middlewares.AuthRequired, userHandler.HandleGetSuggestedUsers)
	api.Get("/top-users",  userHandler.HandleGetTopUsers)
}