package model

import (
	"encoding/json"
	"gorm.io/gorm"
	"net/url"
	"strings"
)

// TelegramConfig is kept outside settings so general settings APIs never return bot credentials.
type TelegramConfig struct {
	ID          uint   `gorm:"primaryKey"`
	Payload     []byte `json:"-"`
	WorkerState []byte `json:"-"`
}

type Setting struct {
	Id    uint   `json:"id" form:"id" gorm:"primaryKey;autoIncrement"`
	Key   string `json:"key" form:"key"`
	Value string `json:"value" form:"value"`
}

type Tls struct {
	Id     uint            `json:"id" form:"id" gorm:"primaryKey;autoIncrement"`
	Name   string          `json:"name" form:"name"`
	Server json.RawMessage `json:"server" form:"server"`
	Client json.RawMessage `json:"client" form:"client"`
}

type User struct {
	Id         uint   `json:"id" form:"id" gorm:"primaryKey;autoIncrement"`
	Username   string `json:"username" form:"username"`
	Password   string `json:"password" form:"password"`
	LastLogins string `json:"lastLogin"`
}

type Client struct {
	ArchivedAt  gorm.DeletedAt `json:"-" gorm:"index"`
	ArchiveHold int64          `json:"-" gorm:"default:0;not null"`
	Id          uint           `json:"id" form:"id" gorm:"primaryKey;autoIncrement"`
	Enable      bool           `json:"enable" form:"enable"`
	Depleted    bool           `json:"-" gorm:"default:false;not null"`
	// Name remains the traffic identity and the address of legacy subscriptions.
	Name               string          `json:"name" form:"name" gorm:"index"`
	PortalKey          string          `json:"-" gorm:"default:'';not null;uniqueIndex:idx_client_portal_key,where:portal_key <> ''"`
	LegacyPortalKey    string          `json:"-" gorm:"default:'';not null;uniqueIndex:idx_client_legacy_portal,where:legacy_portal_key <> ''"`
	PortalURL          string          `json:"portalURL,omitempty" gorm:"-"`
	StorefrontURL      string          `json:"storefrontURL,omitempty" gorm:"-"`
	RenewalMethods     []string        `json:"renewalMethods,omitempty" gorm:"-"`
	SubscriptionToken  string          `json:"-" gorm:"default:'';not null;uniqueIndex:idx_client_sub_token,where:subscription_token <> ''"`
	LegacyLinkDisabled bool            `json:"-" gorm:"default:false;not null"`
	SubscriptionURL    string          `json:"subscriptionURL,omitempty" gorm:"-"`
	SubscriptionMode   string          `json:"subscriptionMode,omitempty" gorm:"-"`
	ResetMonthDay      int             `json:"resetMonthDay" gorm:"default:0;not null"`
	Config             json.RawMessage `json:"config,omitempty" form:"config"`
	Inbounds           json.RawMessage `json:"inbounds" form:"inbounds"`
	Links              json.RawMessage `json:"links,omitempty" form:"links"`
	Volume             int64           `json:"volume" form:"volume"`
	Expiry             int64           `json:"expiry" form:"expiry"`
	Down               int64           `json:"down" form:"down"`
	Up                 int64           `json:"up" form:"up"`
	Desc               string          `json:"desc" form:"desc"`
	Group              string          `json:"group" form:"group"`
	Remark             string          `json:"remark" form:"remark"`

	IPLimit         uint32          `json:"ipLimit" gorm:"default:0;not null"`
	DisabledFormats uint32          `json:"disabledFormats" gorm:"default:0;not null"`
	TelegramQR      []string        `json:"telegramQR,omitempty" gorm:"-"`
	TelegramProxies []string        `json:"telegramProxies,omitempty" gorm:"-"`
	Imports         json.RawMessage `json:"imports,omitempty" gorm:"-"`
	AppCenter       string          `json:"appCenter,omitempty" gorm:"-"`
	DeviceLimit     uint32          `json:"deviceLimit" gorm:"default:0;not null"`
	DeviceStrict    bool            `json:"deviceStrict" gorm:"default:0;not null"`
	UploadMbps      uint32          `json:"uploadMbps" gorm:"default:0;not null"`
	DownloadMbps    uint32          `json:"downloadMbps" gorm:"default:0;not null"`
	ConnectionLimit uint32          `json:"connectionLimit" gorm:"default:0;not null"`

	// Timestamps (unix seconds): creation time and last time the client had traffic
	CreatedAt int64 `json:"createdAt" form:"createdAt" gorm:"default:0;not null"`
	OnlineAt  int64 `json:"onlineAt" form:"onlineAt" gorm:"default:0;not null"`

	// Delay start and periodic reset
	DelayStart bool  `json:"delayStart" form:"delayStart" gorm:"default:false;not null"`
	AutoReset  bool  `json:"autoReset" form:"autoReset" gorm:"default:false;not null"`
	ResetDays  int   `json:"resetDays" form:"resetDays" gorm:"default:0;not null"`
	NextReset  int64 `json:"nextReset" form:"nextReset" gorm:"default:0;not null"`
	TotalUp    int64 `json:"totalUp" form:"totalUp" gorm:"default:0;not null"`
	TotalDown  int64 `json:"totalDown" form:"totalDown" gorm:"default:0;not null"`
}

func (c *Client) SubscriptionAddress(base string) string {
	path := url.PathEscape(c.Name)
	if c.SubscriptionToken != "" {
		path = "t/" + c.SubscriptionToken
	}
	return strings.TrimRight(base, "/") + "/" + path
}

// Distribution stores versioned settings separately from public subscriber data.
type Distribution struct {
	ID      string `gorm:"primaryKey"`
	Payload []byte
}

type Stats struct {
	Id uint64 `json:"id" gorm:"primaryKey;autoIncrement"`
	// date_time sits third in idx_stats_bucket, so that index cannot serve the
	// retention purge, which filters on date_time alone.
	DateTime  int64  `json:"dateTime" gorm:"uniqueIndex:idx_stats_bucket,priority:3;index:idx_stats_date_time"`
	Resource  string `json:"resource" gorm:"uniqueIndex:idx_stats_bucket,priority:1"`
	Tag       string `json:"tag" gorm:"uniqueIndex:idx_stats_bucket,priority:2"`
	Direction bool   `json:"direction" gorm:"uniqueIndex:idx_stats_bucket,priority:4"`
	Traffic   int64  `json:"traffic"`
}

type Changes struct {
	Id       uint64          `json:"id" gorm:"primaryKey;autoIncrement"`
	DateTime int64           `json:"dateTime"`
	Actor    string          `json:"actor"`
	Key      string          `json:"key"`
	Action   string          `json:"action"`
	Obj      json.RawMessage `json:"obj"`
}

type Tokens struct {
	Id     uint   `json:"id" form:"id" gorm:"primaryKey;autoIncrement"`
	Desc   string `json:"desc" form:"desc"`
	Token  string `json:"token" form:"token"`
	Expiry int64  `json:"expiry" form:"expiry"`
	UserId uint   `json:"userId" form:"userId"`
	User   *User  `json:"user" gorm:"foreignKey:UserId;references:Id"`
}
