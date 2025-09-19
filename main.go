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

	fmt.Println("Server running at :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
