package db

import (
	"log"
	"qa_simple_api/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Initialize
func Init(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	log.Println("Connected to database")

	// Автомиграция таблиц
	if err := db.AutoMigrate(&models.Question{}, &models.Answer{}); err != nil {
		return nil, err
	}

	return db, nil
}
