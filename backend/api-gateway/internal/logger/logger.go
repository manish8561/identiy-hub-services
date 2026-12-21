package logger

import (
	"fmt"
	"os"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// zapLogger is a logger that uses uber-go/zap.
type zapLogger struct {
	logger *zap.Logger
}

// NewZapLogger initializes a new zap logger.
func NewZapLogger() (log.Logger, func(), error) {
	config := zap.NewProductionConfig()
	// Set log level based on environment
	logLevel := os.Getenv("LOG_LEVEL")
	switch logLevel {
	case "debug":
		config.Level = zap.NewAtomicLevelAt(zap.DebugLevel)
	case "info":
		config.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	case "warn":
		config.Level = zap.NewAtomicLevelAt(zap.WarnLevel)
	case "error":
		config.Level = zap.NewAtomicLevelAt(zap.ErrorLevel)
	default:
		config.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	}

	// Configure output format
	config.Encoding = "json"
	config.EncoderConfig = zapcore.EncoderConfig{
		TimeKey:        "timestamp",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "message",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	// Add service name field
	config.InitialFields = map[string]interface{}{
		"service": "api-gateway",
	}

	logger, err := config.Build()
	if err != nil {
		return nil, nil, err
	}

	cleanup := func() {
		logger.Sync()
	}

	return &zapLogger{logger: logger}, cleanup, nil
}

// Log implements the Kratos logger interface.
func (l *zapLogger) Log(level log.Level, keyvals ...interface{}) error {
	keylen := len(keyvals)
	if keylen == 0 {
		return nil
	}
	if keylen%2 != 0 {
		return fmt.Errorf("log keyvalues must appear in pairs")
	}

	message := ""
	var data []zap.Field
	for i := 0; i < keylen; i += 2 {
		key, ok := keyvals[i].(string)
		if !ok {
			return fmt.Errorf("log key at index %d must be a string, got %T", i, keyvals[i])
		}
		if key == "msg" {
			message = fmt.Sprint(keyvals[i+1])
			continue
		}
		data = append(data, zap.Any(key, keyvals[i+1]))
	}

	switch level {
	case log.LevelDebug:
		l.logger.Debug(message, data...)
	case log.LevelInfo:
		l.logger.Info(message, data...)
	case log.LevelWarn:
		l.logger.Warn(message, data...)
	case log.LevelError:
		l.logger.Error(message, data...)
	case log.LevelFatal:
		l.logger.Fatal(message, data...)
	default:
		return fmt.Errorf("unsupported log level: %d", level)
	}
	return nil
}

var ProviderSet = wire.NewSet(NewZapLogger)
