// Package logger предоставляет глобальный логгер на основе zap.
package logger

import (
	"go.uber.org/zap"
)

// Log — глобальный логгер приложения.
var Log *zap.SugaredLogger = zap.NewNop().Sugar()

func Initialize(level string) error {
	lvl, err := zap.ParseAtomicLevel(level)
	if err != nil {
		return err
	}

	cfg := zap.NewProductionConfig()
	cfg.Level = lvl
	zl, err := cfg.Build()
	if err != nil {
		return err
	}
	sugar := zl.Sugar()
	defer sugar.Sync()

	Log = sugar

	return nil
}
