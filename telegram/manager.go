package telegram

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"sync"
	"sync/atomic"

	"github.com/Sownix21/xS-UI/database/model"
	"github.com/Sownix21/xS-UI/internal/botstate"
	"gorm.io/gorm"
)

type Settings struct {
	Enabled     bool   `json:"enabled"`
	AdminID     string `json:"adminId"`
	Token       string `json:"token,omitempty"`
	Host        string `json:"host,omitempty"`
	WebPanelURL string `json:"webPanelUrl,omitempty"`
}

type Status struct {
	Enabled     bool   `json:"enabled"`
	AdminID     string `json:"adminId"`
	HasToken    bool   `json:"hasToken"`
	WebPanelURL string `json:"webPanelUrl"`
	State       string `json:"state"`
}

type Manager struct {
	db       func() *gorm.DB
	dir      string
	handler  func(token, host string) http.Handler
	mu       sync.Mutex
	settings Settings
	cancel   context.CancelFunc
	done     chan struct{}
	state    atomic.Value
	closed   bool
}

func New(dir string, handler func(string, string) http.Handler) *Manager {
	m := &Manager{dir: dir, handler: handler}
	m.state.Store("disabled")
	return m
}

// NewPanel persists the bot credentials in the panel database and its backups.
func NewPanel(dir string, handler func(string, string) http.Handler, db func() *gorm.DB) *Manager {
	m := New(dir, handler)
	m.db = db
	return m
}

func (m *Manager) loadConfig() ([]byte, bool, error) {
	if m.db != nil {
		var row model.TelegramConfig
		result := m.db().Limit(1).Where("id = ?", 1).Find(&row)
		if result.Error != nil {
			return nil, false, result.Error
		}
		if result.RowsAffected > 0 {
			if len(row.WorkerState) > 0 {
				if err := botstate.Restore(filepath.Join(m.dir, "data"), row.WorkerState); err != nil {
					return nil, false, err
				}
				if err := m.db().Model(&row).UpdateColumn("worker_state", nil).Error; err != nil {
					return nil, false, err
				}
			}
			return row.Payload, false, nil
		}
	}
	data, err := os.ReadFile(filepath.Join(m.dir, "config.json"))
	return data, m.db != nil, err
}

func (m *Manager) Start() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stopLocked()
	m.closed = false
	m.settings = Settings{}
	m.state.Store("disabled")
	data, legacy, err := m.loadConfig()
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var cfg Settings
	if err = json.Unmarshal(data, &cfg); err != nil {
		return errors.New("cannot read Telegram configuration")
	}
	if err = validate(cfg); err != nil {
		return err
	}
	if legacy {
		if err := m.persist(cfg); err != nil {
			return err
		}
		if err := os.Remove(filepath.Join(m.dir, "config.json")); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	m.settings = cfg
	m.startLocked()
	return nil
}

func (m *Manager) Status() Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	cfg := m.settings
	return Status{cfg.Enabled, cfg.AdminID, cfg.Token != "", cfg.WebPanelURL, m.state.Load().(string)}
}

var tokenPattern = regexp.MustCompile(`^[0-9]+:[A-Za-z0-9_-]{20,120}$`)

func validate(cfg Settings) error {
	if cfg.Enabled || cfg.Token != "" {
		if !tokenPattern.MatchString(cfg.Token) {
			return errors.New("invalid BotFather token")
		}
	}
	if cfg.Enabled || cfg.AdminID != "" {
		id, err := strconv.ParseInt(cfg.AdminID, 10, 64)
		if err != nil || id <= 0 {
			return errors.New("enter a positive numeric Telegram admin ID")
		}
	}
	return validateWebPanelURL(cfg.WebPanelURL)
}

func (m *Manager) Save(cfg Settings) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return errors.New("panel is stopping")
	}
	if cfg.Token == "" {
		cfg.Token = m.settings.Token
	}
	if err := validate(cfg); err != nil {
		return err
	}
	if err := os.MkdirAll(m.dir, 0700); err != nil {
		return err
	}
	if err := restrictDirectory(m.dir); err != nil {
		return err
	}
	if err := m.persist(cfg); err != nil {
		return err
	}
	m.stopLocked()
	m.settings = cfg
	m.startLocked()
	return nil
}

func (m *Manager) persist(cfg Settings) error {
	if m.db != nil {
		data, err := json.Marshal(cfg)
		if err != nil {
			return err
		}
		return m.db().Save(&model.TelegramConfig{ID: 1, Payload: data}).Error
	}
	tmp, err := os.CreateTemp(m.dir, ".config-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	err = json.NewEncoder(tmp).Encode(cfg)
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err = os.Rename(tmp.Name(), filepath.Join(m.dir, "config.json")); err != nil {
		return err
	}
	return nil
}

func (m *Manager) startLocked() {
	if !m.settings.Enabled {
		m.state.Store("disabled")
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel
	m.done = make(chan struct{})
	m.state.Store("starting")
	go func(cfg Settings, done chan struct{}) {
		defer close(done)
		m.run(ctx, cfg)
	}(m.settings, m.done)
}

func (m *Manager) stopLocked() {
	if m.cancel != nil {
		m.cancel()
		<-m.done
		m.cancel = nil
	}
}

func (m *Manager) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.closed = true
	m.stopLocked()
}
