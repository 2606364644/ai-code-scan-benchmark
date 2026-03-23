package main

import (
	"database/sql"
	"log"
	"os"

	"permission11/internal/engine"
	"permission11/internal/handler"
	"permission11/internal/middleware"
	"permission11/internal/repository"
	"permission11/internal/service"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

func main() {
	dbUser := os.Getenv("DB_USER")
	dbPasswd := os.Getenv("DB_PASSWORD")
	dbHost := os.Getenv("DB_HOST")
	dsn := dbUser + ":" + dbPasswd + "@tcp(" + dbHost + ":3306)/permdb?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// 初始化 repositories
	permRepo := repository.NewPermissionRepository(db)
	roleRepo := repository.NewRoleRepository(db)
	auditRepo := repository.NewAuditRepository(db)
	tenantRepo := repository.NewTenantRepository(db)

	// 初始化 engines
	permEngine := engine.NewPermissionEngine(permRepo)
	dispatchEngine := engine.NewDispatchEngine(permEngine)

	// 初始化 services
	permService := service.NewPermissionService(permEngine, dispatchEngine)
	roleService := service.NewRoleService(roleRepo, permRepo, tenantRepo)
	auditService := service.NewAuditService(auditRepo)

	// 初始化 handlers
	permHandler := handler.NewPermissionHandler(permService)
	roleHandler := handler.NewRoleHandler(roleRepo)
	auditHandler := handler.NewAuditHandler(auditService)
	tenantHandler := handler.NewTenantHandler(roleService)

	router := gin.Default()
	router.Use(middleware.RequestLogger())
	router.Use(middleware.RateLimiter())
	router.Use(middleware.TenantResolver())

	api := router.Group("/api/v1")
	api.Use(middleware.AuthRequired())
	{
		perms := api.Group("/permissions")
		{
			perms.POST("/invoke", permHandler.Invoke)
			perms.POST("/dispatch", permHandler.Dispatch)
			perms.GET("/actions", permHandler.ListActions)
			perms.GET("/:id", permHandler.GetByID)
		}

		roles := api.Group("/roles")
		{
			roles.GET("/:id", roleHandler.GetByID)
			roles.GET("/", roleHandler.List)
		}

		audits := api.Group("/audits")
		{
			audits.GET("/tenant", auditHandler.QueryByTenant)
			audits.GET("/user", auditHandler.QueryByUser)
		}

		tenants := api.Group("/tenants")
		{
			tenants.GET("/:id/roles", tenantHandler.ListRoles)
			tenants.GET("/:id/summary", tenantHandler.GetRoleSummary)
		}
	}

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy", "service": "permission11"})
	})

	log.Println("Starting Permission Service on :8091")
	if err := router.Run(":8091"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
