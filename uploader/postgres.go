package uploader

import (
	"fmt"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type PGVideo struct {
	ID          uint   `gorm:"primaryKey"`
	Name        string `gorm:"size:255"`
	ContentType string `gorm:"size:100;not null"`
	FileData    []byte `gorm:"type:bytea"`
	CreatedAt   time.Time
}

func (p PGVideo) TableName() string {
	return "apod"
}

func (video PGVideo) Upload(dbURL string) error {
	db, err := gorm.Open(postgres.Open(dbURL), &gorm.Config{Logger: logger.Default.LogMode(logger.Error)})
	if err != nil {
		return fmt.Errorf("'gorm.Open': %v", err)
	}
	if err := db.AutoMigrate(video); err != nil {
		return fmt.Errorf("'db.AutoMigrate': %v", err)
	}

	if err := db.Create(video).Error; err != nil {
		return fmt.Errorf("'db.Create': %v", err)
	}

	return nil
}
