package router

import (
	"github.com/gorilla/mux"

	"books-api/handler"
)

func NewRouter(bookHandler *handler.BookHandler) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc("/books", bookHandler.GetAll).Methods("GET")
	r.HandleFunc("/books/{id:[0-9]+}", bookHandler.GetByID).Methods("GET")
	r.HandleFunc("/books", bookHandler.Create).Methods("POST")
	r.HandleFunc("/books/{id:[0-9]+}", bookHandler.Update).Methods("PUT")
	r.HandleFunc("/books/{id:[0-9]+}", bookHandler.Delete).Methods("DELETE")
	return r
}
