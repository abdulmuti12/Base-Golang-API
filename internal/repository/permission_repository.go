package repository

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
	"github.com/yourorg/go-rbac-api/internal/domain"
)

type PermissionRepository struct {
	db *gorm.DB
}

func NewPermissionRepository(db *gorm.DB) *PermissionRepository {
	return &PermissionRepository{db: db}
}

func (r *PermissionRepository) Create(permission *domain.Permission) error {
	return r.db.Create(permission).Error
}

func (r *PermissionRepository) GetByID(id uuid.UUID) (*domain.Permission, error) {
	var permission domain.Permission
	err := r.db.First(&permission, "id = ?", id).Error
	return &permission, err
}

func (r *PermissionRepository) GetAll(search string, limit, offset int) ([]domain.Permission, int64, error) {
	var permissions []domain.Permission
	var total int64

	query := r.db.Model(&domain.Permission{})
	if search != "" {
		like := "%" + search + "%"
		query = query.Where("name LIKE ? OR description LIKE ?", like, like)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&permissions).Error
	return permissions, total, err
}

func (r *PermissionRepository) Update(permission *domain.Permission) error {
	return r.db.Save(permission).Error
}

func (r *PermissionRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&domain.Permission{}, "id = ?", id).Error
}

func (r *PermissionRepository) GetByName(name string) (*domain.Permission, error) {
	var permission domain.Permission
	err := r.db.First(&permission, "name = ?", name).Error
	return &permission, err
}

func (r *PermissionRepository) GetByIDs(ids []uuid.UUID) ([]domain.Permission, error) {
	var permissions []domain.Permission
	err := r.db.Where("id IN ?", ids).Find(&permissions).Error
	return permissions, err
}
