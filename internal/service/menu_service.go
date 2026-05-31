package service

import (
	"errors"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"github.com/yourorg/go-rbac-api/internal/domain"
	"github.com/yourorg/go-rbac-api/internal/repository"
)

type MenuService struct {
	repo *repository.MenuRepository
}

func NewMenuService(repo *repository.MenuRepository) *MenuService {
	return &MenuService{repo: repo}
}

func (s *MenuService) Create(req domain.CreateMenuRequest) (*domain.Menu, error) {
	menu := &domain.Menu{
		Name:     strings.TrimSpace(req.Name),
		Path:     strings.TrimSpace(req.Path),
		Icon:     req.Icon,
		Order:    req.Order,
		IsActive: true,
	}

	if req.ParentID != nil && strings.TrimSpace(*req.ParentID) != "" {
		parentID, err := uuid.Parse(*req.ParentID)
		if err != nil {
			return nil, errors.New("invalid parent_id")
		}
		menu.ParentID = &parentID
	}

	if req.IsActive != nil {
		menu.IsActive = *req.IsActive
	}

	if err := s.repo.Create(menu); err != nil {
		return nil, errors.New("failed to create menu")
	}

	return menu, nil
}

func (s *MenuService) GetByID(id uuid.UUID) (*domain.Menu, error) {
	return s.repo.GetByID(id)
}

func (s *MenuService) GetAll(search string, page, limit int) ([]domain.Menu, int64, error) {
	offset := (page - 1) * limit
	return s.repo.GetAll(search, limit, offset)
}

func (s *MenuService) GetByRole(roleName string) ([]domain.Menu, error) {
	return s.repo.GetByRole(roleName)
}

func (s *MenuService) Update(id uuid.UUID, req domain.UpdateMenuRequest) (*domain.Menu, error) {
	menu, err := s.repo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("menu not found")
		}
		return nil, errors.New("failed to load menu")
	}

	if req.Name != nil {
		menu.Name = strings.TrimSpace(*req.Name)
	}
	if req.Path != nil {
		menu.Path = strings.TrimSpace(*req.Path)
	}
	if req.Icon != nil {
		menu.Icon = *req.Icon
	}
	if req.Order != nil {
		menu.Order = *req.Order
	}
	if req.ParentID != nil {
		if strings.TrimSpace(*req.ParentID) == "" {
			menu.ParentID = nil
		} else {
			parentID, err := uuid.Parse(*req.ParentID)
			if err != nil {
				return nil, errors.New("invalid parent_id")
			}
			menu.ParentID = &parentID
		}
	}
	if req.IsActive != nil {
		menu.IsActive = *req.IsActive
	}

	if err := s.repo.Update(menu); err != nil {
		return nil, errors.New("failed to update menu")
	}

	return menu, nil
}

func (s *MenuService) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}

func (s *MenuService) GetAllWithChildren(search string) ([]domain.Menu, error) {
	return s.repo.GetAllWithChildren(search)
}
