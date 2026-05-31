package domain

import "github.com/google/uuid"

// ─────────────────────────────────────────────
// JWT CLAIMS
// ─────────────────────────────────────────────

type JWTClaims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
}

// ─────────────────────────────────────────────
// AUTH DTOs
// ─────────────────────────────────────────────

type LoginRequest struct {
	Email    string `json:"email"    binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginResponse struct {
	Token string       `json:"token"`
	User  UserResponse `json:"user"`
}

type RegisterRequest struct {
	Name     string `json:"name"     binding:"required"`
	Email    string `json:"email"    binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	RoleID   string `json:"role_id"  binding:"required,uuid"`
}

// ─────────────────────────────────────────────
// USER DTOs
// ─────────────────────────────────────────────

type UserResponse struct {
	ID       uuid.UUID    `json:"id"`
	Name     string       `json:"name"`
	Email    string       `json:"email"`
	Role     RoleResponse `json:"role"`
	IsActive bool         `json:"is_active"`
}

type UpdateUserRequest struct {
	Name     string `json:"name"`
	IsActive *bool  `json:"is_active"`
}

// ─────────────────────────────────────────────
// ROLE DTOs
// ─────────────────────────────────────────────

type RoleResponse struct {
	ID          uuid.UUID       `json:"id"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Permissions []Permission    `json:"permissions,omitempty"`
	Menus       []Menu          `json:"menus,omitempty"`
}

type CreateRoleRequest struct {
	Name          string   `json:"name"           binding:"required"`
	Description   string   `json:"description"`
	PermissionIDs []string `json:"permission_ids"`
	MenuIDs       []string `json:"menu_ids"`
}

type UpdateRoleRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
}

type AssignPermissionsRequest struct {
	PermissionIDs []string `json:"permission_ids" binding:"required"`
}

type AssignMenusRequest struct {
	MenuIDs []string `json:"menu_ids" binding:"required"`
}

// ─────────────────────────────────────────────
// MENU DTOs
// ─────────────────────────────────────────────

type CreateMenuRequest struct {
	Name     string  `json:"name"      binding:"required"`
	Path     string  `json:"path"      binding:"required"`
	Icon     string  `json:"icon"`
	Order    int     `json:"order"`
	ParentID *string `json:"parent_id"`
	IsActive *bool   `json:"is_active"`
}

type UpdateMenuRequest struct {
	Name     *string `json:"name"`
	Path     *string `json:"path"`
	Icon     *string `json:"icon"`
	Order    *int    `json:"order"`
	ParentID *string `json:"parent_id"`
	IsActive *bool   `json:"is_active"`
}

// ─────────────────────────────────────────────
// PERMISSION DTOs
// ─────────────────────────────────────────────

type CreatePermissionRequest struct {
	Name        string `json:"name"        binding:"required"`
	Description string `json:"description"`
}

type UpdatePermissionRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
}

// ─────────────────────────────────────────────
// CATEGORY DTOs
// ─────────────────────────────────────────────

type CreateCategoryRequest struct {
	Name        string  `json:"name"        binding:"required,max=50"`
	Description string  `json:"description" binding:"max=50"`
	Image       *string `json:"image"`
}

type UpdateCategoryRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	Image       *string `json:"image"`
}
