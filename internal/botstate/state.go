// Package botstate snapshots the integrated worker's JSON stores for panel backups.
package botstate

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Keys are stable across servers. File locations are always chosen locally.
var stores = map[string]string{
	"runtime_settings.json": "", "user_languages.json": "", "expired_notifications.json": "",
	"connection_guides.json": "", "sales.json": "", "required_membership.json": "",
	"inbounds_cache.json": "", "subscription_cache.json": "SUB_CACHE_FILE",
	"assignments.json": "ASSIGNMENTS_FILE", "metrics.json": "METRICS_FILE",
}

const maxBytes = 48 << 20

func localPath(dir, key string) (string, error) {
	name := os.Getenv(stores[key])
	if name == "" {
		name = key
	}
	if filepath.IsAbs(name) {
		rel, err := filepath.Rel(dir, name)
		if err != nil {
			return "", err
		}
		name = rel
	}
	if !filepath.IsLocal(name) || name == "." {
		return "", fmt.Errorf("invalid local Telegram store path for %s", key)
	}
	return name, nil
}

func Capture(dir string) ([]byte, error) {
	result := map[string]json.RawMessage{}
	root, err := os.OpenRoot(dir)
	if errors.Is(err, os.ErrNotExist) {
		return []byte("{}"), nil
	}
	if err != nil {
		return nil, err
	}
	defer root.Close()
	remaining := int64(maxBytes)
	for key := range stores {
		name, err := localPath(dir, key)
		if err != nil {
			return nil, err
		}
		f, err := root.Open(name)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(io.LimitReader(f, remaining+1))
		f.Close()
		if err != nil {
			return nil, err
		}
		remaining -= int64(len(data))
		if remaining < 0 || !json.Valid(data) {
			return nil, fmt.Errorf("invalid or oversized Telegram store %s", key)
		}
		result[key] = data
	}
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(result); err != nil {
		return nil, err
	}
	return bytes.TrimSpace(out.Bytes()), nil
}

// Restore can be retried after interruption. Start the worker only after every file is in place.
func Restore(dir string, data []byte) error {
	var values map[string]json.RawMessage
	if len(data) > maxBytes+4096 || json.Unmarshal(data, &values) != nil || values == nil {
		return errors.New("invalid Telegram state snapshot")
	}
	for key := range values {
		if _, ok := stores[key]; !ok {
			return errors.New("unknown Telegram store in backup")
		}
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	for key := range stores {
		name, err := localPath(dir, key)
		if err != nil {
			return err
		}
		value, ok := values[key]
		if !ok {
			if err = root.Remove(name); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
			continue
		}
		parent := filepath.Dir(name)
		if err = root.MkdirAll(parent, 0700); err != nil {
			return err
		}
		tmp := filepath.Join(parent, ".restore-"+rand.Text())
		f, err := root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		_, err = f.Write(value)
		closeErr := f.Close()
		if err == nil {
			err = closeErr
		}
		if err == nil {
			err = root.Rename(tmp, name)
		}
		if err != nil {
			root.Remove(tmp)
			return err
		}
	}
	return nil
}
