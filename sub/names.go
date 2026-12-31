package sub

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/Sownix21/xS-UI/database/model"
	"github.com/Sownix21/xS-UI/service"
	"github.com/Sownix21/xS-UI/util"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"
)

type naming struct {
	patterns service.NodeNames
	client   *model.Client
	aliases  map[string]string
	order    []string
}

func (n naming) label(tag, protocol string, index int) string {
	c := n.client
	pattern := n.patterns.Match(c.Group, tag)
	if pattern == "" {
		return ""
	}
	name := service.NameVariable.ReplaceAllStringFunc(pattern, func(key string) string {
		switch key {
		case "{USERNAME}":
			return c.Name
		case "{GROUP}":
			return c.Group
		case "{REMARK}":
			return c.Remark
		case "{INBOUND}":
			return tag
		case "{PROTOCOL}":
			return protocol
		case "{INDEX}":
			return strconv.Itoa(index)
		case "{REMAINING}":
			if c.Volume <= 0 {
				return "∞"
			}
			return fmt.Sprintf("%.2f GiB", float64(max(0, c.Volume-c.Down-c.Up))/(1<<30))
		case "{EXPIRY}":
			if c.Expiry <= 0 {
				return "∞"
			}
			return time.Unix(c.Expiry, 0).UTC().Format("2006-01-02")
		}
		return ""
	})
	name = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		if r == ',' {
			return '，'
		} // A comma separates fields in Clash rules.
		return r
	}, name))
	if len([]rune(name)) > 160 {
		name = string([]rune(name)[:160])
	}
	return name
}

// Allocate before ranking so the same node always wins a naming collision.
func (n naming) resolve(taken map[string]bool) map[string]string {
	result := map[string]string{}
	for _, tag := range n.order {
		name := n.aliases[tag]
		if name == "" || name == tag || !taken[tag] {
			continue
		}
		name = uniqueOutboundTag(name, taken)
		result[tag] = name
		taken[name] = true
	}
	return result
}
func (n *naming) record(tag string, outs []map[string]any) {
	if n.client == nil {
		return
	}
	for i, out := range outs {
		key, _ := out["tag"].(string)
		proto, _ := out["type"].(string)
		if name := n.label(tag, proto, i+1); name != "" {
			n.order = append(n.order, key)
			n.aliases[key] = name
		}
	}
}

func linkLabel(uri string) string {
	if raw, ok := strings.CutPrefix(uri, "vmess://"); ok {
		b, err := util.B64StrToByte(raw)
		var v struct {
			Name string `json:"ps"`
		}
		if err == nil && json.Unmarshal(b, &v) == nil {
			return v.Name
		}
	}
	_, fragment, _ := strings.Cut(uri, "#")
	name, _ := url.PathUnescape(fragment)
	return name
}

func renameLink(uri, name string) string {
	if raw, ok := strings.CutPrefix(uri, "vmess://"); ok {
		b, err := util.B64StrToByte(raw)
		var v map[string]any
		if err != nil || json.Unmarshal(b, &v) != nil || v == nil {
			return uri
		}
		v["ps"] = name
		data, _ := json.Marshal(v)
		return "vmess://" + base64.StdEncoding.EncodeToString(data)
	}
	base, _, _ := strings.Cut(uri, "#")
	return base + "#" + url.PathEscape(name)
}
func (n naming) links(links []Link, types map[string]string) {
	if n.patterns.Template == "" && len(n.patterns.Overrides) == 0 {
		return
	}
	labels := make([]string, len(links))
	indices := map[string]int{}
	used := map[string]bool{}
	for i, l := range links {
		if l.Type != "local" {
			used[linkLabel(l.Uri)] = true
			continue
		}
		if types[l.Remark] == "mtproxy" {
			continue
		}
		tag := l.Remark
		indices[tag]++
		proto := types[tag]
		if proto == "mixed" {
			proto, _, _ = strings.Cut(l.Uri, ":")
		}
		labels[i] = n.label(tag, proto, indices[tag])
		if labels[i] == "" {
			used[linkLabel(l.Uri)] = true
		}
	}
	for i, name := range labels {
		if name == "" {
			continue
		}
		name = uniqueOutboundTag(name, used)
		used[name] = true
		links[i].Uri = renameLink(links[i].Uri, name)
	}
}
func replaceName(obj map[string]any, key string, names map[string]string) {
	old, _ := obj[key].(string)
	if name := names[old]; name != "" {
		obj[key] = name
	}
}

// Update only schema references, never credentials, hostnames or headers.
func renameJSON(cfg map[string]any, nodes []map[string]any, names map[string]string) {
	if len(names) == 0 {
		return
	}
	for _, node := range nodes {
		replaceName(node, "tag", names)
		replaceName(node, "detour", names)
		switch list := node["outbounds"].(type) {
		case []string:
			renameList(list, names)
		case *[]string:
			renameList(*list, names)
		}
	}
	var walk func(any)
	walk = func(v any) {
		switch obj := v.(type) {
		case []any:
			for _, e := range obj {
				walk(e)
			}
		case map[string]any:
			for _, key := range []string{"detour", "download_detour", "outbound", "external_ui_download_detour"} {
				replaceName(obj, key, names)
			}
			for k, e := range obj {
				if k != "headers" && k != "extra_headers" {
					walk(e)
				}
			}
		}
	}
	if route, ok := cfg["route"].(map[string]any); ok {
		replaceName(route, "final", names)
	}
	walk(cfg)
}
func renameList(list []string, names map[string]string) {
	for i, s := range list {
		if name := names[s]; name != "" {
			list[i] = name
		}
	}
}
func renameClash(cfg map[string]any, names map[string]string) {
	if len(names) == 0 {
		return
	}
	proxies, _ := cfg["proxies"].([]any)
	for _, p := range proxies {
		proxy, _ := p.(map[string]any)
		replaceName(proxy, "name", names)
		replaceName(proxy, "dialer-proxy", names)
	}
	for _, g := range proxyGroupList(cfg["proxy-groups"]) {
		switch list := g["proxies"].(type) {
		case []string:
			renameList(list, names)
		case []any:
			for i, v := range list {
				if s, ok := v.(string); ok && names[s] != "" {
					list[i] = names[s]
				}
			}
		}
	}
	rules := func(v any) {
		list, _ := v.([]any)
		for i, item := range list {
			rule, ok := item.(string)
			if !ok {
				continue
			}
			parts := strings.Split(rule, ",")
			if len(parts) < 2 || strings.EqualFold(parts[0], "SUB-RULE") {
				continue
			}
			for j := len(parts) - 1; j >= 1; j-- {
				key := strings.TrimSpace(parts[j])
				if strings.EqualFold(key, "no-resolve") || strings.EqualFold(key, "src") {
					continue
				}
				if name := names[key]; name != "" {
					parts[j] = name
					list[i] = strings.Join(parts, ",")
				}
				break
			}
		}
	}
	rules(cfg["rules"])
	subRules, _ := cfg["sub-rules"].(map[string]any)
	for _, v := range subRules {
		rules(v)
	}
}
