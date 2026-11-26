//go:build !windows

package telegram

import "os"

func restrictDirectory(path string) error { return os.Chmod(path, 0700) }
