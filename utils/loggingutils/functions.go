package loggingutils

import "github.com/sirupsen/logrus"

var instance = logrus.New()

// Level		Usage
// Debug		Queries, parameters, and internal process details
// Info			Application running, request received, booking successful
// Warn			Slow provider, incomplete data, fallback
// Error		API failure, database error, booking failure
// Fatal		Required configuration missing, database failure at startup
// WithFields	Adding metadata to logs
// WithError	Adding error information to logs

func Init(logger *logrus.Logger) {
	instance = logger
}

// loggingutils.Info("Application started")
// loggingutils.Info("Database connected successfully")
// loggingutils.Info("Hotel search process started")
// output :
// INFO[0000] Application started
// INFO[0000] Database connected successfully
// INFO[0000] Hotel search process started
func Info(message string) {
	instance.Info(message)
}

// loggingutils.Warn("API response time is slow")
// loggingutils.Warn("Cache is almost expired")
// output :
// WARN[0000] API response time is slow
// WARN[0000] Cache is almost expired
func Warn(message string) {
	instance.Warn(message)
}

// err := errors.New("failed to connect database")
// loggingutils.Error("Database connection failed: " + err.Error())
// output :
// ERRO[0000] Database connection failed: failed to connect database
func Error(message string) {
	instance.Error(message)
}

// err := errors.New("database configuration is missing")
// loggingutils.Fatal("Application cannot start: " + err.Error())
// output :
// Note: Fatal() in Logrus calls os.Exit(1). This means the application stops immediately, and deferred functions are not executed.
func Fatal(message string) {
	instance.Fatal(message)
}

// loggingutils.Debug("Starting search")
// loggingutils.Debug("Search keyword: Google")
// loggingutils.Debug("Response received")
// output :
// DEBU[0000] Starting search
// DEBU[0000] Search keyword: Google
func Debug(message string) {
	instance.Debug(message)
}

// loggingutils.WithFields(logrus.Fields{
//     "id": 88,
//     "name": "filman",
//     "email": "filman@mail.com",
//     "action": "update_user",
// }).Info("The user has been updated.")
// output :
// INFO[0000] User searching hotel action=update_user email=filman@mail.com id=88 name=filman

// It can also be used to log errors:
// loggingutils.WithFields(logrus.Fields{
//     "id": 88,
//     "name": "filman",
//     "status":   500,
// }).Error("The user update request failed.")
func WithFields(fields logrus.Fields) *logrus.Entry {
	return instance.WithFields(fields)
}

// err := errors.New("connection timeout")
// loggingutils.WithError(err).Error("Failed to request user")
// output :
// ERRO[0000] Failed to request user error="connection timeout"

// CAN BE COMBINED WITH WithFields():

// err := errors.New("connection timeout")
//
// loggingutils.WithFields(logrus.Fields{
//     "id": 88,
//     "name": "filman",
// }).WithError(err).Error("Update user failed")
func WithError(err error) *logrus.Entry {
	return instance.WithError(err)
}
