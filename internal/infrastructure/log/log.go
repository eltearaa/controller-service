package log

import (
	"context"
	"sync"

	"github.com/eltearaa/controller-service/internal/infrastructure/config"
	infracontext "github.com/eltearaa/controller-service/internal/infrastructure/context"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var log *zap.Logger

func Get(ctx context.Context) *zap.Logger {
	if requestID, ok := ctx.Value(infracontext.RequestIDContextKey).(string); ok {
		return log.With(zap.String(infracontext.RequestIDContextKey.String(), requestID))
	}

	return log
}

var once sync.Once

func init() {
	once.Do(func() {
		encoderConfig := zap.NewProductionEncoderConfig()
		encoderConfig.TimeKey = "timestamp"
		encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

		logConfig := zap.Config{
			Level:             zap.NewAtomicLevelAt(zapcore.Level(config.GetServiceLogLevel())),
			Development:       false,
			DisableCaller:     false,
			DisableStacktrace: true,
			Sampling:          nil,
			Encoding:          "json",
			EncoderConfig:     encoderConfig,
			OutputPaths:       []string{"stdout"},
			ErrorOutputPaths:  []string{"stderr"},
		}

		log = zap.Must(logConfig.Build())
	})
}
