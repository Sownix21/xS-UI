package model

// The bot owns its assignment files. Only the authenticated worker executes commands.
type WorkerJob struct {
	Hours                        int64  `gorm:"-"`
	Days                         int64  `gorm:"-"`
	ID                           string `gorm:"primaryKey"`
	Actor, Action, Target, State string
	UID, Created, Next, Born     int64
	ClientID                     uint
	Attempts                     int
}
type BotContact struct {
	UID                         int64 `gorm:"primaryKey;autoIncrement:false"`
	Username, Language          string
	Last                        int64
	MuteReminders, MutePayments bool
}
