package database

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/yourorg/go-rbac-api/internal/domain"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Connect opens a connection to MySQL.
// DATABASE_URL format: user:password@tcp(host:port)/database?charset=utf8mb4&parseTime=True&loc=Local
// Example: root:password@tcp(localhost:3306)/go_rbac_api?charset=utf8mb4&parseTime=True&loc=Local
// Alternatively, set DB_HOST, DB_PORT, DB_DATABASE, DB_USERNAME, DB_PASSWORD
func Connect() (*gorm.DB, error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		// Build DSN from individual env vars
		host := os.Getenv("DB_HOST")
		if host == "" {
			host = "127.0.0.1"
		}
		port := os.Getenv("DB_PORT")
		if port == "" {
			port = "3306"
		}
		database := os.Getenv("DB_DATABASE")
		if database == "" {
			database = "go_rbac_api"
		}
		username := os.Getenv("DB_USERNAME")
		if username == "" {
			username = "root"
		}
		password := os.Getenv("DB_PASSWORD")
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local", username, password, host, port, database)
	}

	logLevel := logger.Silent
	if os.Getenv("APP_ENV") == "development" {
		logLevel = logger.Info
	}

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get sql db instance: %w", err)
	}

	maxOpen := getEnvInt("DB_MAX_OPEN_CONNS", 25)
	maxIdle := getEnvInt("DB_MAX_IDLE_CONNS", 10)
	connMaxLifetimeMinutes := getEnvInt("DB_CONN_MAX_LIFETIME_MINUTES", 30)
	connMaxIdleMinutes := getEnvInt("DB_CONN_MAX_IDLE_MINUTES", 10)

	sqlDB.SetMaxOpenConns(maxOpen)
	sqlDB.SetMaxIdleConns(maxIdle)
	sqlDB.SetConnMaxLifetime(time.Duration(connMaxLifetimeMinutes) * time.Minute)
	sqlDB.SetConnMaxIdleTime(time.Duration(connMaxIdleMinutes) * time.Minute)

	log.Println("[DB] Connected to MySQL")
	return db, nil
}

// Migrate runs GORM's AutoMigrate for all domain models.
func Migrate(db *gorm.DB) error {
	log.Println("[DB] Running auto-migrations...")

	err := db.AutoMigrate(
		&domain.Role{},
		&domain.Permission{},
		&domain.Menu{},
		&domain.Category{},
		&domain.User{},
	)
	if err != nil {
		return fmt.Errorf("auto-migration failed: %w", err)
	}

	log.Println("[DB] Auto-migrations completed successfully")
	return nil
}

// SeedDefaults inserts default data if not exists (idempotent).
func SeedDefaults(db *gorm.DB) error {
	log.Println("[DB] Running seeders...")

	// ── 1. Roles ──────────────────────────────────────────────────────────
	kingRole := &domain.Role{Name: "king", Description: "Full system access — root level"}
	adminRole := &domain.Role{Name: "admin", Description: "Full system access"}
	userRole := &domain.Role{Name: "user", Description: "Read-only access"}

	for _, r := range []*domain.Role{kingRole, adminRole, userRole} {
		if err := db.FirstOrCreate(r, domain.Role{Name: r.Name}).Error; err != nil {
			return fmt.Errorf("seed role %q: %w", r.Name, err)
		}
	}

	// ── 2. Permissions ────────────────────────────────────────────────────
	perms := []domain.Permission{
		{Name: "user:create", Description: "Create new users"},
		{Name: "user:read", Description: "View user list and details"},
		{Name: "user:update", Description: "Update user information"},
		{Name: "user:delete", Description: "Delete users"},
		{Name: "role:manage", Description: "Manage roles and permissions"},
		{Name: "menu:manage", Description: "Manage navigation menus"},
		{Name: "category:manage", Description: "Manage categories"},
	}
	for i := range perms {
		if err := db.FirstOrCreate(&perms[i], domain.Permission{Name: perms[i].Name}).Error; err != nil {
			return fmt.Errorf("seed permission %q: %w", perms[i].Name, err)
		}
	}

	// ── 3. Assign permissions ─────────────────────────────────────────────
	// king gets ALL permissions
	if err := db.Model(kingRole).Association("Permissions").Replace(perms); err != nil {
		return fmt.Errorf("assign permissions to king: %w", err)
	}
	// admin gets ALL permissions (same as king)
	if err := db.Model(adminRole).Association("Permissions").Replace(perms); err != nil {
		return fmt.Errorf("assign permissions to admin: %w", err)
	}
	// user role gets read-only
	if err := db.Model(userRole).Association("Permissions").Replace([]domain.Permission{perms[1]}); err != nil {
		return fmt.Errorf("assign permissions to user: %w", err)
	}

	// ── 4. Menus ──────────────────────────────────────────────────────────
	dashboardMenu := &domain.Menu{
		Name: "Dashboard", Path: "/dashboard", Icon: "home", Order: 1, IsActive: true,
	}
	userMgmtMenu := &domain.Menu{
		Name: "User Management", Path: "/users", Icon: "users", Order: 2, IsActive: true,
	}
	rolesMgmtMenu := &domain.Menu{
		Name: "Role Management", Path: "/roles", Icon: "shield", Order: 3, IsActive: true,
	}
	categoryMgmtMenu := &domain.Menu{
		Name: "Category Management", Path: "/categories", Icon: "folder", Order: 4, IsActive: true,
	}

	for _, m := range []*domain.Menu{dashboardMenu, userMgmtMenu, rolesMgmtMenu, categoryMgmtMenu} {
		if err := db.FirstOrCreate(m, domain.Menu{Path: m.Path}).Error; err != nil {
			return fmt.Errorf("seed menu %q: %w", m.Name, err)
		}
	}

	// king & admin get all menus; regular user gets Dashboard only.
	allMenus := []domain.Menu{*dashboardMenu, *userMgmtMenu, *rolesMgmtMenu, *categoryMgmtMenu}
	if err := db.Model(kingRole).Association("Menus").Replace(allMenus); err != nil {
		return fmt.Errorf("assign menus to king: %w", err)
	}
	if err := db.Model(adminRole).Association("Menus").Replace(allMenus); err != nil {
		return fmt.Errorf("assign menus to admin: %w", err)
	}
	if err := db.Model(userRole).Association("Menus").Replace([]domain.Menu{*dashboardMenu}); err != nil {
		return fmt.Errorf("assign menus to user: %w", err)
	}

	// ── 5. Default admin user ─────────────────────────────────────────────
	seeded := false
	var adminUser domain.User
	result := db.Where("email = ?", "admin@example.com").First(&adminUser)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		// Create new admin user with king role
		hashed, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
		if err != nil {
			return fmt.Errorf("hash admin password: %w", err)
		}
		newUser := &domain.User{
			Name:     "Super Admin",
			Email:    "admin@example.com",
			Password: string(hashed),
			RoleID:   kingRole.ID,
			IsActive: true,
		}
		if err := db.Create(newUser).Error; err != nil {
			return fmt.Errorf("seed admin user: %w", err)
		}
		log.Println("[DB] Admin user created: admin@example.com / admin123 (role: king)")
		seeded = true
	} else if result.Error != nil {
		return fmt.Errorf("check admin user: %w", result.Error)
	}

	if !seeded {
		// Assign king role to existing admin user
		adminUser.RoleID = kingRole.ID
		if err := db.Save(&adminUser).Error; err != nil {
			return fmt.Errorf("update admin role to king: %w", err)
		}
		log.Println("[DB] Admin user updated to king role: admin@example.com")
	}

	log.Println("[DB] Seeding completed")
	return nil
}

func getEnvInt(key string, fallback int) int {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}

	val, err := strconv.Atoi(raw)
	if err != nil || val <= 0 {
		return fallback
	}
	return val
}
