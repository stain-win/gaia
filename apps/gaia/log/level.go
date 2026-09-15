package log

import "strings"

type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

// ParseLevel converts a config-file/env-var level string (e.g. "debug",
// "info", "warn", "error", case-insensitive) into a Level. Unknown or empty
// values fall back to LevelInfo, matching the pre-existing hardcoded default
// so an unset/invalid `logging.level` never breaks startup.
func ParseLevel(level string) Level {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		return LevelDebug
	case "info":
		return LevelInfo
	case "warn", "warning":
		return LevelWarn
	case "error":
		return LevelError
	default:
		return LevelInfo
	}
}
