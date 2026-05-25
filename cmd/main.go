package main

import (
	"log"
	"os"
	"reminder-system/internal/database"
	"reminder-system/internal/handlers"
	"reminder-system/internal/repository"
	"reminder-system/internal/routes"
	"reminder-system/internal/scheduler"
	"reminder-system/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Initialize Database
	database.InitDB()
	database.Seed()

	// Initialize Repositories
	ruleRepo := repository.NewReminderRuleRepository(database.DB)
	auditRepo := repository.NewAuditLogRepository(database.DB)
	taskRepo := repository.NewTaskRepository(database.DB)

	// Initialize Services
	ruleService := services.NewReminderRuleService(ruleRepo, auditRepo)
	auditService := services.NewAuditLogService(auditRepo)

	// Initialize Handlers
	ruleHandler := handlers.NewReminderRuleHandler(ruleService)
	auditHandler := handlers.NewAuditLogHandler(auditService)

	// Initialize Scheduler
	s := scheduler.NewScheduler(ruleRepo, taskRepo, auditRepo)
	s.Start()

	// Setup Gin
	r := gin.New()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	// Setup Routes
	routes.SetupRoutes(r, ruleHandler, auditHandler)

	// Start Server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
