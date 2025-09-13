package handlers

import (
	"errors"
	"go_book_api/api"
	"go_book_api/auth"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type SignUpRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// CreateUser handles user registration requests.
// It expects a JSON payload containing name, email, and password.
// The function checks if a user with the provided email already exists.
// If the user exists, it returns a 409 Conflict response.
// If the email is not registered, it hashes the password with a pepper,
// creates a new user record in the database, and generates a JWT access token.
// On success, it returns the created user's details and access token with a 201 Created response.
// In case of errors (bad request, database issues, password hashing, or token generation),
// appropriate error responses are returned.
func CreateUser(c *gin.Context) {
	signUpReq := SignUpRequest{}
	if err := c.ShouldBindJSON(&signUpReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if user already exists with this email
	var existingUser api.User
	err := api.DB.Where("email = ?", signUpReq.Email).First(&existingUser).Error

	// If no error, user exists - return conflict
	if err == nil {
		api.ResponseJSON(c, http.StatusConflict, "User already registered", nil)
		return
	}

	// If error is not "record not found", it's a database error
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		api.ResponseJSON(c, http.StatusInternalServerError, "Database error occurred", nil)
		return
	}

	pepper := []byte(os.Getenv("SECRET_KEY"))
	hashedPassword, err := auth.HashPasswordWithPepper(signUpReq.Password, pepper, bcrypt.DefaultCost)
	if err != nil {
		api.ResponseJSON(c, http.StatusInternalServerError, "Password hashing failed", nil)
		return
	}

	newUser := api.User{
		Name:         signUpReq.Name,
		Email:        signUpReq.Email,
		PasswordHash: hashedPassword,
	}
	// Save user to database with proper error handling
	if err := api.DB.Create(&newUser).Error; err != nil {
		api.ResponseJSON(c, http.StatusInternalServerError, "Failed to create user", nil)
		return
	}
	// Generate JWT access token for the new user
	accessToken, err := auth.GenerateJWT(newUser.ID)
	if err != nil {
		// User was created but token generation failed
		api.ResponseJSON(c, http.StatusInternalServerError, "User created but token generation failed", nil)
		return
	}
	api.ResponseJSON(c, http.StatusCreated, "User created successfully", gin.H{
		"user": gin.H{
			"id":    newUser.ID,
			"name":  newUser.Name,
			"email": newUser.Email,
		},
		"access_token": accessToken,
	})
}

// UserLogin handles user authentication by validating login credentials.
// It expects a JSON payload containing the user's email and password.
// If the credentials are valid, it generates a JWT token and returns it along with basic user information.
// On failure, it returns appropriate error messages without revealing sensitive details to prevent enumeration attacks.
// Responses are sent in JSON format with relevant HTTP status codes.
func UserLogin(c *gin.Context) {
	var loginRequest LoginRequest
	if err := c.ShouldBindJSON(&loginRequest); err != nil {
		api.ResponseJSON(c, http.StatusBadRequest, "Invalid request payload", nil)
		return
	}

	var user api.User
	if err := api.DB.Where("email = ?", loginRequest.Email).First(&user).Error; err != nil {
		// If user not found or database error, return generic auth error, leve as generic e
		// error to prevent email enumeration attacks
		if errors.Is(err, gorm.ErrRecordNotFound) {
			api.ResponseJSON(c, http.StatusUnauthorized, "Invalid email or password", nil)
		} else {
			// Log the actual error but return generic message to user
			api.ResponseJSON(c, http.StatusInternalServerError, "Authentication error", nil)
		}
		return
	}

	if !user.CheckPassword(loginRequest.Password) {
		api.ResponseJSON(c, http.StatusUnauthorized, "Invalid email or paseesword", nil)
		return
	}

	token, err := auth.GenerateJWT(user.ID)
	if err != nil {
		api.ResponseJSON(c, http.StatusInternalServerError, "Token generation failed", nil)
		return
	}

	// Return success response with token
	api.ResponseJSON(c, http.StatusOK, "Login successful", gin.H{
		"token": token,
		"user": gin.H{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
		},
	})
}
