// Package domain contains all core business entities (models).
package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ─────────────────────────────────────────────
// USER
// ─────────────────────────────────────────────

type User struct {
	ID        uuid.UUID      `gorm:"type:char(36);primaryKey" json:"id"`
	Name      string         `gorm:"not null;index"           json:"name"`
	Email     string         `gorm:"uniqueIndex;not null"     json:"email"`
	Password  string         `gorm:"not null"                 json:"-"`
	RoleID    uuid.UUID      `gorm:"type:char(36);not null;index" json:"role_id"`
	Role      Role           `gorm:"foreignKey:RoleID"        json:"role,omitempty"`
	IsActive  bool           `gorm:"default:true"             json:"is_active"`
	CreatedAt time.Time      `                                json:"created_at"`
	UpdatedAt time.Time      `                                json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index"                    json:"-"`
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}

// ─────────────────────────────────────────────
// ROLE
// ─────────────────────────────────────────────

type Role struct {
	ID          uuid.UUID    `gorm:"type:char(36);primaryKey" json:"id"`
	Name        string       `gorm:"uniqueIndex;not null"     json:"name"`
	Description string       `                                json:"description"`
	Permissions []Permission `gorm:"many2many:role_permissions;" json:"permissions,omitempty"`
	Menus       []Menu       `gorm:"many2many:role_menus;"       json:"menus,omitempty"`
	CreatedAt   time.Time    `                                   json:"created_at"`
	UpdatedAt   time.Time    `                                   json:"updated_at"`
}

func (r *Role) BeforeCreate(tx *gorm.DB) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	return nil
}

// ─────────────────────────────────────────────
// PERMISSION
// ─────────────────────────────────────────────

type Permission struct {
	ID          uuid.UUID `gorm:"type:char(36);primaryKey" json:"id"`
	Name        string    `gorm:"uniqueIndex;not null"     json:"name"`
	Description string    `                                json:"description"`
	CreatedAt   time.Time `                                json:"created_at"`
	UpdatedAt   time.Time `                                json:"updated_at"`
}

func (p *Permission) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

// ─────────────────────────────────────────────
// MENU
// ─────────────────────────────────────────────

type Menu struct {
	ID        uuid.UUID  `gorm:"type:char(36);primaryKey"          json:"id"`
	Name      string     `gorm:"not null"                          json:"name"`
	Path      string     `gorm:"not null"                          json:"path"`
	Icon      string     `                                         json:"icon"`
	Order     int        `gorm:"default:0"                         json:"order"`
	ParentID  *uuid.UUID `gorm:"type:char(36)"                     json:"parent_id"`
	Children  []Menu     `gorm:"foreignKey:ParentID"               json:"children,omitempty"`
	IsActive  bool       `gorm:"default:true"                      json:"is_active"`
	CreatedAt time.Time  `                                         json:"created_at"`
	UpdatedAt time.Time  `                                         json:"updated_at"`
}

func (m *Menu) BeforeCreate(tx *gorm.DB) error {
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	return nil
}

// ─────────────────────────────────────────────
// CATEGORY
// ─────────────────────────────────────────────

type Category struct {
	ID          uuid.UUID `gorm:"type:char(36);primaryKey" json:"id"`
	Name        string    `gorm:"type:varchar(50);not null" json:"name"`
	Description string    `gorm:"type:text"                 json:"description"`
	Image       *string   `gorm:"type:text"                 json:"image,omitempty"`
	CreatedAt   time.Time `                                 json:"created_at"`
	UpdatedAt   time.Time `                                 json:"updated_at"`
}

func (c *Category) BeforeCreate(tx *gorm.DB) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return nil
}
