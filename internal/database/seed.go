package database

import (
	"log"
	"reminder-system/internal/models"
	"time"
)

func Seed() {
	var count int64
	DB.Model(&models.Task{}).Count(&count)
	if count > 0 {
		return
	}

	tasks := []models.Task{
		{
			Title:       "Task Due Tomorrow",
			Description: "This task is due tomorrow",
			DueDate:     time.Now().Add(24 * time.Hour),
			Status:      "pending",
		},
		{
			Title:       "Task Due in 3 Days",
			Description: "This task is due in 3 days",
			DueDate:     time.Now().Add(72 * time.Hour),
			Status:      "pending",
		},
		{
			Title:       "Task Overdue",
			Description: "This task is already overdue",
			DueDate:     time.Now().Add(-24 * time.Hour),
			Status:      "pending",
		},
		{
			Title:       "Task Due Today",
			Description: "This task is due today",
			DueDate:     time.Now().Add(1 * time.Hour),
			Status:      "pending",
		},
		{
			Title:       "Task Due Next Week",
			Description: "This task is due next week",
			DueDate:     time.Now().Add(7 * 24 * time.Hour),
			Status:      "pending",
		},
	}

	for _, t := range tasks {
		if err := DB.Create(&t).Error; err != nil {
			log.Printf("Failed to seed task %s: %v", t.Title, err)
		}
	}

	log.Println("Database seeded successfully.")
}
