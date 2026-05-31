package service

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"github.com/yourorg/go-rbac-api/internal/domain"
	"github.com/yourorg/go-rbac-api/internal/repository"
)

type CategoryService struct {
	repo *repository.CategoryRepository
}

func NewCategoryService(repo *repository.CategoryRepository) *CategoryService {
	return &CategoryService{repo: repo}
}

func (s *CategoryService) Create(req domain.CreateCategoryRequest) (*domain.Category, error) {
	category := &domain.Category{
		Name:        req.Name,
		Description: req.Description,
		Image:       req.Image,
	}

	if err := s.repo.Create(category); err != nil {
		return nil, errors.New("failed to create category")
	}

	return category, nil
}

func (s *CategoryService) GetByID(id uuid.UUID) (*domain.Category, error) {
	return s.repo.GetByID(id)
}

func (s *CategoryService) GetAll(search string, page, limit int) ([]domain.Category, int64, error) {
	offset := (page - 1) * limit
	return s.repo.GetAll(search, limit, offset)
}

func (s *CategoryService) Update(id uuid.UUID, req domain.UpdateCategoryRequest) (*domain.Category, error) {
	category, err := s.repo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("category not found")
		}
		return nil, errors.New("failed to load category")
	}

	if req.Name != nil {
		category.Name = *req.Name
	}
	if req.Description != nil {
		category.Description = *req.Description
	}
	if req.Image != nil {
		category.Image = req.Image
	}

	if err := s.repo.Update(category); err != nil {
		return nil, errors.New("failed to update category")
	}

	return category, nil
}

func (s *CategoryService) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}
