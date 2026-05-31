package service

import (
	"errors"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"github.com/yourorg/go-rbac-api/internal/domain"
	"github.com/yourorg/go-rbac-api/internal/repository"
)

type RoleService struct {
	roleRepo       *repository.RoleRepository
	permissionRepo *repository.PermissionRepository
	menuRepo       *repository.MenuRepository
}

func NewRoleService(
	roleRepo *repository.RoleRepository,
	permissionRepo *repository.PermissionRepository,
	menuRepo *repository.MenuRepository,
) *RoleService {
	return &RoleService{
		roleRepo:       roleRepo,
		permissionRepo: permissionRepo,
		menuRepo:       menuRepo,
	}
}

func (s *RoleService) Create(req domain.CreateRoleRequest) (*domain.Role, error) {
	role := &domain.Role{
		Name:        strings.TrimSpace(req.Name),
		Description: req.Description,
	}

	if len(req.PermissionIDs) > 0 {
		permissionIDs := make([]uuid.UUID, 0, len(req.PermissionIDs))
		for _, rawID := range req.PermissionIDs {
			permissionID, err := uuid.Parse(rawID)
			if err != nil {
				return nil, errors.New("invalid permission_id")
			}
			permissionIDs = append(permissionIDs, permissionID)
		}

		permissions, err := s.permissionRepo.GetByIDs(permissionIDs)
		if err != nil {
			return nil, errors.New("failed to validate permissions")
		}
		if len(permissions) != len(permissionIDs) {
			return nil, errors.New("one or more permission_ids not found")
		}
		role.Permissions = permissions
	}

	if len(req.MenuIDs) > 0 {
		menuIDs := make([]uuid.UUID, 0, len(req.MenuIDs))
		for _, rawID := range req.MenuIDs {
			menuID, err := uuid.Parse(rawID)
			if err != nil {
				return nil, errors.New("invalid menu_id")
			}
			menuIDs = append(menuIDs, menuID)
		}

		menus, err := s.menuRepo.GetByIDs(menuIDs)
		if err != nil {
			return nil, errors.New("failed to validate menus")
		}
		if len(menus) != len(menuIDs) {
			return nil, errors.New("one or more menu_ids not found")
		}
		role.Menus = menus
	}

	if err := s.roleRepo.Create(role); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") {
			return nil, errors.New("role name already exists")
		}
		return nil, errors.New("failed to create role")
	}

	return role, nil
}

func (s *RoleService) GetByID(id uuid.UUID) (*domain.Role, error) {
	return s.roleRepo.GetByID(id)
}

func (s *RoleService) GetAll(search string, page, limit int) ([]domain.Role, int64, error) {
	offset := (page - 1) * limit
	return s.roleRepo.GetAll(search, limit, offset)
}

func (s *RoleService) Update(id uuid.UUID, req domain.UpdateRoleRequest) (*domain.Role, error) {
	role, err := s.roleRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("role not found")
		}
		return nil, errors.New("failed to load role")
	}

	if req.Name != nil {
		newName := strings.TrimSpace(*req.Name)
		if newName != "" && !strings.EqualFold(newName, role.Name) {
			existing, err := s.roleRepo.GetByName(newName)
			if err == nil && existing != nil {
				return nil, errors.New("role name already exists")
			} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.New("failed to validate role name")
			}
			role.Name = newName
		}
	}

	if req.Description != nil {
		role.Description = *req.Description
	}

	if err := s.roleRepo.Update(role); err != nil {
		return nil, errors.New("failed to update role")
	}

	return role, nil
}

func (s *RoleService) Delete(id uuid.UUID) error {
	return s.roleRepo.Delete(id)
}

func (s *RoleService) AssignPermissions(id uuid.UUID, permissionIDs []string) error {
	ids := make([]uuid.UUID, 0, len(permissionIDs))
	for _, rawID := range permissionIDs {
		permissionID, err := uuid.Parse(rawID)
		if err != nil {
			return errors.New("invalid permission_id")
		}
		ids = append(ids, permissionID)
	}

	permissions, err := s.permissionRepo.GetByIDs(ids)
	if err != nil {
		return errors.New("failed to validate permissions")
	}
	if len(permissions) != len(ids) {
		return errors.New("one or more permission_ids not found")
	}

	return s.roleRepo.AssignPermissions(id, permissions)
}

func (s *RoleService) AssignMenus(id uuid.UUID, menuIDs []string) error {
	ids := make([]uuid.UUID, 0, len(menuIDs))
	for _, rawID := range menuIDs {
		menuID, err := uuid.Parse(rawID)
		if err != nil {
			return errors.New("invalid menu_id")
		}
		ids = append(ids, menuID)
	}

	menus, err := s.menuRepo.GetByIDs(ids)
	if err != nil {
		return errors.New("failed to validate menus")
	}
	if len(menus) != len(ids) {
		return errors.New("one or more menu_ids not found")
	}

	return s.roleRepo.AssignMenus(id, menus)
}
