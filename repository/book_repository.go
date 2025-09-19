package repository

import (
	"books-api/models"
	"context"

	"github.com/jackc/pgx/v5"
)

type BookRepository struct {
	DB *pgx.Conn
}

func NewBookRepository(db *pgx.Conn) *BookRepository {
	return &BookRepository{DB: db}
}

func (r *BookRepository) GetAll(ctx context.Context) ([]models.Book, error) {
	rows, err := r.DB.Query(ctx, "SELECT id, title, author, description, year FROM books")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var books []models.Book
	for rows.Next() {
		var b models.Book
		if err := rows.Scan(&b.ID, &b.Title, &b.Author, &b.Description, &b.Year); err != nil {
			return nil, err
		}
		books = append(books, b)
	}
	return books, nil
}

func (r *BookRepository) GetByID(ctx context.Context, id int) (*models.Book, error) {
	var b models.Book
	err := r.DB.QueryRow(ctx, "SELECT id, title, author, description, year FROM books WHERE id=$1", id).
		Scan(&b.ID, &b.Title, &b.Author, &b.Description, &b.Year)
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *BookRepository) Create(ctx context.Context, b *models.Book) error {
	return r.DB.QueryRow(ctx,
		"INSERT INTO books (title, author, description, year) VALUES ($1, $2, $3, $4) RETURNING id",
		b.Title, b.Author, b.Description, b.Year).Scan(&b.ID)
}

func (r *BookRepository) Update(ctx context.Context, b *models.Book) error {
	_, err := r.DB.Exec(ctx,
		"UPDATE books SET title=$1, author=$2, description=$3, year=$4 WHERE id=$5",
		b.Title, b.Author, b.Description, b.Year, b.ID)
	return err
}

func (r *BookRepository) Delete(ctx context.Context, id int) error {
	_, err := r.DB.Exec(ctx, "DELETE FROM books WHERE id=$1", id)
	return err
}
