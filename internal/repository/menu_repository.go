package repository

import (
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"github.com/yourorg/go-rbac-api/internal/domain"
)

type MenuRepository struct {
	db *gorm.DB
}

func NewMenuRepository(db *gorm.DB) *MenuRepository {
	return &MenuRepository{db: db}
}

func (r *MenuRepository) Create(menu *domain.Menu) error {
	return r.db.Create(menu).Error
}

func (r *MenuRepository) GetByID(id uuid.UUID) (*domain.Menu, error) {
	var menu domain.Menu
	err := r.db.First(&menu, "id = ?", id).Error
	return &menu, err
}

func (r *MenuRepository) GetAll(search string, limit, offset int) ([]domain.Menu, int64, error) {
	var menus []domain.Menu
	var total int64

	query := r.db.Model(&domain.Menu{}).Where("parent_id IS NULL")
	if search != "" {
		like := "%" + search + "%"
		query = query.Where("name LIKE ? OR path LIKE ?", like, like)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.Order("`order` ASC").Limit(limit).Offset(offset).Find(&menus).Error
	return menus, total, err
}

func (r *MenuRepository) GetByRole(roleName string) ([]domain.Menu, error) {
	roleLower := strings.ToLower(strings.TrimSpace(roleName))
	if roleLower == "king" || roleLower == "admin" {
		// king & admin get ALL menus regardless of role_menus association
		var menus []domain.Menu
		err := r.db.Order("`order` ASC").Find(&menus).Error
		return menus, err
	}
	var role domain.Role
	if err := r.db.Preload("Menus").Where("name = ?", roleName).First(&role).Error; err != nil {
		return nil, err
	}
	return role.Menus, nil
}

func (r *MenuRepository) Update(menu *domain.Menu) error {
	return r.db.Save(menu).Error
}

func (r *MenuRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&domain.Menu{}, "id = ?", id).Error
}

func (r *MenuRepository) GetByIDs(ids []uuid.UUID) ([]domain.Menu, error) {
	var menus []domain.Menu
	err := r.db.Where("id IN ?", ids).Find(&menus).Error
	return menus, err
}

func (r *MenuRepository) GetAllWithChildren(search string) ([]domain.Menu, error) {
	var menus []domain.Menu
	query := r.db.Preload("Children").Where("parent_id IS NULL")

	if search != "" {
		like := "%" + search + "%"
		query = query.Where("name LIKE ? OR path LIKE ?", like, like)
	}

	err := query.Order("`order` ASC").Find(&menus).Error
	return menus, err
}
