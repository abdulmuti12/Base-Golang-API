package repository

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
	"github.com/yourorg/go-rbac-api/internal/domain"
)

type RoleRepository struct {
	db *gorm.DB
}

func NewRoleRepository(db *gorm.DB) *RoleRepository {
	return &RoleRepository{db: db}
}

func (r *RoleRepository) Create(role *domain.Role) error {
	return r.db.Create(role).Error
}

func (r *RoleRepository) GetByID(id uuid.UUID) (*domain.Role, error) {
	var role domain.Role
	err := r.db.Preload("Permissions").Preload("Menus").First(&role, "id = ?", id).Error
	return &role, err
}

func (r *RoleRepository) GetAll(search string, limit, offset int) ([]domain.Role, int64, error) {
	var roles []domain.Role
	var total int64

	query := r.db.Model(&domain.Role{})
	if search != "" {
		like := "%" + search + "%"
		query = query.Where("name LIKE ? OR description LIKE ?", like, like)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&roles).Error
	return roles, total, err
}

func (r *RoleRepository) Update(role *domain.Role) error {
	return r.db.Save(role).Error
}

func (r *RoleRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&domain.Role{}, "id = ?", id).Error
}

func (r *RoleRepository) GetByName(name string) (*domain.Role, error) {
	var role domain.Role
	err := r.db.First(&role, "name = ?", name).Error
	return &role, err
}

func (r *RoleRepository) AssignPermissions(roleID uuid.UUID, permissions []domain.Permission) error {
	var role domain.Role
	if err := r.db.First(&role, "id = ?", roleID).Error; err != nil {
		return err
	}
	return r.db.Model(&role).Association("Permissions").Replace(permissions)
}

func (r *RoleRepository) AssignMenus(roleID uuid.UUID, menus []domain.Menu) error {
	var role domain.Role
	if err := r.db.First(&role, "id = ?", roleID).Error; err != nil {
		return err
	}
	return r.db.Model(&role).Association("Menus").Replace(menus)
}
