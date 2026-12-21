package logger

import (
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func TestLogWritesMessageAndFields(t *testing.T) {
	core, recorded := observer.New(zapcore.DebugLevel)
	logger := &zapLogger{logger: zap.New(core)}

	err := logger.Log(log.LevelInfo, "msg", "health check failed", "path", "/health")

	require.NoError(t, err)
	entries := recorded.All()
	require.Len(t, entries, 1)
	assert.Equal(t, "health check failed", entries[0].Message)
	assert.Equal(t, zapcore.InfoLevel, entries[0].Level)
	assert.Equal(t, map[string]interface{}{"path": "/health"}, entries[0].ContextMap())
}

func TestLogRejectsMalformedKeyValues(t *testing.T) {
	core, recorded := observer.New(zapcore.DebugLevel)
	logger := &zapLogger{logger: zap.New(core)}

	tests := []struct {
		name    string
		keyvals []interface{}
		level   log.Level
	}{
		{name: "odd keyvalues", keyvals: []interface{}{"path"}, level: log.LevelInfo},
		{name: "non-string key", keyvals: []interface{}{42, "value"}, level: log.LevelInfo},
		{name: "unsupported level", keyvals: []interface{}{"path", "/health"}, level: log.Level(99)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Error(t, logger.Log(tt.level, tt.keyvals...))
		})
	}
	assert.Empty(t, recorded.All())
}
