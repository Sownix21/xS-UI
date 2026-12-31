package util

import (
	"encoding/json"
	"net/url"
)

// Export only options needed by a peer. Never distribute proxy trust settings,
// listener limits or a separately configured download server's credentials.
var xhttpKeys = map[string]string{
	"host": "host", "path": "path", "mode": "mode", "headers": "headers",
	"x_padding_bytes": "xPaddingBytes", "x_padding_obfs_mode": "xPaddingObfsMode",
	"x_padding_method": "xPaddingMethod", "x_padding_placement": "xPaddingPlacement",
	"x_padding_key": "xPaddingKey", "x_padding_header": "xPaddingHeader",
	"no_grpc_header": "noGRPCHeader", "sc_max_each_post_bytes": "scMaxEachPostBytes",
	"sc_min_posts_interval_ms": "scMinPostsIntervalMs", "uplink_http_method": "uplinkHTTPMethod",
	"session_placement": "sessionIDPlacement", "session_key": "sessionIDKey",
	"session_id_table": "sessionIDTable", "session_id_length": "sessionIDLength",
	"seq_key": "seqKey", "seq_placement": "seqPlacement",
	"uplink_data_key": "uplinkDataKey", "uplink_data_placement": "uplinkDataPlacement",
	"uplink_chunk_size": "uplinkChunkSize",
}
var xmuxKeys = map[string]string{
	"max_concurrency": "maxConcurrency", "max_connections": "maxConnections", "c_max_reuse_times": "cMaxReuseTimes",
	"h_max_request_times": "hMaxRequestTimes", "h_max_reusable_secs": "hMaxReusableSecs", "h_keep_alive_period": "hKeepAlivePeriod",
}

func IsXHTTP(node map[string]any) bool {
	tr, _ := node["transport"].(map[string]any)
	return tr["type"] == "xhttp" || tr["type"] == "splithttp"
}

func peerTransport(v any) any {
	tr, ok := v.(map[string]any)
	if !ok || tr["type"] != "xhttp" && tr["type"] != "splithttp" {
		return v
	}
	out := map[string]any{"type": "xhttp"}
	for key := range xhttpKeys {
		if val := tr[key]; val != nil {
			out[key] = val
		}
	}
	if val := tr["xmux"]; val != nil {
		out["xmux"] = val
	}
	return out
}

func XHTTPExtra(tr map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range xhttpKeys {
		if k == "host" || k == "path" || k == "mode" {
			continue
		}
		if val := tr[k]; val != nil {
			out[v] = val
		}
	}
	if xm, ok := tr["xmux"].(map[string]any); ok {
		pool := map[string]any{}
		for k, v := range xmuxKeys {
			if val := xm[k]; val != nil {
				pool[v] = val
			}
		}
		if len(pool) > 0 {
			out["xmux"] = pool
		}
	}
	return out
}

func xhttpParams(tr map[string]any) []LinkParam {
	params := []LinkParam{{"type", "xhttp"}}
	for _, k := range []string{"host", "path", "mode"} {
		if s, _ := tr[k].(string); s != "" {
			params = append(params, LinkParam{k, s})
		}
	}
	if extra := XHTTPExtra(tr); len(extra) > 0 {
		if b, err := json.Marshal(extra); err == nil {
			params = append(params, LinkParam{"extra", string(b)})
		}
	}
	return params
}
func xhttpTransport(q url.Values) map[string]any {
	out := map[string]any{"type": "xhttp"}
	var extra map[string]any
	if json.Unmarshal([]byte(q.Get("extra")), &extra) == nil {
		for k, v := range xhttpKeys {
			if val := extra[v]; val != nil {
				out[k] = val
			}
		}
		if xm, ok := extra["xmux"].(map[string]any); ok {
			pool := map[string]any{}
			for k, v := range xmuxKeys {
				if val := xm[v]; val != nil {
					pool[k] = val
				}
			}
			out["xmux"] = pool
		}
	}
	for _, k := range []string{"host", "path", "mode"} {
		if q.Has(k) {
			out[k] = q.Get(k)
		}
	}
	return out
}
