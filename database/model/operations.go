package model

type Device struct {
	ID                     uint
	ClientID               uint   `gorm:"uniqueIndex:device_owner"`
	Born                   int64  `gorm:"uniqueIndex:device_owner"`
	Digest                 string `json:"-" gorm:"uniqueIndex:device_owner"`
	Label, System, App, IP string
	First, Last            int64
	Fetches, ChangedAt     int64 `gorm:"default:0;not null"`
}
type Event struct {
	ID           uint
	Created      int64 `gorm:"index"`
	Kind, Detail string
	Sent         bool
	Attempts     int
	Next         int64
}
type Factor struct {
	User             string `gorm:"primaryKey"`
	Secret, Recovery string `json:"-"`
	Last             int64
}
type LoginRecord struct {
	ID                   string `gorm:"primaryKey"`
	User, IP, Agent      string
	Start, Seen, Expires int64
}

// IPPenalty survives core restarts. Source is a per-client network digest.
type IPPenalty struct {
	ID       uint
	ClientID uint `gorm:"index"`
	Born     int64
	Cap      uint32
	Source   string `json:"-"`
	At       int64  `gorm:"index"`
	Until    int64
	Strike   int
}

type Ban struct {
	Address string `gorm:"primaryKey"`
	Until   int64
}
type Deposit struct {
	ID              uint
	Key             string `json:"-" gorm:"uniqueIndex"`
	Amount, Created int64
	Invoice, Result string
}
type Renewal struct {
	ClientID         uint `gorm:"primaryKey"`
	Born             int64
	Plan             string
	Last, Next       int64
	Status, Notified string
}
type Refund struct {
	ID                                      string `gorm:"primaryKey"`
	Invoice, Actor, Mode, Reason, Reference string
	Amount, Created                         int64
}
