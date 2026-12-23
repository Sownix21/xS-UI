package model

// PaymentSettings is private. Only the server projects eligible offers into a portal.
type PaymentSettings struct {
	ID      uint `gorm:"primaryKey"`
	Payload []byte
}

// Invoice records the offer at checkout. WalletDelta is posted once, in the
// same transaction as delivery. Wallet entries are always integer toman. Manual invoices snapshot their currency.
type Invoice struct {
	// Remember only the state dismissed by the admin. A later refund or
	// settlement becomes visible again without altering the ledger.
	DashboardHiddenState                                   string `gorm:"default:'';not null" json:"-"`
	AssignmentDone                                         bool   `gorm:"default:false;not null"`
	HoldDelivery                                           bool   `gorm:"default:false;not null"`
	ReleasedBy                                             string `gorm:"default:'';not null"`
	Origin, Currency, Proof, Instructions, IBAN            string `gorm:"default:'';not null"`
	KeepQuota                                              bool   `gorm:"default:false;not null"`
	BuyerNotice, AdminNotice                               string `gorm:"default:'';not null" json:"-"`
	NoticeAttempts                                         int    `gorm:"default:0;not null"`
	NoticeAfter, Submitted                                 int64  `gorm:"default:0;not null"`
	PreviousExpiry, NextExpiry, PreviousVolume, NextVolume int64  `gorm:"default:0;not null"`
	RefundPending                                          string `gorm:"default:'';not null"`
	Guest                                                  string `gorm:"index" json:"-"`
	Plan                                                   string
	ReceiptDigest                                          *string `gorm:"uniqueIndex" json:"-"`
	Visual                                                 string  `json:"-"`
	Similar                                                string
	Refunded                                               int64 `gorm:"default:0;not null"`
	NextRetry                                              int64 `gorm:"default:0;not null"`
	FailureCode                                            string
	Verification                                           string `json:"-"`
	Failures                                               int    `gorm:"default:0;not null"`
	ID                                                     string `gorm:"primaryKey"`
	ClientID                                               uint   `gorm:"index:idx_buyer"`
	ClientCreated                                          int64  `gorm:"index:idx_buyer"`
	Name                                                   string
	CreatedAt                                              int64
	Expires                                                int64
	State                                                  string `gorm:"index"`
	Method                                                 string
	Title                                                  string
	Amount                                                 int64
	Days                                                   int64
	GiB                                                    int64
	TopUp                                                  bool
	Reward                                                 int64
	WalletDelta                                            int64
	Card                                                   string
	Holder                                                 string
	Claim                                                  string
	Renew                                                  bool
	InboundIDs                                             string
	IssuedID                                               uint
	IssuedAt                                               int64
	PaymentURL                                             string
	ProviderRef                                            string
	ProviderHash                                           string
	Callback                                               string `json:"-" gorm:"index"`
	Units                                                  int64
	Address                                                string
	Checked                                                int64
	TxHash                                                 string
	Hint                                                   string
	SMSMatch                                               bool
	Receipt                                                []byte `json:"-"`
	HasReceipt                                             bool
	TelegramID                                             int64
	Notified                                               string
	Sync                                                   bool
	PaidRef                                                *string `gorm:"uniqueIndex"`
	// A bank reference is entered by the operator after checking the deposit.
	BankRef  *string `gorm:"uniqueIndex"`
	Reviewer string
	Closed   int64
}
