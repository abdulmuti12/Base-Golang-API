package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/yourorg/go-rbac-api/internal/handler"
	"github.com/yourorg/go-rbac-api/internal/repository"
	"github.com/yourorg/go-rbac-api/internal/service"
	"github.com/yourorg/go-rbac-api/pkg/database"
	"github.com/yourorg/go-rbac-api/pkg/jwt"
	"github.com/yourorg/go-rbac-api/pkg/response"
)

func main() {
	// Connect to database
	db, err := database.Connect()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Run migrations
	if err := database.Migrate(db); err != nil {
		log.Fatal("Failed to run migrations:", err)
	}

	// Seed default data
	if err := database.SeedDefaults(db); err != nil {
		log.Fatal("Failed to seed defaults:", err)
	}

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	roleRepo := repository.NewRoleRepository(db)
	permissionRepo := repository.NewPermissionRepository(db)
	menuRepo := repository.NewMenuRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)

	// Initialize services
	userService := service.NewUserService(userRepo, roleRepo)
	roleService := service.NewRoleService(roleRepo, permissionRepo, menuRepo)
	permissionService := service.NewPermissionService(permissionRepo)
	menuService := service.NewMenuService(menuRepo)
	categoryService := service.NewCategoryService(categoryRepo)

	// Initialize handlers
	authHandler := handler.NewAuthHandler(userService)
	userHandler := handler.NewUserHandler(userService)
	roleHandler := handler.NewRoleHandler(roleService)
	permissionHandler := handler.NewPermissionHandler(permissionService)
	menuHandler := handler.NewMenuHandler(menuService)
	categoryHandler := handler.NewCategoryHandler(categoryService)

	// Initialize Gin router
	r := gin.Default()

	// Middleware
	r.Use(corsMiddleware())

	// Health check
	r.GET("/health", func(c *gin.Context) {
		response.Success(c, "API is healthy", nil)
	})

	// Auth routes
	auth := r.Group("/api/v1/auth")
	{
		auth.POST("/login", authHandler.Login)
		auth.POST("/register", authHandler.Register)
		auth.GET("/me", authMiddleware(), authHandler.GetProfile)
	}

	// Protected routes
	protected := r.Group("/api/v1")
	protected.Use(authMiddleware())
	{
		protected.GET("/profile", authHandler.GetProfile)
		protected.GET("/menus", menuHandler.GetByRole)
	}

	// Admin routes
	admin := r.Group("/api/v1")
	admin.Use(authMiddleware(), adminOnlyMiddleware())
	{
		// Users
		admin.GET("/users", userHandler.GetAll)
		admin.POST("/users", userHandler.Create)
		admin.GET("/users/:id", userHandler.GetByID)
		admin.PUT("/users/:id", userHandler.Update)
		admin.PATCH("/users/:id", userHandler.Update)
		admin.DELETE("/users/:id", userHandler.Delete)

		// Roles
		admin.GET("/roles", roleHandler.GetAll)
		admin.POST("/roles", roleHandler.Create)
		admin.GET("/roles/:id", roleHandler.GetByID)
		admin.PUT("/roles/:id", roleHandler.Update)
		admin.PATCH("/roles/:id", roleHandler.Update)
		admin.DELETE("/roles/:id", roleHandler.Delete)
		admin.POST("/roles/:id/permissions", roleHandler.AssignPermissions)
		admin.POST("/roles/:id/menus", roleHandler.AssignMenus)

		// Menus
		admin.POST("/menus", menuHandler.Create)
		admin.GET("/menus/:id", menuHandler.GetByID)
		admin.PUT("/menus/:id", menuHandler.Update)
		admin.PATCH("/menus/:id", menuHandler.Update)
		admin.DELETE("/menus/:id", menuHandler.Delete)

		// Permissions
		admin.GET("/permissions", permissionHandler.GetAll)
		admin.POST("/permissions", permissionHandler.Create)
		admin.GET("/permissions/:id", permissionHandler.GetByID)
		admin.PUT("/permissions/:id", permissionHandler.Update)
		admin.PATCH("/permissions/:id", permissionHandler.Update)
		admin.DELETE("/permissions/:id", permissionHandler.Delete)

		// Categories
		admin.GET("/categories", categoryHandler.GetAll)
		admin.POST("/categories", categoryHandler.Create)
		admin.GET("/categories/:id", categoryHandler.GetByID)
		admin.PUT("/categories/:id", categoryHandler.Update)
		admin.PATCH("/categories/:id", categoryHandler.Update)
		admin.DELETE("/categories/:id", categoryHandler.Delete)
	}

	// Get port from env
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	log.Printf("[INFO] Server starting on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "http://localhost:3000")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

func authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Unauthorized(c, "No token provided")
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
			response.Unauthorized(c, "Invalid authorization header")
			c.Abort()
			return
		}

		claims, err := jwt.ValidateToken(strings.TrimSpace(parts[1]))
		if err != nil {
			response.Unauthorized(c, "Invalid or expired token")
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("email", claims.Email)
		c.Set("role", claims.Role)

		c.Next()
	}
}

func adminOnlyMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		roleRaw, ok := c.Get("role")
		if !ok {
			response.Forbidden(c, "Forbidden: role not found")
			c.Abort()
			return
		}

		role, ok := roleRaw.(string)
		if !ok {
			response.Forbidden(c, "Forbidden: invalid role")
			c.Abort()
			return
		}

		roleLower := strings.TrimSpace(strings.ToLower(role))
		if roleLower != "admin" && roleLower != "king" {
			response.Forbidden(c, "Forbidden: admin or king role required")
			c.Abort()
			return
		}

		c.Next()
	}
}
