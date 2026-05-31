package domain

import "github.com/google/uuid"

// ─────────────────────────────────────────────
// USER REPOSITORY
// ─────────────────────────────────────────────

type UserRepository interface {
	Create(user *User) error
	FindByID(id uuid.UUID) (*User, error)
	FindByEmail(email string) (*User, error)
	FindAll() ([]User, error)
	Update(user *User) error
	Delete(id uuid.UUID) error
}

// ─────────────────────────────────────────────
// ROLE REPOSITORY
// ─────────────────────────────────────────────

type RoleRepository interface {
	Create(role *Role) error
	FindByID(id uuid.UUID) (*Role, error)
	FindByName(name string) (*Role, error)
	FindAll() ([]Role, error)
	Update(role *Role) error
	Delete(id uuid.UUID) error
	AssignPermissions(roleID uuid.UUID, permissionIDs []uuid.UUID) error
	AssignMenus(roleID uuid.UUID, menuIDs []uuid.UUID) error
}

// ─────────────────────────────────────────────
// PERMISSION REPOSITORY
// ─────────────────────────────────────────────

type PermissionRepository interface {
	Create(permission *Permission) error
	FindByID(id uuid.UUID) (*Permission, error)
	FindAll() ([]Permission, error)
	Delete(id uuid.UUID) error
}

// ─────────────────────────────────────────────
// MENU REPOSITORY
// ─────────────────────────────────────────────

type MenuRepository interface {
	Create(menu *Menu) error
	FindByID(id uuid.UUID) (*Menu, error)
	FindAll() ([]Menu, error)
	FindByRoleID(roleID uuid.UUID) ([]Menu, error)
	Update(menu *Menu) error
	Delete(id uuid.UUID) error
}

// ─────────────────────────────────────────────
// CATEGORY REPOSITORY
// ─────────────────────────────────────────────

type CategoryRepository interface {
	Create(category *Category) error
	FindByID(id uuid.UUID) (*Category, error)
	FindAll() ([]Category, error)
	Update(category *Category) error
	Delete(id uuid.UUID) error
}
