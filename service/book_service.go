package service

import (
	"books-api/models"
	"books-api/repository"
	"context"
)

type BookService struct {
	Repo *repository.BookRepository
}

func NewBookService(repo *repository.BookRepository) *BookService {
	return &BookService{Repo: repo}
}

func (s *BookService) GetAll(ctx context.Context) ([]models.Book, error) {
	return s.Repo.GetAll(ctx)
}

func (s *BookService) GetByID(ctx context.Context, id int) (*models.Book, error) {
	return s.Repo.GetByID(ctx, id)
}

func (s *BookService) Create(ctx context.Context, b *models.Book) error {
	return s.Repo.Create(ctx, b)
}

func (s *BookService) Update(ctx context.Context, b *models.Book) error {
	return s.Repo.Update(ctx, b)
}

func (s *BookService) Delete(ctx context.Context, id int) error {
	return s.Repo.Delete(ctx, id)
}
