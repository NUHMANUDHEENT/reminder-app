package routes

import (
	"reminder-system/internal/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine, ruleHandler *handlers.ReminderRuleHandler, auditHandler *handlers.AuditLogHandler) {
	api := r.Group("/api")
	{
		// Reminder Rules
		api.POST("/rules", ruleHandler.Create)
		api.GET("/rules", ruleHandler.List)
		api.GET("/rules/:id", ruleHandler.Get)
		api.PUT("/rules/:id", ruleHandler.Update)
		api.DELETE("/rules/:id", ruleHandler.Delete)
		api.PATCH("/rules/:id/toggle", ruleHandler.Toggle)

		// Audit Logs
		api.GET("/audit-logs", auditHandler.List)
		api.GET("/audit-logs/:id", auditHandler.Get)
	}
}
