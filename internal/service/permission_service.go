package service

import (
	"errors"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"github.com/yourorg/go-rbac-api/internal/domain"
	"github.com/yourorg/go-rbac-api/internal/repository"
)

type PermissionService struct {
	repo *repository.PermissionRepository
}

func NewPermissionService(repo *repository.PermissionRepository) *PermissionService {
	return &PermissionService{repo: repo}
}

func (s *PermissionService) Create(req domain.CreatePermissionRequest) (*domain.Permission, error) {
	permission := &domain.Permission{
		Name:        strings.TrimSpace(req.Name),
		Description: req.Description,
	}

	if err := s.repo.Create(permission); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") {
			return nil, errors.New("permission name already exists")
		}
		return nil, errors.New("failed to create permission")
	}

	return permission, nil
}

func (s *PermissionService) GetByID(id uuid.UUID) (*domain.Permission, error) {
	return s.repo.GetByID(id)
}

func (s *PermissionService) GetAll(search string, page, limit int) ([]domain.Permission, int64, error) {
	offset := (page - 1) * limit
	return s.repo.GetAll(search, limit, offset)
}

func (s *PermissionService) Update(id uuid.UUID, req domain.UpdatePermissionRequest) (*domain.Permission, error) {
	permission, err := s.repo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("permission not found")
		}
		return nil, errors.New("failed to load permission")
	}

	if req.Name != nil {
		newName := strings.TrimSpace(*req.Name)
		if newName != "" && !strings.EqualFold(newName, permission.Name) {
			existing, err := s.repo.GetByName(newName)
			if err == nil && existing != nil {
				return nil, errors.New("permission name already exists")
			} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.New("failed to validate permission name")
			}
			permission.Name = newName
		}
	}

	if req.Description != nil {
		permission.Description = *req.Description
	}

	if err := s.repo.Update(permission); err != nil {
		return nil, errors.New("failed to update permission")
	}

	return permission, nil
}

func (s *PermissionService) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}
