package config

// TODO: add logging to file and log rotation

import (
	"fmt"
	"log/slog"
	"strings"
)

type LogLevel string

const (
	LogDebug LogLevel = "DEBUG"
	LogInfo  LogLevel = "INFO"
	LogWarn  LogLevel = "WARN"
	LogError LogLevel = "ERROR"
)

func (l LogLevel) Validate() error {
	switch LogLevel(strings.ToUpper(string(l))) {
	case LogDebug, LogInfo, LogWarn, LogError:
		return nil

	default:
		return fmt.Errorf("loglevel %q is not valid", l)
	}
}

func (l LogLevel) ToSlog() slog.Level {
	levelMap := map[LogLevel]slog.Level{
		LogDebug: slog.LevelDebug,
		LogInfo:  slog.LevelInfo,
		LogWarn:  slog.LevelWarn,
		LogError: slog.LevelError,
	}

	return levelMap[l]
}
