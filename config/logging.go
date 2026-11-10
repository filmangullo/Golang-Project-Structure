package config

import (
	"os"

	"github.com/sirupsen/logrus"
)

func Logging() *logrus.Logger {
	logger := logrus.New()

	// Configure log output file.
	file, err := os.OpenFile(
		"app.log",
		os.O_CREATE|os.O_WRONLY|os.O_APPEND,
		0666,
	)

	if err != nil {
		logger.SetOutput(os.Stderr)
		logger.Errorf("Failed to open log file: %v", err)
		return logger
	}

	logger.SetOutput(file)

	// Configure log formatter.
	logger.SetFormatter(&logrus.JSONFormatter{})

	// Configure log level.
	logger.SetLevel(logrus.InfoLevel)

	return logger
}
