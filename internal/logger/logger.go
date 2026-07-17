// Package logger предоставляет глобальный логгер на основе log/slog.
package logger

import (
	"log/slog"
	"os"
)

// Log — глобальный логгер приложения.
var Log = slog.New(slog.DiscardHandler)

func Initialize(level string) error {
	var lvl slog.Level
	if err := lvl.UnmarshalText([]byte(level)); err != nil {
		return err
	}

	Log = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl}))
	slog.SetDefault(Log)

	return nil
}
