package initializers

import (
	"errors"
	"os"
	"os/signal"
	"syscall"
	"time"
	"your_project_name/utils/loggingutils"

	"github.com/robfig/cron/v3"
	"gorm.io/gorm"
)

func Cron(db *gorm.DB) {
	// Initialize scheduler timezone.
	location, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		err := errors.New("Failed to load scheduler timezone")

		loggingutils.Error("Cron encountered an error: " + err.Error())
		return
	}

	scheduler := cron.New(
		cron.WithLocation(location),
	)

	// ==================================================
	// SCHEDULER INTERVAL CONFIGURATION
	// ==================================================
	//
	// Use @every to execute a task repeatedly at a fixed interval.
	//
	// Available interval examples:
	//
	// @every 1s       = Every 1 second
	// @every 5s       = Every 5 seconds
	// @every 30s      = Every 30 seconds
	// @every 1m       = Every 1 minute
	// @every 5m       = Every 5 minutes
	// @every 15m      = Every 15 minutes
	// @every 30m      = Every 30 minutes
	// @every 1h       = Every 1 hour
	// @every 2h       = Every 2 hours
	// @every 6h       = Every 6 hours
	// @every 12h      = Every 12 hours
	// @every 24h      = Every 24 hours
	//
	// ==================================================
	// CRON EXPRESSION CONFIGURATION
	// ==================================================
	//
	// Format:
	// Second Minute Hour Day Month Weekday
	//
	// Examples:
	//
	// 0 */1 * * * *    = Every 1 minute
	// 0 */5 * * * *    = Every 5 minutes
	// 0 0 */1 * * *    = Every 1 hour
	// 0 0 0 * * *      = Every day at 00:00
	// 0 0 8 * * *      = Every day at 08:00
	// 0 0 9 * * 1      = Every Monday at 09:00
	// 0 0 9 * * 1-5    = Every weekday at 09:00
	//
	// NOTE:
	// Cron expressions use seconds because cron.New()
	// uses the default 6-field parser in this configuration.
	//
	// ==================================================

	// Register Cleanup Scheduler.
	_, err = scheduler.AddFunc("@every 1s", func() {
		// schedulers.CleanupScheduler(db)
	})
	if err != nil {
		err := errors.New("Failed to register cleanup scheduler")

		loggingutils.Error("Cron encountered an error: " + err.Error())
		return
	}

	// Start scheduler.
	scheduler.Start()

	// Wait for termination signal.
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sig)

	<-sig

	// Stop scheduler gracefully.
	ctx := scheduler.Stop()
	<-ctx.Done()
}
