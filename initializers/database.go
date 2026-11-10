package initializers

import (
	"fmt"
	"your_project_name/database"

	"gorm.io/gorm"
)

func Database() (*gorm.DB, error) {
	db, err := database.ConnectToDatabase()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	return db, nil
}
