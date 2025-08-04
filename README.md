# Go Books API

This is a simple books API built with Go, Chi, and Redis.

## Features

*   **RESTful API:** Provides endpoints for CRUD operations on books.
*   **Chi Router:** Uses the lightweight and fast Chi router for handling HTTP requests.
*   **Redis Integration:** Caches book data in Redis for faster access.
*   **Swagger Documentation:** Includes Swagger UI for API documentation and testing.
*   **Logging:** Uses `httplog` for request logging.
*   **Prometheus Metrics:** Exposes a `/metrics` endpoint for Prometheus to scrape.

## API Endpoints

*   `GET /health`: Health check endpoint.
*   `GET /swagger/*`: Swagger UI for API documentation.
*   `GET /metrics`: Prometheus metrics endpoint.
*   `GET /books`: Get all books.
*   `GET /books/{id}`: Get a book by its ID.
*   `POST /books`: Create a new book.
*   `PUT /books/{id}`: Update a book.
*   `DELETE /books/{id}`: Delete a book.

## How to Run

1.  **Prerequisites:**
    *   Go (version 1.18 or higher)
    *   Redis

2.  **Clone the repository:**
    ```bash
    git clone https://github.com/trieulh-ict/go-books-api.git
    ```

3.  **Install dependencies:**
    ```bash
    go mod tidy
    ```

4.  **Run the application:**
    ```bash
    go run main.go
    ```

The server will start on port 3000.
