package initializers

import (
	"fmt"
	"your_project_name/config"
	"your_project_name/utils/loggingutils"
)

func Root() error {
	// --------------------------------------------------
	// Initialize Logger
	// --------------------------------------------------
	logger := config.Logging()
	loggingutils.Init(logger)
	loggingutils.Info("Application started")

	// --------------------------------------------------
	// Initialize Database
	// --------------------------------------------------

	// Initialize Database
	db, err := Database()
	if err != nil {
		return fmt.Errorf("database initialization failed: %w", err)
	}

	// Close database connection on application shutdown
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get database connection: %w", err)
	}
	defer sqlDB.Close()

	// --------------------------------------------------
	// Initialize Cron Scheduler
	// --------------------------------------------------

	go Cron(db)

	return nil
}
