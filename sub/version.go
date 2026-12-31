package sub

import (
	"fmt"
	"github.com/Sownix21/xS-UI/util"
	"regexp"
	"strconv"
	"strings"
)

// Only the official product's version is evidence of a core version. A
// third-party app may mention sing-box in a comment or use its own numbering.
var nativeAgent = regexp.MustCompile(`(?i)^(?:sing-box|sfa|sfi|sfm|sft)[/ ]v?1\.([0-9]{1,2})(?:\.[0-9]+)?(?:[-+][a-z0-9.\-]+)?(?:\s|$)`)

func singVersion(agent string) int {
	match := nativeAgent.FindStringSubmatch(strings.TrimSpace(agent))
	if match == nil {
		return 0
	}
	minor, _ := strconv.Atoi(match[1])
	return minor
}

// Transform only generated nodes. Never strip a required transport, pin or
// authentication field to force an older client to accept an incompatible node.
func versionedNodes(v int, nodes *[]map[string]any, tags *[]string) error {
	original := len(*nodes)
	kept, names := (*nodes)[:0], (*tags)[:0]
	for i, node := range *nodes {
		if util.IsXHTTP(node) {
			continue
		}
		tls, _ := node["tls"].(map[string]any)
		if v >= 15 {
			if _, legacy := tls["fragment"].(bool); legacy || tls["record_fragment"] != nil {
				if tls["fragment"] == true && tls["record_fragment"] == true {
					return fmt.Errorf("conflicting TLS fragment options")
				}
				switch {
				case tls["record_fragment"] == true:
					tls["fragment"] = "record"
				case tls["fragment"] == true:
					tls["fragment"] = "segment"
				case tls["fragment"] == false:
					delete(tls, "fragment")
				}
				delete(tls, "record_fragment")
			}
		} else if v > 0 && v < 14 {
			if node["type"] == "hysteria2" {
				obfs, _ := node["obfs"].(map[string]any)
				if node["realm"] != nil || obfs["type"] == "gecko" {
					continue
				}
				for _, field := range []string{"hop_interval_max", "bbr_profile", "disable_chrome_parrot", "initial_packet_size", "disable_path_mtu_discovery", "idle_timeout", "keep_alive_period", "max_concurrent_streams"} {
					delete(node, field)
				}
			}
			if node["type"] == "naive" && v < 13 {
				continue
			}
			if tls["spoof"] != "" && tls["spoof"] != nil {
				continue
			}
			for _, field := range []string{"engine", "handshake_timeout", "spoof", "spoof_method"} {
				delete(tls, field)
			}
			if tls["fragment"] == "segment" {
				tls["fragment"] = true
			}
			if tls["fragment"] == "record" {
				delete(tls, "fragment")
				tls["record_fragment"] = true
			}
			if _, unsupported := tls["fragment"].(string); unsupported {
				continue
			}
		}
		kept = append(kept, node)
		names = append(names, (*tags)[i])
	}
	if original > 0 && len(kept) == 0 {
		if v == 0 {
			return fmt.Errorf("no compatible subscription nodes for stock sing-box")
		}
		return fmt.Errorf("no compatible subscription nodes for sing-box 1.%d", v)
	}
	*nodes, *tags = kept, names
	return nil
}

// 1.13 and earlier understand download_detour. Only translate clients
// representable without dropping headers, TLS checks or other constraints.
func legacyDownloads(profile map[string]any) error {
	route, _ := profile["route"].(map[string]any)
	clients := map[string]map[string]any{}
	list, _ := profile["http_clients"].([]any)
	for _, item := range list {
		c, _ := item.(map[string]any)
		if tag, _ := c["tag"].(string); tag != "" {
			clients[tag] = c
		}
	}
	sets, _ := route["rule_set"].([]any)
	for _, item := range sets {
		set, _ := item.(map[string]any)
		if set["type"] != "remote" {
			continue
		}
		ref := set["http_client"]
		if ref == nil && set["download_detour"] == nil {
			ref = route["default_http_client"]
		}
		if ref == nil || ref == "" {
			continue
		}
		client, _ := ref.(map[string]any)
		if tag, ok := ref.(string); ok {
			client = clients[tag]
		}
		if client == nil {
			return fmt.Errorf("unknown rule-set HTTP client for legacy profile")
		}
		for key := range client {
			if key != "tag" && key != "detour" {
				return fmt.Errorf("custom rule-set HTTP client requires sing-box 1.14 or newer")
			}
		}
		if via, _ := client["detour"].(string); via != "" {
			set["download_detour"] = via
		}
		delete(set, "http_client")
	}
	delete(profile, "http_clients")
	delete(route, "default_http_client")
	if cache, ok := profile["experimental"].(map[string]any); ok {
		if file, ok := cache["cache_file"].(map[string]any); ok {
			delete(file, "store_dns")
		}
	}
	return nil
}
