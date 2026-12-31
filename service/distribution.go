package service

import (
	"encoding/json"
	"errors"
	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"gorm.io/gorm"
	"net/url"
	"slices"
	"strings"
	"unicode/utf8"
)

// These bits are persisted in the clients table. Bit 8 is retired. Accept
// older masks without shifting the assignments for Happ and GhostLane.
var formatBits = map[string]uint32{"links": 1, "json": 2, "clash": 4, "happ": 16, "ghostlane": 32}

const AllFormats = 63

type App struct {
	ID, Name, Format                           string
	Enabled, Copy, QR, Open, Recommended, HWID bool
	Rank                                       int
	Downloads                                  map[string]string
	Protocols                                  []string
	Minimum, Guide                             string
}
type Distribution struct {
	Disabled         uint32
	Browser, Profile bool
	Apps             []App
}
type Import struct {
	App
	Index int
	// Group only equivalent subscriptions. Filtered URLs have a separate scope.
	Group             string
	URL, Launch, Code string `json:",omitempty"`
}

func DefaultDistribution() Distribution {
	d := Distribution{Browser: true, Profile: true}
	add := func(id, name, format string, scan bool, download string, systems ...string) {
		a := App{ID: id, Name: name, Format: format, Enabled: true, Copy: !scan, QR: true, Rank: len(d.Apps) + 1, Downloads: map[string]string{}, Protocols: []string{}}
		for _, os := range systems {
			a.Downloads[os] = download
		}
		d.Apps = append(d.Apps, a)
	}
	all := []string{"Android", "iOS", "Windows", "macOS", "Linux"}
	add("links", "Universal", "links", false, "")
	add("json", "JSON", "json", false, "")
	add("clash", "Clash Meta", "clash", false, "https://github.com/clash-verge-rev/clash-verge-rev/releases", "Windows", "macOS", "Linux")
	add("singbox", "sing-box", "json", true, "https://sing-box.sagernet.org/clients/", "Android", "iOS", "macOS")
	add("happ", "Happ", "happ", true, "https://www.happ.su/", all...)
	add("ghostlane", "GhostLane", "ghostlane", true, "")
	add("hiddify", "Hiddify", "json", false, "https://hiddify.com/app/", all...)
	add("v2rayng", "v2rayNG", "links", false, "https://github.com/2dust/v2rayNG/releases", "Android")
	add("streisand", "Streisand", "links", false, "https://apps.apple.com/app/id6450534064", "iOS")
	return d
}
func readDistribution(id string, v any) error {
	return readDistributionDB(database.GetDB(), id, v)
}

func readDistributionDB(db *gorm.DB, id string, v any) error {
	var row model.Distribution
	result := db.Where("id = ?", id).Limit(1).Find(&row)
	if result.Error != nil || result.RowsAffected == 0 {
		return result.Error
	}
	return json.Unmarshal(row.Payload, v)
}
func writeDistribution(id string, v any) error {
	data, e := json.Marshal(v)
	if e != nil {
		return e
	}
	return database.GetDB().Save(&model.Distribution{ID: id, Payload: data}).Error
}
func DistributionSettings() (Distribution, error) {
	var d Distribution
	err := readDistribution("apps", &d)
	if err == nil && d.Apps != nil {
		err = validateDistribution(d)
	}
	if err == nil && d.Apps == nil {
		d = DefaultDistribution()
	}
	return d, err
}
func validateDistribution(d Distribution) error {
	base := DefaultDistribution()
	invalid := errors.New("invalid app settings or download URL")
	if d.Disabled > AllFormats || len(base.Apps) != len(d.Apps) {
		return invalid
	}
	for i, a := range d.Apps {
		b := base.Apps[i]
		// Accept the display name stored by earlier panels without losing policy.
		if a.ID == "json" && a.Name == "sing-box JSON" {
			a.Name = b.Name
			d.Apps[i].Name = b.Name
		}
		if a.ID == "hiddify" && a.Format == "hiddify" {
			a.Format = "json"
			d.Apps[i].Format = a.Format
		}
		if a.ID != b.ID || a.Format != b.Format || a.Name != b.Name || a.Rank < 0 || a.Rank > 999 || a.Downloads == nil || utf8.RuneCountInString(a.Guide) > 4096 || utf8.RuneCountInString(a.Minimum) > 64 || len(a.Protocols) > 48 {
			return invalid
		}
		if i < 2 && a.Open {
			return invalid
		}
		for os, link := range a.Downloads {
			if !slices.Contains([]string{"Android", "iOS", "Windows", "macOS", "Linux"}, os) {
				return invalid
			}
			if link == "" {
				delete(a.Downloads, os)
				continue
			}
			u, e := url.Parse(link)
			if e != nil || len(link) > 2048 || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || strings.ContainsAny(link, "\\ \t\r\n") {
				return invalid
			}
		}
	}
	return nil
}
func SaveDistribution(d Distribution) error {
	if err := validateDistribution(d); err != nil {
		return err
	}
	return writeDistribution("apps", d)
}
func (d Distribution) Allows(c *model.Client, format string) bool {
	bit := formatBits[format]
	return bit != 0 && (d.Disabled|c.DisabledFormats)&bit == 0
}

func Supports(format, proto string) bool {
	if proto == "mtproxy" {
		return false
	}
	if proto == "ssh" {
		return format == "json" || format == "clash"
	}
	switch format {
	case "clash":
		return proto == "mixed" || slices.Contains([]string{"naive", "vless", "vmess", "tuic", "trojan", "socks", "http", "hysteria", "hysteria2", "anytls", "shadowsocks"}, proto)
	case "json":
		return proto != "" && proto != "direct" && proto != "tun" && proto != "redirect" && proto != "tproxy"
	}
	return proto != ""
}
func Assigned(c *model.Client) ([]model.Inbound, error) {
	var ids []uint
	if len(c.Inbounds) == 0 {
		return nil, nil
	}
	if e := json.Unmarshal(c.Inbounds, &ids); e != nil {
		return nil, e
	}
	if len(ids) == 0 {
		return nil, nil
	}
	var rows []model.Inbound
	e := database.GetDB().Select("id,tag,type,enable,out_json,addrs,CASE WHEN type = 'mtproxy' THEN options END AS options").Where("id IN ?", ids).Find(&rows).Error
	return rows, e
}
func Matches(a App, row model.Inbound) bool {
	if a.Format == "json" || a.Format == "clash" && row.Type != "vless" {
		var out struct {
			Transport struct {
				Type string `json:"type"`
			} `json:"transport"`
		}
		if json.Unmarshal(row.OutJson, &out) == nil && (out.Transport.Type == "xhttp" || out.Transport.Type == "splithttp") {
			return false
		}
	}
	return row.Enable && Supports(a.Format, row.Type) && (len(a.Protocols) == 0 || slices.Contains(a.Protocols, row.Type))
}
func (d Distribution) Imports(c *model.Client, address string, rows []model.Inbound) []Import {
	list := []Import{}
	external := hasExternalLinks(c)
	special := slices.ContainsFunc(rows, func(r model.Inbound) bool { return r.Type == "ssh" || r.Type == "mtproxy" })
	for i, a := range d.Apps {
		if !a.Enabled || !d.Allows(c, a.Format) || !(a.Copy || a.QR || a.Open) {
			continue
		}
		requireMatch := len(a.Protocols) > 0 || (a.Format == "json" || a.Format == "clash" || special) && len(rows) > 0 && !external
		if requireMatch && !slices.ContainsFunc(rows, func(r model.Inbound) bool { return ClientMatches(c, a, r) }) {
			continue
		}
		group := a.Format
		u := address + "?format=" + a.Format
		if len(a.Protocols) > 0 {
			u += "&app=" + a.ID
			group += ":" + a.ID
		} else if a.Format == "links" {
			// A bare URL supports auto-detection. Scoped subscriptions still
			// need the explicit format to enforce the app's protocol list.
			u = address
		}
		launch := u
		name := url.PathEscape(c.Name)
		switch a.ID {
		case "singbox":
			launch = "sing-box://import-remote-profile?url=" + url.QueryEscape(u) + "#" + name
		case "happ", "ghostlane":
			launch = a.ID + "://add/" + u
		case "hiddify", "streisand":
			launch = a.ID + "://import/" + u + "#" + name
		case "v2rayng", "clash":
			launch = a.ID + "://install-config?url=" + url.QueryEscape(u) + "&name=" + url.QueryEscape(c.Name)
		}
		entry := Import{App: a, Index: i, Group: group}
		if a.Copy {
			entry.URL = u
		}
		if a.Open {
			entry.Launch = launch
		}
		if a.QR {
			entry.Code = launch
		}
		list = append(list, entry)
	}
	return list
}

func hasExternalLinks(c *model.Client) bool {
	if c == nil {
		return false
	}
	var links []struct {
		Type string `json:"type"`
	}
	if json.Unmarshal(c.Links, &links) != nil {
		return false
	}
	for _, link := range links {
		if link.Type == "external" || link.Type == "sub" {
			return true
		}
	}
	return false
}

func ClientMatches(c *model.Client, a App, r model.Inbound) bool {
	if r.Type == "ssh" {
		var conf struct{ SSH struct{ Password string } }
		if json.Unmarshal(c.Config, &conf) != nil || conf.SSH.Password == "" {
			return false
		}
	}
	return Matches(a, r)
}
