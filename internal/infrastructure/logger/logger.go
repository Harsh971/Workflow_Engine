package logger

import (
	"context"
	"os"

	"github.com/sirupsen/logrus"
)

type ctxKey string

const (
	requestIDKey ctxKey = "request_id"
	userIDKey    ctxKey = "user_id"
)

var log *logrus.Logger

func Init(level, format string) {
	log = logrus.New()
	log.SetOutput(os.Stdout)

	// Set log level
	lvl, err := logrus.ParseLevel(level)
	if err != nil {
		lvl = logrus.InfoLevel
	}
	log.SetLevel(lvl)

	// Set formatter
	if format == "json" {
		log.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: "2006-01-02 15:04:05",
		})
	} else {
		log.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:   true,
			TimestampFormat: "2006-01-02 15:04:05",
		})
	}
}

func WithContext(ctx context.Context) *logrus.Entry {
	entry := log.WithContext(ctx)

	if requestID, ok := ctx.Value(requestIDKey).(string); ok {
		entry = entry.WithField("request_id", requestID)
	}

	if userID, ok := ctx.Value(userIDKey).(string); ok {
		entry = entry.WithField("user_id", userID)
	}

	return entry
}

func Info(ctx context.Context, msg string, fields map[string]interface{}) {
	WithContext(ctx).WithFields(fields).Info(msg)
}

func Error(ctx context.Context, msg string, err error, fields map[string]interface{}) {
	if fields == nil {
		fields = make(map[string]interface{})
	}
	if err != nil {
		fields["error"] = err.Error()
	}
	WithContext(ctx).WithFields(fields).Error(msg)
}

func Warn(ctx context.Context, msg string, fields map[string]interface{}) {
	WithContext(ctx).WithFields(fields).Warn(msg)
}

func Debug(ctx context.Context, msg string, fields map[string]interface{}) {
	WithContext(ctx).WithFields(fields).Debug(msg)
}

func Fatal(ctx context.Context, msg string, err error, fields map[string]interface{}) {
	if fields == nil {
		fields = make(map[string]interface{})
	}
	if err != nil {
		fields["error"] = err.Error()
	}
	WithContext(ctx).WithFields(fields).Fatal(msg)
}

func ContextWithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDKey, requestID)
}

func ContextWithUserID(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, userIDKey, userID)
}

func GetLogger() *logrus.Logger {
	return log
}
