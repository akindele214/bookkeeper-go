package handlers

import (
	"errors"
	"fmt"
	"go_book_api/api"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// CreateBook handles the HTTP POST request to create a new book.
// It binds the incoming JSON payload to a Book struct, validates the input,
// saves the book to the database, and returns a JSON response indicating success or failure.
func CreateBook(c *gin.Context) {
	var book api.Book

	//bind the request body
	if err := c.ShouldBindJSON(&book); err != nil {
		api.ResponseJSON(c, http.StatusBadRequest, "Invalid input", nil)
		return
	}
	api.DB.Create(&book)
	api.ResponseJSON(c, http.StatusCreated, "Book created successfully", book)
}

// GetBooks handles the HTTP GET request to retrieve all books from the database.
// It responds with a JSON containing the list of books and a success message.
func GetBooks(c *gin.Context) {
	var books []api.Book
	api.DB.Find(&books)
	api.ResponseJSON(c, http.StatusOK, "Books retrieved successfully", books)
}

// GetBook handles the HTTP GET request to retrieve a book by its ID.
// It fetches the book from the database using the provided ID parameter.
// If the book is not found, it responds with a 404 status and an appropriate message.
// For other errors, it responds with a 500 status and a generic error message.
// On success, it returns the book data with a 200 status.
// The function also logs user context information for debugging purposes.
func GetBook(c *gin.Context) {
	var book api.Book

	if err := api.DB.First(&book, c.Param("id")).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			api.ResponseJSON(c, http.StatusNotFound, "Book not found", nil)
		} else {
			// Log the actual error but return generic message to user
			api.ResponseJSON(c, http.StatusInternalServerError, "Internal Server Error", nil)
		}
		return
	}

	user, exists := c.Get("user")
	// Leaving this here to remember how to get user from context
	fmt.Println("User key exist in context", exists)
	fmt.Println("UserID in GetBook", user)
	api.ResponseJSON(c, http.StatusOK, "Book retrieved successfully", book)
}

// UpdateBook handles HTTP PUT requests to update an existing book record.
// It retrieves the book by ID from the database, binds the incoming JSON payload to the book model,
// and saves the updated book back to the database. Responds with appropriate status codes and messages
// for not found, invalid input, or internal errors.
func UpdateBook(c *gin.Context) {
	var book api.Book
	if err := api.DB.First(&book, c.Param("id")).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			api.ResponseJSON(c, http.StatusNotFound, "Book not found", nil)
		} else {
			// Log the actual error but return generic message to user
			api.ResponseJSON(c, http.StatusInternalServerError, "Internal Server Error", nil)
		}
		return
	}

	// bind the request body
	if err := c.ShouldBindJSON(&book); err != nil {
		api.ResponseJSON(c, http.StatusBadRequest, "Invalid input", nil)
		return
	}

	api.DB.Save(&book)
	api.ResponseJSON(c, http.StatusOK, "Book updated successfully", book)
}

// DeleteBook handles the HTTP DELETE request to remove a book by its ID.
// It attempts to delete the book from the database using the provided ID parameter.
// If the book is not found or an error occurs during deletion, it responds with a 404 status and an error message.
// On successful deletion, it responds with a 200 status and a success message.
func DeleteBook(c *gin.Context) {
	var book api.Book
	if err := api.DB.Delete(&book, c.Param("id")).Error; err != nil {
		api.ResponseJSON(c, http.StatusNotFound, "Book not found", nil)
		return
	}
	api.ResponseJSON(c, http.StatusOK, "Book deleted successfully", nil)
}
