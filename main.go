// @title Go Books API
// @version 1.0
// @description This is a simple books API using Chi and Redis
// @host localhost:3000
// @BasePath /

// @title Go Books API
// @version 1.0
// @description This is a simple books API using Chi and Redis
// @host localhost:3000
// @BasePath /

package main

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/httplog/v2"
	httpSwagger "github.com/swaggo/http-swagger"
	_ "github.com/trieulh-ict/go-books-api/docs"
	"github.com/trieulh-ict/go-books-api/handlers"
	"github.com/trieulh-ict/go-books-api/logger"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	r := chi.NewRouter()

	// Add logging middleware
	log := logger.NewLogger("go-books-api")
	r.Use(httplog.RequestLogger(log))

	// Routes
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	r.Get("/swagger/*", httpSwagger.WrapHandler)
	r.Get("/metrics", promhttp.Handler().ServeHTTP)

	r.Route("/books", func(r chi.Router) {
		r.Get("/", handlers.GetBooks)
		r.Get("/{id}", handlers.GetBookById)
		r.Post("/", handlers.CreateBook)
		r.Put("/{id}", handlers.UpdateBook)
		r.Delete("/{id}", handlers.DeleteBook)
	})
	//

	fmt.Println("Starting server on port 3000")
	http.ListenAndServe(":3000", r)
}
