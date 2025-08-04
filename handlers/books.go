package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/trieulh-ict/go-books-api/models"
	redisClient "github.com/trieulh-ict/go-books-api/redis"
	"github.com/trieulh-ict/go-books-api/utils"
)

var rdb = redisClient.NewClient()
var ctx = redisClient.Ctx



// GetBooks godoc
// @Summary Get all books
// @Description Get all books
// @Tags books
// @Accept  json
// @Produce  json
// @Success 200 {array} models.Book
// @Router /books [get]
func GetBooks(w http.ResponseWriter, r *http.Request) {
	keys, err := rdb.Keys(ctx, "*").Result()
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	var bookList []models.Book
	for _, key := range keys {
		val, err := rdb.Get(ctx, key).Result()
		if err == nil {
			var book models.Book
			json.Unmarshal([]byte(val), &book)
			bookList = append(bookList, book)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(bookList)
}

// GetBookById godoc
// @Summary Get a book by ID
// @Description Get a book by ID
// @Tags books
// @Accept  json
// @Produce  json
// @Param id path string true "Book ID"
// @Success 200 {object} models.Book
// @Failure 404 {object} ErrorResponse "Book not found"
// @Router /books/{id} [get]
func GetBookById(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	val, err := rdb.Get(ctx, id).Result()
	if err == redis.Nil {
		utils.WriteError(w, http.StatusNotFound, "Book not found")
		return
	} else if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	var book models.Book
	json.Unmarshal([]byte(val), &book)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(book)
}

// CreateBook godoc
// @Summary Create a new book
// @Description Create a new book
// @Tags books
// @Accept  json
// @Produce  json
// @Param book body models.Book true "Book object"
// @Success 201 {object} models.Book
// @Failure 400 {object} ErrorResponse "Invalid input"
// @Failure 500 {object} ErrorResponse "Error encoding JSON"
// @Failure 500 {object} ErrorResponse "failed to store in Redis"
// @Router /books [post]
func CreateBook(w http.ResponseWriter, r *http.Request) {
	var book models.Book

	err := json.NewDecoder(r.Body).Decode(&book)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid input")
		return
	}

	book.ID = uuid.New().String()

	jsonData, err := json.Marshal(book)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Error encoding JSON")
		return
	}

	err = rdb.Set(ctx, book.ID, jsonData, 0).Err()
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "failed to store in Redis")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(book)
}

// UpdateBook godoc
// @Summary Update a book
// @Description Update a book
// @Tags books
// @Accept  json
// @Produce  json
// @Param id path string true "Book ID"
// @Param book body models.Book true "Book object"
// @Success 200 {object} models.Book
// @Failure 400 {object} ErrorResponse "Invalid input"
// @Failure 404 {object} ErrorResponse "Book Not Found"
// @Failure 500 {object} ErrorResponse "Error encoding JSON"
// @Failure 500 {object} ErrorResponse "Failed to update in Redis"
// @Router /books/{id} [put]
func UpdateBook(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	// Check if book exists
	_, err := rdb.Get(ctx, id).Result()
	if err == redis.Nil {
		utils.WriteError(w, http.StatusNotFound, "Book Not Found")
		return
	} else if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to read from Redis")
		return
	}

	var updated models.Book
	if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid input")
		return
	}

	// Keep original ID
	updated.ID = id

	data, err := json.Marshal(updated)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Error encoding JSON")
		return
	}

	if err := rdb.Set(ctx, id, data, 0).Err(); err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to update in Redis")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updated)
}

// DeleteBook godoc
// @Summary Delete a book
// @Description Delete a book
// @Tags books
// @Accept  json
// @Produce  json
// @Param id path string true "Book ID"
// @Success 204 {string} string ""
// @Failure 404 {object} ErrorResponse "Book Not Found"
// @Failure 500 {object} ErrorResponse "Failed to delete book"
// @Router /books/{id} [delete]
func DeleteBook(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	_, err := rdb.Get(ctx, id).Result()
	if err == redis.Nil {
		utils.WriteError(w, http.StatusNotFound, "Book Not Found")
		return
	} else if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to read from Redis")
		return
	}

	if err := rdb.Del(ctx, id).Err(); err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to delete book")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
