package service

import (
	"time"

	"github.com/Sownix21/xS-UI/database/model"
	"gorm.io/gorm"
)

// A configured day is anchored to the month, including after short months.
func nextBillingDate(after time.Time, day int) time.Time {
	date := func(month time.Month) time.Time {
		last := time.Date(after.Year(), month+1, 0, 0, 0, 0, 0, after.Location())
		return time.Date(last.Year(), last.Month(), min(day, last.Day()), 0, 0, 0, 0, after.Location())
	}
	if d := date(after.Month()); d.After(after) {
		return d
	}
	return date(after.Month() + 1)
}

func nextClientReset(tx *gorm.DB, c *model.Client, dt int64) (int64, error) {
	if c.ResetMonthDay == 0 {
		return dt + int64(c.ResetDays)*86400, nil
	}
	var setting model.Setting
	res := tx.Where("key = ?", "timeLocation").Limit(1).Find(&setting)
	if res.Error != nil {
		return 0, res.Error
	}
	if setting.Value == "" {
		setting.Value = defaultValueMap["timeLocation"]
	}
	loc, err := time.LoadLocation(setting.Value)
	if err != nil {
		return 0, err
	}
	return nextBillingDate(time.Unix(dt, 0).In(loc), c.ResetMonthDay).Unix(), nil
}

func initialReset(day int, supplied int64) int64 {
	if day > 0 {
		return 0
	}
	return supplied
}

func prepareMonthlyReset(tx *gorm.DB, c *model.Client) error {
	if !c.AutoReset || c.DelayStart || c.ResetMonthDay == 0 || c.NextReset > 0 {
		return nil
	}
	var err error
	c.NextReset, err = nextClientReset(tx, c, time.Now().Unix())
	return err
}
