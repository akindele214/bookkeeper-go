package main

import (
	"go_book_api/api"
	"go_book_api/api/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	api.InitDB()
	r := gin.Default()

	// Public routes
	r.POST("/token", handlers.UserLogin)
	r.POST("/register", handlers.CreateUser)

	// protected routes
	protected := r.Group("/", api.JWTAuthMiddleware())
	{
		protected.POST("/book", handlers.CreateBook)
		protected.GET("/books", handlers.GetBooks)
		protected.GET("/book/:id", handlers.GetBook)
		protected.PUT("/book/:id", handlers.UpdateBook)
		protected.DELETE("/book/:id", handlers.DeleteBook)
	}

	r.Run(":8080")
}
