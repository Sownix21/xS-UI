package service

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"time"

	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"gorm.io/gorm"
)

const trialKey = "_webListenerTrial"
const trialDuration = 3 * time.Minute

var listenerKeys = []string{"webListen", "webPort", "webPath", "webDomain", "webCertFile", "webKeyFile", "webURI"}

type ListenerTrial struct {
	ID        string `json:"id"`
	ExpiresAt int64  `json:"expiresAt"`
}

type trialRecord struct {
	ListenerTrial
	Previous map[string]string `json:"previous"`
}

func readTrial(tx *gorm.DB) (trialRecord, error) {
	var row model.Setting
	var trial trialRecord
	result := tx.Where("key = ?", trialKey).Limit(1).Find(&row)
	if result.Error != nil || result.RowsAffected == 0 {
		return trial, result.Error
	}
	err := json.Unmarshal([]byte(row.Value), &trial)
	return trial, err
}

func writeTrial(tx *gorm.DB, trial trialRecord) error {
	value, err := json.Marshal(trial)
	if err != nil {
		return err
	}
	return tx.Where(model.Setting{Key: trialKey}).Assign(model.Setting{Value: string(value)}).FirstOrCreate(&model.Setting{}).Error
}

func listenerValues(tx *gorm.DB) (map[string]string, error) {
	var rows []model.Setting
	if err := tx.Where("key IN ?", listenerKeys).Find(&rows).Error; err != nil {
		return nil, err
	}
	values := make(map[string]string, len(listenerKeys))
	for _, k := range listenerKeys {
		values[k] = defaultValueMap[k]
	}
	for _, r := range rows {
		values[r.Key] = r.Value
	}
	return values, nil
}

func stageListenerChanges(tx *gorm.DB, before map[string]string) error {
	after, err := listenerValues(tx)
	if err != nil {
		return err
	}
	for _, k := range listenerKeys {
		if before[k] == after[k] {
			continue
		}
		trial, err := readTrial(tx)
		if err != nil {
			return err
		}
		if trial.ExpiresAt != 0 {
			return errors.New("confirm the active listener change before editing it again")
		}
		if trial.Previous != nil {
			return nil
		}
		return writeTrial(tx, trialRecord{Previous: before})
	}
	return nil
}

func CurrentListenerTrial() (ListenerTrial, error) {
	t, err := readTrial(database.GetDB())
	return t.ListenerTrial, err
}

// Called after the old HTTP server is stopped and before opening the new listener.
func ArmListenerTrial() (int64, error) {
	var deadline int64
	err := database.GetDB().Transaction(func(tx *gorm.DB) error {
		t, err := readTrial(tx)
		if err != nil || t.Previous == nil {
			return err
		}
		if t.ExpiresAt == 0 {
			values, err := listenerValues(tx)
			if err != nil {
				return err
			}
			changed := false
			for _, k := range listenerKeys {
				if values[k] != t.Previous[k] {
					changed = true
					break
				}
			}
			if !changed {
				return tx.Where("key = ?", trialKey).Delete(&model.Setting{}).Error
			}
			t.ID = rand.Text()
			t.ExpiresAt = time.Now().Add(trialDuration).Unix()
			if err := writeTrial(tx, t); err != nil {
				return err
			}
		}
		deadline = t.ExpiresAt
		return nil
	})
	return deadline, err
}

func ConfirmListenerTrial(id string) error {
	return database.GetDB().Transaction(func(tx *gorm.DB) error {
		t, err := readTrial(tx)
		if err != nil {
			return err
		}
		if id == "" || id != t.ID || t.ExpiresAt <= time.Now().Unix() {
			return errors.New("listener confirmation has expired")
		}
		return tx.Where("key = ?", trialKey).Delete(&model.Setting{}).Error
	})
}

// A cold start also restores any trial interrupted by a process or host restart.
func RestoreListenerTrial(interrupted bool) (bool, error) {
	restored := false
	err := database.GetDB().Transaction(func(tx *gorm.DB) error {
		t, err := readTrial(tx)
		if err != nil || t.ExpiresAt == 0 {
			return err
		}
		if !interrupted && time.Now().Unix() < t.ExpiresAt {
			return nil
		}
		for _, k := range listenerKeys {
			if err := tx.Where(model.Setting{Key: k}).Assign(model.Setting{Value: t.Previous[k]}).FirstOrCreate(&model.Setting{}).Error; err != nil {
				return err
			}
		}
		restored = true
		return tx.Where("key = ?", trialKey).Delete(&model.Setting{}).Error
	})
	return restored && err == nil, err
}
