package db

import (
	"fmt"

	"gorm.io/gorm"

	"github.com/conteman/trace-hub/internal/model"
)

// Migrate runs AutoMigrate for all core models.
func Migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&model.Source{},
		&model.Event{},
		&model.RawRecord{},
		&model.SyncRun{},
	); err != nil {
		return fmt.Errorf("auto migrate: %w", err)
	}
	return nil
}
