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
	"slices"
	"strconv"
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

// Read only this user's current bot assignments, never trust Mini App client IDs.
func Assigned(dir string, uid int64) ([]uint, error) {
	users, err := assignments(dir)
	if err != nil {
		return nil, err
	}
	return clientIDs(users[strconv.FormatInt(uid, 10)]), nil
}

func assignments(dir string) (map[string]json.RawMessage, error) {
	path, e := localPath(dir, "assignments.json")
	if e != nil {
		return nil, e
	}
	root, e := os.OpenRoot(dir)
	if errors.Is(e, os.ErrNotExist) {
		return nil, nil
	}
	if e != nil {
		return nil, e
	}
	defer root.Close()
	f, e := root.Open(path)
	if errors.Is(e, os.ErrNotExist) {
		return nil, nil
	}
	if e != nil {
		return nil, e
	}
	defer f.Close()
	var users map[string]json.RawMessage
	data, e := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if e != nil || len(data) > maxBytes || json.Unmarshal(data, &users) != nil {
		return nil, errors.New("invalid assignments")
	}
	if wrapped, ok := users["telegram_clients"]; ok {
		users = nil
		if json.Unmarshal(wrapped, &users) != nil {
			return nil, errors.New("invalid assignments")
		}
	}
	return users, nil
}

func clientIDs(raw json.RawMessage) []uint {
	if len(raw) == 0 {
		return nil
	}
	var ids []json.RawMessage
	if json.Unmarshal(raw, &ids) != nil {
		ids = []json.RawMessage{raw}
	}
	out := []uint{}
	for _, v := range ids {
		var text string
		if json.Unmarshal(v, &text) != nil {
			text = string(v)
		}
		if id, err := strconv.ParseUint(text, 10, 32); err == nil && id > 0 {
			out = append(out, uint(id))
		}
	}
	return out
}

// ByClient reads a single assignment snapshot for a reminder cycle.
func ByClient(dir string) (map[uint][]int64, error) {
	users, e := assignments(dir)
	if e != nil {
		return nil, e
	}
	out := map[uint][]int64{}
	for key, raw := range users {
		uid, err := strconv.ParseInt(key, 10, 64)
		if err == nil && uid > 0 && key == strconv.FormatInt(uid, 10) {
			for _, cid := range clientIDs(raw) {
				out[cid] = append(out[cid], uid)
			}
		}
	}
	return out, nil
}
func LinkedCount(dir string) int {
	users, _ := assignments(dir)
	n := 0
	for _, ids := range users {
		if len(clientIDs(ids)) > 0 {
			n++
		}
	}
	return n
}

// LinkedUsers accepts the same legacy and current assignment files as Assigned.
func LinkedUsers(dir string, client uint) ([]int64, error) {
	users, err := assignments(dir)
	if err != nil {
		return nil, err
	}
	var recipients []int64
	for key, raw := range users {
		uid, err := strconv.ParseInt(key, 10, 64)
		if err == nil && uid > 0 && key == strconv.FormatInt(uid, 10) && slices.Contains(clientIDs(raw), client) {
			recipients = append(recipients, uid)
		}
	}
	return recipients, nil
}

func Language(dir string, uid int64) (string, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", err
	}
	defer root.Close()
	f, err := root.Open("user_languages.json")
	if errors.Is(err, os.ErrNotExist) {
		return "en", nil
	}
	if err != nil {
		return "", err
	}
	defer f.Close()
	var langs map[string]string
	if err = json.NewDecoder(io.LimitReader(f, maxBytes)).Decode(&langs); err != nil {
		return "", err
	}
	return langs[strconv.FormatInt(uid, 10)], nil
}
