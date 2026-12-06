package routes

import (
	"net/http"
	"time"

	"coe-seating/backend/config"
	"coe-seating/backend/handlers"
	"coe-seating/backend/middleware"
	"coe-seating/backend/models"
	"coe-seating/backend/repositories"
	"coe-seating/backend/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// New builds the complete dependency graph and registers all routes.
func New(cfg *config.Config, db *gorm.DB) *gin.Engine {
	userRepo := repositories.NewUserRepository(db)
	hallRepo := repositories.NewHallRepository(db)
	examRepo := repositories.NewExamRepository(db)
	candidateRepo := repositories.NewCandidateRepository(db)
	allocationRepo := repositories.NewAllocationRepository(db)
	assignmentRepo := repositories.NewAssignmentRepository(db)
	auditRepo := repositories.NewAuditRepository(db)

	auditService := services.NewAuditService(auditRepo)
	authService := services.NewAuthService(cfg, userRepo)
	hallService := services.NewHallService(db, hallRepo, auditService)
	examService := services.NewExamService(db, examRepo, hallRepo, candidateRepo, allocationRepo, userRepo, auditService)
	allocationService := services.NewAllocationService(db, examRepo, hallRepo, candidateRepo, allocationRepo, auditService)
	chartService := services.NewChartService(examRepo, candidateRepo, allocationRepo, assignmentRepo)
	invigilatorService := services.NewInvigilatorService(db, examRepo, hallRepo, userRepo, assignmentRepo, allocationRepo, auditService)
	userService := services.NewUserService(userRepo)
	dashboardService := services.NewDashboardService(examRepo, hallRepo, allocationRepo, auditService)

	authHandler := handlers.NewAuthHandler(authService)
	hallHandler := handlers.NewHallHandler(hallService)
	examHandler := handlers.NewExamHandler(examService)
	allocationHandler := handlers.NewAllocationHandler(allocationService)
	chartHandler := handlers.NewChartHandler(chartService)
	invigilatorHandler := handlers.NewInvigilatorHandler(invigilatorService)
	userHandler := handlers.NewUserHandler(userService)
	dashboardHandler := handlers.NewDashboardHandler(dashboardService, auditService)

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), middleware.CORS(cfg.CORSOrigins))

	r.GET("/health", func(c *gin.Context) {
		sqlDB, err := db.DB()
		if err != nil || sqlDB.Ping() != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unhealthy", "database": "unreachable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"status": "ok", "database": "connected",
			"time": time.Now().Format(time.RFC3339),
		})
	})

	r.POST("/auth/login", authHandler.Login)

	auth := middleware.Auth(cfg, userRepo)
	adminOnly := middleware.RequireRole(models.RoleAdmin)

	authGroup := r.Group("/auth", auth)
	authGroup.GET("/me", authHandler.Me)

	coe := r.Group("/coe", auth)

	// Administrator-only routes.
	coe.GET("/dashboard", adminOnly, dashboardHandler.Get)
	coe.GET("/audit-logs", adminOnly, dashboardHandler.AuditLogs)
	coe.GET("/students", adminOnly, userHandler.Students)
	coe.GET("/invigilators", adminOnly, userHandler.Invigilators)

	coe.POST("/halls", adminOnly, hallHandler.Create)
	coe.GET("/halls", adminOnly, hallHandler.List)
	coe.GET("/halls/:id", adminOnly, hallHandler.Get)
	coe.PUT("/halls/:id", adminOnly, hallHandler.Update)
	coe.DELETE("/halls/:id", adminOnly, hallHandler.Delete)

	coe.POST("/exams", adminOnly, examHandler.Create)
	coe.GET("/exams", adminOnly, examHandler.List)
	coe.GET("/exams/my-seat", middleware.RequireRole(models.RoleStudent), chartHandler.MySeat)
	coe.GET("/exams/:id", adminOnly, examHandler.Get)
	coe.PUT("/exams/:id", adminOnly, examHandler.Update)
	coe.DELETE("/exams/:id", adminOnly, examHandler.Delete)
	coe.POST("/exams/:id/cancel", adminOnly, examHandler.Cancel)
	coe.POST("/exams/:id/candidates", adminOnly, examHandler.AddCandidates)
	coe.GET("/exams/:id/candidates", adminOnly, examHandler.ListCandidates)
	coe.POST("/exams/:id/allocate", adminOnly, allocationHandler.Allocate)
	coe.PUT("/exams/allocations/:id", adminOnly, allocationHandler.Move)
	coe.DELETE("/exams/:id/allocations", adminOnly, allocationHandler.Clear)
	coe.POST("/exams/:id/publish", adminOnly, allocationHandler.Publish)
	coe.GET("/exams/:id/chart", chartHandler.GetChart)
	coe.POST("/exams/:id/invigilators", adminOnly, invigilatorHandler.Assign)
	coe.GET("/exams/:id/invigilators", adminOnly, invigilatorHandler.List)
	coe.DELETE("/exams/:id/invigilators/:assignment_id", adminOnly, invigilatorHandler.Remove)

	// Invigilator portal.
	coe.GET("/invigilator/assignments", middleware.RequireRole(models.RoleInvigilator), invigilatorHandler.MyAssignments)

	return r
}
