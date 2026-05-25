package scheduler

import (
	"log"
	"reminder-system/internal/models"
	"reminder-system/internal/repository"
	"time"

	"github.com/robfig/cron/v3"
)

type Scheduler struct {
	ruleRepo  repository.ReminderRuleRepository
	taskRepo  repository.TaskRepository
	auditRepo repository.AuditLogRepository
}

func NewScheduler(ruleRepo repository.ReminderRuleRepository, taskRepo repository.TaskRepository, auditRepo repository.AuditLogRepository) *Scheduler {
	return &Scheduler{
		ruleRepo:  ruleRepo,
		taskRepo:  taskRepo,
		auditRepo: auditRepo,
	}
}

func (s *Scheduler) Start() {
	c := cron.New()
	_, err := c.AddFunc("* * * * *", func() {
		s.RunReminders()
	})
	if err != nil {
		log.Fatalf("Failed to start scheduler: %v", err)
	}
	c.Start()
	log.Println("Scheduler started, running every 1 minute.")
}

func (s *Scheduler) RunReminders() {
	rules, err := s.ruleRepo.GetActive()
	if err != nil {
		log.Printf("[SCHEDULER] Error fetching active rules: %v", err)
		return
	}

	tasks, err := s.taskRepo.GetPending()
	if err != nil {
		log.Printf("[SCHEDULER] Error fetching pending tasks: %v", err)
		return
	}

	for _, rule := range rules {
		for _, task := range tasks {
			if s.evaluateRule(rule, task) {
				// Prevent spamming: Check if this rule/task combo was already triggered in the last hour
				triggered, err := s.auditRepo.HasRecentTrigger(task.ID, rule.ID, "1 hour")
				if err != nil {
					log.Printf("[SCHEDULER] Error checking recent triggers: %v", err)
					continue
				}
				if triggered {
					continue
				}

				log.Printf("[REMINDER] Rule '%s' triggered for Task '%s'", rule.Name, task.Title)

				s.auditRepo.Create(&models.AuditLog{
					EventType:   "reminder_triggered",
					EntityType:  "task",
					EntityID:    task.ID,
					RuleID:      rule.ID,
					Description: "Reminder rule '" + rule.Name + "' triggered for task: " + task.Title,
				})
			}
		}
	}
}

func (s *Scheduler) evaluateRule(rule models.ReminderRule, task models.Task) bool {
	now := time.Now()
	diff := task.DueDate.Sub(now)

	switch rule.ConditionType {
	case "before_due":
		// Trigger if we are within the 'ConditionValue' hours before the due date
		threshold := time.Duration(rule.ConditionValue) * time.Hour
		return diff > 0 && diff <= threshold

	case "overdue":
		// Trigger if the due date has passed
		return now.After(task.DueDate) && task.Status == "pending"

	case "on_due":
		// Trigger if current time is within 30 minutes of the due date
		// We use a window to ensure it's caught by the 1-minute ticker
		window := 30 * time.Minute
		absDiff := diff
		if absDiff < 0 {
			absDiff = -absDiff
		}
		return absDiff <= window

	default:
		return false
	}
}
