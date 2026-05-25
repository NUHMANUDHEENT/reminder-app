package services

import (
	"reminder-system/internal/models"
	"reminder-system/internal/repository"
)

type ReminderRuleService interface {
	CreateRule(rule *models.ReminderRule) error
	ListAllRules() ([]models.ReminderRule, error)
	GetRuleByID(id uint) (*models.ReminderRule, error)
	UpdateRule(rule *models.ReminderRule) error
	DeleteRule(id uint) error
	ToggleRule(id uint) error
}

type reminderRuleService struct {
	repo      repository.ReminderRuleRepository
	auditRepo repository.AuditLogRepository
}

func NewReminderRuleService(repo repository.ReminderRuleRepository, auditRepo repository.AuditLogRepository) ReminderRuleService {
	return &reminderRuleService{repo: repo, auditRepo: auditRepo}
}

func (s *reminderRuleService) CreateRule(rule *models.ReminderRule) error {
	if rule.Name == "" {
		return models.ErrInvalidInput
	}
	if rule.ConditionType != "before_due" && rule.ConditionType != "overdue" && rule.ConditionType != "on_due" {
		return models.ErrInvalidInput
	}
	if rule.ConditionValue < 0 {
		return models.ErrInvalidInput
	}

	err := s.repo.Create(rule)
	if err == nil {
		s.auditRepo.Create(&models.AuditLog{
			EventType:   "rule_created",
			EntityType:  "reminder_rule",
			EntityID:    rule.ID,
			Description: "Created new reminder rule: " + rule.Name,
		})
	}
	return err
}

func (s *reminderRuleService) ListAllRules() ([]models.ReminderRule, error) {
	return s.repo.GetAll()
}

func (s *reminderRuleService) GetRuleByID(id uint) (*models.ReminderRule, error) {
	return s.repo.GetByID(id)
}

func (s *reminderRuleService) UpdateRule(rule *models.ReminderRule) error {
	if rule.ConditionType != "" && rule.ConditionType != "before_due" && rule.ConditionType != "overdue" && rule.ConditionType != "on_due" {
		return models.ErrInvalidInput
	}
	if rule.ConditionValue < 0 {
		return models.ErrInvalidInput
	}
	err := s.repo.Update(rule)
	if err == nil {
		s.auditRepo.Create(&models.AuditLog{
			EventType:   "rule_updated",
			EntityType:  "reminder_rule",
			EntityID:    rule.ID,
			Description: "Updated reminder rule: " + rule.Name,
		})
	}
	return err
}

func (s *reminderRuleService) DeleteRule(id uint) error {
	err := s.repo.Delete(id)
	if err == nil {
		s.auditRepo.Create(&models.AuditLog{
			EventType:   "rule_deleted",
			EntityType:  "reminder_rule",
			EntityID:    id,
			Description: "Deleted reminder rule",
		})
	}
	return err
}

func (s *reminderRuleService) ToggleRule(id uint) error {
	rule, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	rule.IsActive = !rule.IsActive
	err = s.repo.Update(rule)
	if err == nil {
		s.auditRepo.Create(&models.AuditLog{
			EventType:   "rule_status_changed",
			EntityType:  "reminder_rule",
			EntityID:    id,
			Description: "Toggled reminder rule status",
		})
	}
	return err
}
