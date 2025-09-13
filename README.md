# Go Book API

A simple RESTful API for managing books and user authentication, built with Go. This project demonstrates basic CRUD operations, JWT-based authentication, and middleware usage in Go.

## Features
- User registration and login with password hashing
- JWT token generation and authentication middleware
- CRUD operations for books (create, read, update, delete)
- Modular code structure for handlers, models, and utilities
- Basic unit tests

## Project Structure
```
go.mod, go.sum         # Go modules
api/                   # API logic
  handlers.go          # Main HTTP handlers
  middleware.go        # Auth & other middleware
  models.go            # Data models
  handlers/            # Sub-handlers
    auth_handler.go    # Auth endpoints
    book_handler.go    # Book endpoints
auth/                  # Auth utilities
  password_util.go     # Password hashing/checking
  token_generator.go   # JWT token generation
cmd/
  main.go              # Entry point

# Tests
/tests/main_test.go    # Basic tests
```

## Getting Started
1. **Clone the repository**
   ```sh
   git clone <repo-url>
   cd go_book_api
   ```
2. **Install dependencies**
   ```sh
   go mod tidy
   ```
3. **Create a `.env` file** in the project root with the following content:
   ```env
   SECRET_KEY=your_secret_key_here
   DB_URL=your_database_url_here
   ```
   - Replace `your_secret_key_here` with a secure random string.
   - Replace `your_database_url_here` with your database connection string.

4. **Run the API server**
   ```sh
   go run cmd/main.go
   ```
5. **Run tests**
   ```sh
   go test ./...
   ```

## API Endpoints
- `POST /register` — Register a new user
- `POST /login` — Login and receive JWT token
- `GET /books` — List all books
- `POST /books` — Add a new book
- `PUT /books/{id}` — Update a book
- `DELETE /books/{id}` — Delete a book

## Environment
- Go 1.20+
- No external database (in-memory or file-based storage)

## License
MIT
