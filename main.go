package main

import (
	"fmt"
	"log"
	"net/http"

	"books-api/config"
	"books-api/db"
	"books-api/handler"
	"books-api/repository"
	"books-api/router"
	"books-api/service"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	db.Connect(cfg)
	defer db.Close()

	bookRepo := repository.NewBookRepository(db.DB)
	bookService := service.NewBookService(bookRepo)
	bookHandler := handler.NewBookHandler(bookService)
	r := router.NewRouter(bookHandler)

	// Serve Swagger YAML
	r.PathPrefix("/docs/").Handler(http.StripPrefix("/docs/", http.FileServer(http.Dir("./docs"))))

	// Serve Swagger UI
	r.PathPrefix("/swagger-ui/").Handler(http.StripPrefix("/swagger-ui/", http.FileServer(http.Dir("./swagger-ui"))))

	// Optional: redirect /docs → Swagger UI
	r.HandleFunc("/docs", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/swagger-ui/index.html", http.StatusFound)
	})

	// Start server
	fmt.Println("Server running at :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
