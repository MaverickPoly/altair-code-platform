package config

import (
	"github.com/MaverickPoly/altair-code/models"
	"github.com/rs/zerolog/log"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	log.Info().Msg("Connecting to database...")
	db, err := gorm.Open(sqlite.Open("sqlite.db"), &gorm.Config{})
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to database")
	}

	DB = db
	DB.AutoMigrate(
		&models.Article{}, &models.Comment{}, &models.CompletedLesson{},
		&models.Course{}, &models.Language{}, &models.Lesson{}, &models.User{},
	)
	log.Info().Msg("Connected to database.")
}
