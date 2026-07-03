package logger

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Log is a package-level global logger
var Log *zap.Logger

// NewLogger initializes a new production-ready Zap logger.
func NewLogger(env string) (*zap.Logger, error) {
	var config zap.Config

	if env == "production" {
		config = zap.NewProductionConfig()
		config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	} else {
		config = zap.NewDevelopmentConfig()
		config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	}

	config.OutputPaths = []string{"stdout"}
	config.ErrorOutputPaths = []string{"stderr"}

	l, err := config.Build()
	if err == nil {
		Log = l
	}
	return l, err
}

// LogRequestFields represents standard request details for logging.
type LogRequestFields struct {
	RequestID     string
	UserID        string
	Endpoint      string
	Method        string
	Status        int
	ExecutionTime string
}

// InfoRequest logs request information with structured fields.
func InfoRequest(log *zap.Logger, fields LogRequestFields) {
	log.Info("HTTP Request Completed",
		zap.String("request_id", fields.RequestID),
		zap.String("user_id", fields.UserID),
		zap.String("endpoint", fields.Endpoint),
		zap.String("method", fields.Method),
		zap.Int("status", fields.Status),
		zap.String("execution_time", fields.ExecutionTime),
	)
}
