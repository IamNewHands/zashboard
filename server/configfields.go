package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
)

type configField struct {
	Path    string   `json:"path"`
	Group   string   `json:"group"`
	Kind    string   `json:"kind"` // bool, int, string, select, list
	Label   string   `json:"label"`
	Options []string `json:"options,omitempty"`
}

var configFieldSchema = []configField{
	{Path: "mode", Group: "基础", Kind: "select", Label: "运行模式", Options: []string{"rule", "global", "direct"}},
	{Path: "log-level", Group: "基础", Kind: "select", Label: "日志级别", Options: []string{"silent", "error", "warning", "info", "debug"}},
	{Path: "mixed-port", Group: "基础", Kind: "int", Label: "混合端口（HTTP+SOCKS）"},
	{Path: "socks-port", Group: "基础", Kind: "int", Label: "SOCKS 端口"},
	{Path: "redir-port", Group: "基础", Kind: "int", Label: "Redir 端口"},
	{Path: "tproxy-port", Group: "基础", Kind: "int", Label: "TProxy 端口"},
	{Path: "allow-lan", Group: "基础", Kind: "bool", Label: "允许局域网连接"},
	{Path: "bind-address", Group: "基础", Kind: "string", Label: "监听地址"},
	{Path: "ipv6", Group: "基础", Kind: "bool", Label: "启用 IPv6"},
	{Path: "geodata-mode", Group: "基础", Kind: "bool", Label: "Geodata 模式"},
	{Path: "tcp-concurrent", Group: "基础", Kind: "bool", Label: "TCP 并发"},
	{Path: "unified-delay", Group: "基础", Kind: "bool", Label: "统一延迟"},
	{Path: "find-process-mode", Group: "基础", Kind: "select", Label: "进程查找模式", Options: []string{"off", "strict", "always"}},
	{Path: "keep-alive-idle", Group: "基础", Kind: "int", Label: "Keep-Alive 空闲（秒）"},
	{Path: "keep-alive-interval", Group: "基础", Kind: "int", Label: "Keep-Alive 间隔（秒）"},
	{Path: "disable-keep-alive", Group: "基础", Kind: "bool", Label: "禁用 Keep-Alive"},
	{Path: "global-client-fingerprint", Group: "基础", Kind: "select", Label: "TLS 客户端指纹", Options: []string{"", "chrome", "firefox", "safari", "ios", "android", "edge", "360", "qq", "random"}},
	{Path: "interface-name", Group: "基础", Kind: "string", Label: "出口网卡"},
	{Path: "routing-mark", Group: "基础", Kind: "int", Label: "路由标记"},
	{Path: "geodata-loader", Group: "基础", Kind: "select", Label: "Geodata 加载器", Options: []string{"standard", "memconservative"}},
	{Path: "geo-auto-update", Group: "基础", Kind: "bool", Label: "自动更新 Geodata"},
	{Path: "geo-update-interval", Group: "基础", Kind: "int", Label: "Geodata 更新间隔（小时）"},
	{Path: "hosts", Group: "基础", Kind: "kv", Label: "Hosts 映射（域名 = IP）"},
	{Path: "external-controller", Group: "基础", Kind: "string", Label: "控制端口"},
	{Path: "external-ui", Group: "基础", Kind: "string", Label: "面板目录"},
	{Path: "external-ui-name", Group: "基础", Kind: "string", Label: "面板名称"},
	{Path: "external-ui-url", Group: "基础", Kind: "string", Label: "面板下载地址"},
	{Path: "skip-auth-prefixes", Group: "基础", Kind: "list", Label: "跳过认证的来源"},
	{Path: "tun.enable", Group: "TUN", Kind: "bool", Label: "TUN 开关"},
	{Path: "tun.stack", Group: "TUN", Kind: "select", Label: "TUN 栈", Options: []string{"gvisor", "system", "mixed"}},
	{Path: "tun.device", Group: "TUN", Kind: "string", Label: "设备名"},
	{Path: "tun.auto-route", Group: "TUN", Kind: "bool", Label: "自动路由"},
	{Path: "tun.auto-detect-interface", Group: "TUN", Kind: "bool", Label: "自动检测出口网卡"},
	{Path: "tun.auto-redirect", Group: "TUN", Kind: "bool", Label: "自动重定向（nft）"},
	{Path: "tun.strict-route", Group: "TUN", Kind: "bool", Label: "严格路由"},
	{Path: "tun.dns-hijack", Group: "TUN", Kind: "list", Label: "DNS 劫持"},
	{Path: "tun.mtu", Group: "TUN", Kind: "int", Label: "MTU"},
	{Path: "tun.route-address", Group: "TUN", Kind: "list", Label: "路由地址"},
	{Path: "tun.route-exclude-address", Group: "TUN", Kind: "list", Label: "路由排除网段"},
	{Path: "tun.gso", Group: "TUN", Kind: "bool", Label: "启用 GSO"},
	{Path: "dns.enable", Group: "DNS", Kind: "bool", Label: "DNS 开关"},
	{Path: "dns.listen", Group: "DNS", Kind: "string", Label: "DNS 监听"},
	{Path: "dns.enhanced-mode", Group: "DNS", Kind: "select", Label: "增强模式", Options: []string{"fake-ip", "redir-host"}},
	{Path: "dns.fake-ip-range", Group: "DNS", Kind: "string", Label: "Fake-IP 网段"},
	{Path: "dns.fake-ip-filter", Group: "DNS", Kind: "list", Label: "Fake-IP 过滤"},
	{Path: "dns.default-nameserver", Group: "DNS", Kind: "list", Label: "默认 DNS"},
	{Path: "dns.nameserver", Group: "DNS", Kind: "list", Label: "DNS 服务器"},
	{Path: "dns.nameserver-policy", Group: "DNS", Kind: "map", Label: "DNS 分流（匹配 = DNS 服务器）"},
	{Path: "dns.proxy-server-nameserver", Group: "DNS", Kind: "list", Label: "代理节点解析用 DNS"},
	{Path: "dns.direct-nameserver", Group: "DNS", Kind: "list", Label: "直连域名解析用 DNS"},
	{Path: "dns.fallback", Group: "DNS", Kind: "list", Label: "Fallback DNS"},
	{Path: "dns.respect-rules", Group: "DNS", Kind: "bool", Label: "DNS 遵循规则分流"},
	{Path: "dns.use-hosts", Group: "DNS", Kind: "bool", Label: "DNS 使用 Hosts"},
	{Path: "dns.cache-algorithm", Group: "DNS", Kind: "select", Label: "DNS 缓存算法", Options: []string{"lru", "arc"}},
	{Path: "dns.fake-ip-ttl", Group: "DNS", Kind: "int", Label: "Fake-IP TTL"},
	{Path: "dns.ipv6", Group: "DNS", Kind: "bool", Label: "DNS IPv6"},
	{Path: "ntp.enable", Group: "NTP", Kind: "bool", Label: "NTP 开关"},
	{Path: "ntp.interval", Group: "NTP", Kind: "int", Label: "同步间隔（分钟）"},
	{Path: "ntp.port", Group: "NTP", Kind: "int", Label: "NTP 端口"},
	{Path: "ntp.server", Group: "NTP", Kind: "string", Label: "NTP 服务器"},
	{Path: "ntp.write-to-system", Group: "NTP", Kind: "bool", Label: "写回系统时间"},
	{Path: "profile.store-fake-ip", Group: "Profile", Kind: "bool", Label: "保存 Fake-IP"},
	{Path: "profile.store-selected", Group: "Profile", Kind: "bool", Label: "保存节点选择"},
	{Path: "sniffer.enable", Group: "Sniffer", Kind: "bool", Label: "嗅探开关"},
	{Path: "sniffer.skip-domain", Group: "Sniffer", Kind: "list", Label: "跳过嗅探的域名"},
	{Path: "sniffer.force-dns-mapping", Group: "Sniffer", Kind: "bool", Label: "强制 DNS 映射"},
	{Path: "sniffer.parse-pure-ip", Group: "Sniffer", Kind: "bool", Label: "解析纯 IP 请求"},
	{Path: "sniffer.override-destination", Group: "Sniffer", Kind: "bool", Label: "覆盖目标地址"},
	{Path: "experimental.quic-go-disable-gso", Group: "Experimental", Kind: "bool", Label: "禁用 QUIC GSO"},
}

var plainScalarRe = regexp.MustCompile(`^[A-Za-z0-9_./@:+*\-]+$`)

func yamlUnquote(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		if u, err := strconv.Unquote(s); err == nil {
			return u
		}
		return s[1 : len(s)-1]
	}
	if len(s) >= 2 && s[0] == '\'' && s[len(s)-1] == '\'' {
		return strings.ReplaceAll(s[1:len(s)-1], "''", "'")
	}
	return s
}

const plainSafeChars = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ._:/@+=-?&%~#()"

func plainSafe(v string) bool {
	for _, r := range v {
		if r >= 128 {
			continue
		}
		if !strings.ContainsRune(plainSafeChars, r) {
			return false
		}
	}
	return true
}

func yamlScalar(v string) string {
	if v == "" {
		return `""`
	}
	if strings.ContainsAny(v, "\n\r\t") {
		return strconv.Quote(v)
	}
	if strings.HasPrefix(v, "#") || strings.Contains(v, " #") || strings.HasSuffix(v, ":") {
		return strconv.Quote(v)
	}
	if strings.HasPrefix(v, "*") || strings.HasPrefix(v, "&") || strings.HasPrefix(v, "!") || strings.HasPrefix(v, "-") || strings.HasPrefix(v, "?") || strings.HasPrefix(v, ":") || strings.HasPrefix(v, "[") || strings.HasPrefix(v, "{") || strings.HasPrefix(v, "'") || strings.HasPrefix(v, "\"") || strings.HasPrefix(v, " ") || strings.HasSuffix(v, " ") {
		return strconv.Quote(v)
	}
	if strings.Contains(v, ": ") {
		return strconv.Quote(v)
	}
	if plainSafe(v) {
		return v
	}
	return strconv.Quote(v)
}

func topKeyIndex(lines []string, key string) int {
	for i, raw := range lines {
		if indentOf(raw) != 0 {
			continue
		}
		t := strings.TrimSpace(raw)
		if strings.HasPrefix(t, key+":") {
			return i
		}
	}
	return -1
}

func findFieldLine(lines []string, path []string) int {
	if len(path) == 1 {
		return topKeyIndex(lines, path[0])
	}
	secStart, secEnd := findSection(lines, path[0])
	if secStart < 0 {
		return -1
	}
	minChild := childIndent(lines, secStart, secEnd)
	if minChild < 0 {
		return -1
	}
	for i := secStart + 1; i < secEnd; i++ {
		raw := strings.TrimRight(lines[i], " \t")
		if strings.TrimSpace(raw) == "" || indentOf(raw) != minChild {
			continue
		}
		if strings.HasPrefix(strings.TrimSpace(raw), path[1]+":") {
			return i
		}
	}
	return -1
}

func getYAMLField(lines []string, path []string, kind string) (string, bool) {
	idx := findFieldLine(lines, path)
	if idx < 0 {
		return "", false
	}
	raw := lines[idx]
	colon := strings.Index(raw, ":")
	rest := strings.TrimSpace(raw[colon+1:])
	if kind == "list" {
		if rest == "" {
			items := []string{}
			keyInd := indentOf(raw)
			for j := idx + 1; j < len(lines); j++ {
				t := strings.TrimSpace(lines[j])
				if t == "" {
					continue
				}
				if indentOf(lines[j]) <= keyInd {
					break
				}
				if strings.HasPrefix(t, "- ") {
					items = append(items, yamlUnquote(strings.TrimSpace(t[2:])))
				} else {
					break
				}
			}
			return strings.Join(items, "\n"), true
		}
		if strings.HasPrefix(rest, "[") && strings.HasSuffix(rest, "]") {
			inner := strings.TrimSpace(rest[1 : len(rest)-1])
			if inner == "" {
				return "", true
			}
			parts := strings.Split(inner, ",")
			items := make([]string, 0, len(parts))
			for _, p := range parts {
				items = append(items, yamlUnquote(strings.TrimSpace(p)))
			}
			return strings.Join(items, "\n"), true
		}
		return yamlUnquote(rest), true
	}
	if kind == "kv" {
		base := indentOf(raw)
		childInd := -1
		for j := idx + 1; j < len(lines); j++ {
			t := strings.TrimSpace(lines[j])
			if t == "" || strings.HasPrefix(t, "#") {
				continue
			}
			if indentOf(lines[j]) <= base {
				break
			}
			if childInd < 0 || indentOf(lines[j]) < childInd {
				childInd = indentOf(lines[j])
			}
		}
		if childInd < 0 {
			return "", true
		}
		entries := []string{}
		for j := idx + 1; j < len(lines); j++ {
			t := strings.TrimSpace(lines[j])
			if t == "" || strings.HasPrefix(t, "#") {
				continue
			}
			ind := indentOf(lines[j])
			if ind <= base {
				break
			}
			if ind != childInd || strings.HasPrefix(t, "- ") {
				continue
			}
			line := lines[j][ind:]
			colon := keyValueColon(line)
			if colon < 0 {
				continue
			}
			key := yamlUnquote(strings.TrimSpace(line[:colon]))
			if key == "" {
				continue
			}
			valRaw, _ := splitYAMLValueComment(line[colon+1:])
			entries = append(entries, key+" = "+yamlUnquote(valRaw))
		}
		return strings.Join(entries, "\n"), true
	}
	if kind == "map" {
		base := indentOf(raw)
		childInd := -1
		for j := idx + 1; j < len(lines); j++ {
			t := strings.TrimSpace(lines[j])
			if t == "" {
				continue
			}
			if indentOf(lines[j]) <= base {
				break
			}
			if childInd < 0 || indentOf(lines[j]) < childInd {
				childInd = indentOf(lines[j])
			}
		}
		if childInd < 0 {
			return "", true
		}
		entries := []string{}
		for j := idx + 1; j < len(lines); j++ {
			t := strings.TrimSpace(lines[j])
			if t == "" {
				continue
			}
			ind := indentOf(lines[j])
			if ind <= base {
				break
			}
			if ind != childInd {
				continue
			}
			line := lines[j][ind:]
			keyPart, inlineVal := "", ""
			if strings.HasSuffix(line, ":") {
				keyPart = strings.TrimSuffix(line, ":")
			} else if c := strings.LastIndex(line, ":"); c >= 0 {
				keyPart = line[:c]
				inlineVal = strings.TrimSpace(line[c+1:])
			} else {
				continue
			}
			key := yamlUnquote(strings.TrimSpace(keyPart))
			vals := []string{}
			if inlineVal != "" {
				for _, p := range strings.Split(inlineVal, ",") {
					if p = strings.TrimSpace(p); p != "" {
						vals = append(vals, yamlUnquote(p))
					}
				}
			} else {
				for k := j + 1; k < len(lines); k++ {
					u := strings.TrimSpace(lines[k])
					if u == "" {
						continue
					}
					if indentOf(lines[k]) <= childInd {
						break
					}
					if strings.HasPrefix(u, "- ") {
						vals = append(vals, yamlUnquote(strings.TrimSpace(u[2:])))
					}
				}
			}
			entries = append(entries, key+" = "+strings.Join(vals, ", "))
		}
		return strings.Join(entries, "\n"), true
	}
	return yamlUnquote(rest), true
}

func yamlQuoteKey(k string) string {
	return "'" + strings.ReplaceAll(k, "'", "''") + "'"
}

// splitMapEntry parses a "matcher = server1, server2" line.
func splitMapEntry(line string) (string, []string, bool) {
	line = strings.TrimSpace(line)
	if line == "" {
		return "", nil, false
	}
	var key, rest string
	if i := strings.Index(line, " = "); i >= 0 {
		key, rest = strings.TrimSpace(line[:i]), line[i+3:]
	} else if i := strings.Index(line, "="); i >= 0 {
		key, rest = strings.TrimSpace(line[:i]), line[i+1:]
	} else {
		return "", nil, false
	}
	if key == "" {
		return "", nil, false
	}
	vals := []string{}
	for _, p := range strings.Split(rest, ",") {
		if p = strings.TrimSpace(p); p != "" {
			vals = append(vals, p)
		}
	}
	return key, vals, true
}

func setYAMLField(lines []string, path []string, kind, value string) []string {
	idx := findFieldLine(lines, path)
	key := path[len(path)-1]
	var keyIndent int
	if idx >= 0 {
		keyIndent = indentOf(lines[idx])
	} else if len(path) == 2 {
		secStart, secEnd := findSection(lines, path[0])
		if secStart >= 0 {
			keyIndent = childIndent(lines, secStart, secEnd)
			if keyIndent < 0 {
				keyIndent = 4
			}
		} else {
			keyIndent = 4
		}
	}
	pad := strings.Repeat(" ", keyIndent)
	var block []string
	if kind == "list" {
		items := []string{}
		for _, line := range strings.Split(value, "\n") {
			line = strings.TrimSpace(line)
			if line != "" {
				items = append(items, line)
			}
		}
		block = append(block, pad+key+":")
		listIndent := keyIndent + 4
		if idx >= 0 {
			for j := idx + 1; j < len(lines); j++ {
				t := strings.TrimSpace(lines[j])
				if t == "" {
					continue
				}
				if indentOf(lines[j]) <= keyIndent {
					break
				}
				if strings.HasPrefix(t, "- ") {
					listIndent = indentOf(lines[j])
					break
				}
				break
			}
		}
		itemPad := strings.Repeat(" ", listIndent)
		for _, it := range items {
			block = append(block, itemPad+"- "+yamlScalar(it))
		}
	} else if kind == "map" {
		block = append(block, pad+key+":")
		childPad := strings.Repeat(" ", keyIndent+4)
		listPad := strings.Repeat(" ", keyIndent+8)
		for _, raw := range strings.Split(value, "\n") {
			k, vals, ok := splitMapEntry(raw)
			if !ok {
				continue
			}
			block = append(block, childPad+yamlQuoteKey(k)+":")
			for _, v := range vals {
				block = append(block, listPad+"- "+yamlScalar(v))
			}
		}
	} else if kind == "kv" {
		entries := [][2]string{}
		for _, raw := range strings.Split(value, "\n") {
			if strings.TrimSpace(raw) == "" {
				continue
			}
			if k, v, ok := splitKVEntry(raw); ok {
				entries = append(entries, [2]string{k, v})
			}
		}
		if len(entries) == 0 {
			block = []string{pad + key + ": {}"}
		} else {
			block = append(block, pad+key+":")
			childPad := strings.Repeat(" ", keyIndent+4)
			for _, e := range entries {
				block = append(block, childPad+yamlQuoteKey(e[0])+": "+yamlScalar(e[1]))
			}
		}
	} else {
		block = []string{pad + key + ": " + yamlScalar(value)}
	}
	if idx >= 0 {
		end := idx + 1
		if kind == "list" || kind == "map" || kind == "kv" {
			for end < len(lines) {
				t := strings.TrimSpace(lines[end])
				if t == "" {
					end++
					continue
				}
				if indentOf(lines[end]) <= keyIndent {
					break
				}
				end++
			}
			for end > idx+1 && strings.TrimSpace(lines[end-1]) == "" {
				end--
			}
		}
		out := make([]string, 0, len(lines)-(end-idx)+len(block))
		out = append(out, lines[:idx]...)
		out = append(out, block...)
		out = append(out, lines[end:]...)
		return out
	}
	if len(path) == 1 {
		out := append([]string{}, lines...)
		for len(out) > 0 && strings.TrimSpace(out[len(out)-1]) == "" {
			out = out[:len(out)-1]
		}
		out = append(out, block...)
		out = append(out, "")
		return out
	}
	secStart, secEnd := findSection(lines, path[0])
	if secStart < 0 {
		out := append([]string{}, lines...)
		for len(out) > 0 && strings.TrimSpace(out[len(out)-1]) == "" {
			out = out[:len(out)-1]
		}
		out = append(out, path[0]+":")
		out = append(out, block...)
		out = append(out, "")
		return out
	}
	insertAt := secEnd
	for insertAt > secStart+1 && strings.TrimSpace(lines[insertAt-1]) == "" {
		insertAt--
	}
	out := make([]string, 0, len(lines)+len(block))
	out = append(out, lines[:insertAt]...)
	out = append(out, block...)
	out = append(out, lines[insertAt:]...)
	return out
}

func splitKVEntry(line string) (string, string, bool) {
	line = strings.TrimSpace(line)
	if line == "" {
		return "", "", false
	}
	i := strings.Index(line, "=")
	if i <= 0 {
		return "", "", false
	}
	k := strings.TrimSpace(line[:i])
	v := strings.TrimSpace(line[i+1:])
	if k == "" || v == "" || strings.ContainsAny(k, "\r\n") || strings.ContainsAny(v, "\r\n") {
		return "", "", false
	}
	return k, v, true
}

func normalizeConfigFieldValue(f configField, v string) (string, error) {
	v = strings.TrimSpace(v)
	switch f.Kind {
	case "bool":
		if v == "true" || v == "false" {
			return v, nil
		}
		return "", fmt.Errorf("%s: expected true or false", f.Path)
	case "int":
		if v == "" {
			return "", fmt.Errorf("%s: expected a number", f.Path)
		}
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return "", fmt.Errorf("%s: expected a non-negative integer", f.Path)
		}
		return strconv.Itoa(n), nil
	case "select":
		for _, o := range f.Options {
			if v == o {
				return v, nil
			}
		}
		return "", fmt.Errorf("%s: %q is not one of %s", f.Path, v, strings.Join(f.Options, "/"))
	case "list":
		items := []string{}
		for _, line := range strings.Split(v, "\n") {
			line = strings.TrimSpace(line)
			if line != "" {
				items = append(items, line)
			}
		}
		return strings.Join(items, "\n"), nil
	case "kv":
		entries := []string{}
		for _, line := range strings.Split(v, "\n") {
			if strings.TrimSpace(line) == "" {
				continue
			}
			k, val, ok := splitKVEntry(line)
			if !ok {
				return "", fmt.Errorf("%s: expected 'host = ip or hostname', got %q", f.Path, strings.TrimSpace(line))
			}
			entries = append(entries, k+" = "+val)
		}
		return strings.Join(entries, "\n"), nil
	case "map":
		entries := []string{}
		for _, line := range strings.Split(v, "\n") {
			if strings.TrimSpace(line) == "" {
				continue
			}
			k, vals, ok := splitMapEntry(line)
			if !ok {
				return "", fmt.Errorf("%s: expected 'matcher = server1, server2', got %q", f.Path, strings.TrimSpace(line))
			}
			entries = append(entries, k+" = "+strings.Join(vals, ", "))
		}
		return strings.Join(entries, "\n"), nil
	}
	if v == "" {
		return "", fmt.Errorf("%s: value is empty", f.Path)
	}
	return v, nil
}

func (s *Server) configFieldList() []map[string]any {
	cfg, err := s.readConfigText()
	if err != nil {
		return []map[string]any{}
	}
	lines := configLines(cfg)
	out := make([]map[string]any, 0, len(configFieldSchema))
	for _, f := range configFieldSchema {
		v, ok := getYAMLField(lines, strings.Split(f.Path, "."), f.Kind)
		if !ok && f.Kind == "bool" {
			v = "false"
		}
		item := map[string]any{"path": f.Path, "group": f.Group, "kind": f.Kind, "label": f.Label, "value": v}
		if len(f.Options) > 0 {
			item["options"] = f.Options
		}
		out = append(out, item)
	}
	return out
}

// nikkiMixinActive reports whether the Nikki package generates a mixin on top of the
// profile. When it does, the core-level keys it emits win over the profile file.
func nikkiMixinActive() bool {
	for _, p := range []string{"/etc/nikki/ucode/mixin.uc", "/etc/nikki/scripts/include.sh"} {
		if _, err := os.Stat(p); err == nil {
			return true
		}
	}
	return false
}

func (s *Server) handleConfigFieldsGet(w http.ResponseWriter, r *http.Request) {
	s.writeJSON(w, 200, map[string]any{"fields": s.configFieldList(), "providers": s.providerList(), "mixin": nikkiMixinActive()})
}

func (s *Server) handleConfigFieldsPut(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Values    map[string]string
		Reload    bool
		Providers *providerChanges
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		s.fail(w, 400, "bad body: "+err.Error())
		return
	}
	cfg, err := s.readConfigText()
	if err != nil {
		s.fail(w, 500, "read config failed: "+err.Error())
		return
	}
	lines := configLines(cfg)
	changed := false
	for _, f := range configFieldSchema {
		raw, ok := req.Values[f.Path]
		if !ok {
			continue
		}
		cur, present := getYAMLField(lines, strings.Split(f.Path, "."), f.Kind)
		if !present && strings.TrimSpace(raw) == "" {
			continue
		}
		if !present && f.Kind == "bool" && strings.TrimSpace(raw) == "false" {
			continue
		}
		v, verr := normalizeConfigFieldValue(f, raw)
		if verr != nil {
			s.fail(w, 400, verr.Error())
			return
		}
		if present && cur == v {
			continue
		}
		lines = setYAMLField(lines, strings.Split(f.Path, "."), f.Kind, v)
		changed = true
	}
	if req.Providers != nil {
		pLines, pChanged, perr := applyProviderChanges(lines, *req.Providers)
		if perr != nil {
			s.fail(w, 400, perr.Error())
			return
		}
		if pChanged {
			lines = pLines
			changed = true
		}
	}
	providers := parseProxyProviders(lines)
	if !changed {
		s.writeJSON(w, 200, map[string]any{"ok": true, "changed": false, "fields": s.configFieldList(), "providers": providers, "mixin": nikkiMixinActive()})
		return
	}
	next := strings.Join(lines, "\n")
	backup, vout, cerr := s.commitConfig(next)
	if cerr != nil {
		if backup == "" {
			s.writeJSON(w, 422, map[string]any{"ok": false, "stage": "validate", "output": vout})
			return
		}
		s.fail(w, 500, "write config failed: "+cerr.Error())
		return
	}
	resp := map[string]any{"ok": true, "changed": true, "backup": backup, "validate": vout, "fields": s.configFieldList(), "providers": providers, "mixin": nikkiMixinActive()}
	if req.Reload {
		code, body := s.hotReload()
		resp["reload"] = map[string]any{"mode": "hot", "status": code, "output": body}
	}
	s.writeJSON(w, 200, resp)
}
