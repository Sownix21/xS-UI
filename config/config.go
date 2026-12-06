package config

import (
	_ "embed"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

//go:embed version
var version string

//go:embed name
var name string

type LogLevel string

const (
	Debug LogLevel = "debug"
	Info  LogLevel = "info"
	Warn  LogLevel = "warn"
	Error LogLevel = "error"
)

func GetVersion() string {
	return strings.TrimSpace(version)
}

func GetName() string {
	return strings.TrimSpace(name)
}

// Env keeps existing deployments working while preferring the current variable name.
func Env(key string) string {
	if value, ok := os.LookupEnv("XSUI_" + key); ok {
		return value
	}
	return os.Getenv("SUI_" + key)
}

func GetLogLevel() LogLevel {
	if IsDebug() {
		return Debug
	}
	logLevel := Env("LOG_LEVEL")
	if logLevel == "" {
		return Info
	}
	return LogLevel(logLevel)
}

func IsDebug() bool {
	return Env("DEBUG") == "true"
}

func GetDBFolderPath() string {
	dbFolderPath := Env("DB_FOLDER")
	if dbFolderPath == "" {
		dir, err := filepath.Abs(filepath.Dir(os.Args[0]))
		if err != nil {
			// Cross-platform fallback path
			if runtime.GOOS == "windows" {
				return "C:\\Program Files\\xS-UI\\db"
			}
			return "/usr/local/xS-UI/db"
		}
		dbFolderPath = filepath.Join(dir, "db")
	}
	return dbFolderPath
}

func GetDBPath() string {
	dir := GetDBFolderPath()
	current := filepath.Join(dir, "xS-UI.db")
	if _, err := os.Stat(current); os.IsNotExist(err) {
		// Open an existing database in place so SQLite can recover its journal.
		previous := filepath.Join(dir, "xS-SUI.db")
		if _, err := os.Stat(previous); !os.IsNotExist(err) {
			return previous
		}
		previous = filepath.Join(dir, "s-ui.db")
		if _, err := os.Stat(previous); !os.IsNotExist(err) {
			return previous
		}
	}
	return current
}
