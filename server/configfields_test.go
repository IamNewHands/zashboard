package main

import (
	"strings"
	"testing"
)

const testConfig = `mode: rule
log-level: warning
allow-lan: true
bind-address: '*'
dns:
    enable: true
    listen: 0.0.0.0:1053
    enhanced-mode: fake-ip
    nameserver:
        - https://dns.alidns.com/dns-query
        - https://doh.pub/dns-query
tun:
  enable: true
  stack: gvisor
  dns-hijack:
    - any:53
  mtu: 1400
sniffer:
    enable: true
`

func TestGetYAMLField(t *testing.T) {
	lines := configLines(testConfig)
	cases := []struct{ path, kind, want string }{
		{"mode", "select", "rule"},
		{"allow-lan", "bool", "true"},
		{"bind-address", "string", "*"},
		{"tun.stack", "select", "gvisor"},
		{"tun.mtu", "int", "1400"},
		{"tun.dns-hijack", "list", "any:53"},
		{"dns.nameserver", "list", "https://dns.alidns.com/dns-query\nhttps://doh.pub/dns-query"},
	}
	for _, c := range cases {
		got, ok := getYAMLField(lines, strings.Split(c.path, "."), c.kind)
		if !ok || got != c.want {
			t.Fatalf("%s: got %q ok=%v, want %q", c.path, got, ok, c.want)
		}
	}
	if _, ok := getYAMLField(lines, strings.Split("socks-port", "."), "int"); ok {
		t.Fatal("socks-port should be absent")
	}
}

func TestSetYAMLField(t *testing.T) {
	lines := configLines(testConfig)
	lines = setYAMLField(lines, strings.Split("mode", "."), "select", "global")
	lines = setYAMLField(lines, strings.Split("tun.stack", "."), "select", "system")
	lines = setYAMLField(lines, strings.Split("tun.mtu", "."), "int", "1500")
	lines = setYAMLField(lines, strings.Split("tun.dns-hijack", "."), "list", "any:53\n198.18.0.1:53")
	lines = setYAMLField(lines, strings.Split("dns.nameserver", "."), "list", "1.1.1.1\n8.8.8.8")
	lines = setYAMLField(lines, strings.Split("socks-port", "."), "int", "7891")
	lines = setYAMLField(lines, strings.Split("ntp.enable", "."), "bool", "true")
	lines = setYAMLField(lines, strings.Split("bind-address", "."), "string", "*")
	out := strings.Join(lines, "\n")
	if !strings.HasPrefix(out, "mode: global\n") {
		t.Fatalf("mode not replaced:\n%s", out)
	}
	if !strings.Contains(out, "  stack: system\n") || !strings.Contains(out, "  mtu: 1500\n") {
		t.Fatalf("tun scalars not replaced:\n%s", out)
	}
	if !strings.Contains(out, "    - any:53\n    - 198.18.0.1:53\n") {
		t.Fatalf("tun list not replaced:\n%s", out)
	}
	if strings.Contains(out, "dns.alidns.com") {
		t.Fatalf("old dns list items left behind:\n%s", out)
	}
	if !strings.Contains(out, "\nsocks-port: 7891\n") {
		t.Fatalf("missing top-level key not inserted:\n%s", out)
	}
	if !strings.Contains(out, "ntp:\n    enable: true\n") {
		t.Fatalf("missing section not inserted:\n%s", out)
	}
	if !strings.Contains(out, "bind-address: \"*\"\n") {
		t.Fatalf("bind-address changed unexpectedly:\n%s", out)
	}
	// idempotent: setting the same value again keeps the text identical
	again := setYAMLField(configLines(out), strings.Split("tun.dns-hijack", "."), "list", "any:53\n198.18.0.1:53")
	if strings.Join(again, "\n") != out {
		t.Fatal("list rewrite is not idempotent")
	}
}

const testMapConfig = `dns:
    enable: true
    nameserver:
        - https://dns.alidns.com/dns-query
    nameserver-policy:
        'geosite:geolocation-!cn':
            - https://dns.google/dns-query#默认代理
            - https://cloudflare-dns.com/dns-query#默认代理
        'geosite:cn':
            - https://dns.alidns.com/dns-query
    proxy-server-nameserver:
        - https://dns.alidns.com/dns-query
`

func TestMapField(t *testing.T) {
	lines := configLines(testMapConfig)
	got, ok := getYAMLField(lines, []string{"dns", "nameserver-policy"}, "map")
	want := "geosite:geolocation-!cn = https://dns.google/dns-query#默认代理, https://cloudflare-dns.com/dns-query#默认代理\ngeosite:cn = https://dns.alidns.com/dns-query"
	if !ok || got != want {
		t.Fatalf("get map: %q ok=%v", got, ok)
	}
	lines2 := setYAMLField(lines, []string{"dns", "nameserver-policy"}, "map", "geosite:cn = https://dns.alidns.com/dns-query\n+.google.com = 1.1.1.1, 8.8.8.8")
	got2, ok2 := getYAMLField(lines2, []string{"dns", "nameserver-policy"}, "map")
	if !ok2 || got2 != "geosite:cn = https://dns.alidns.com/dns-query\n+.google.com = 1.1.1.1, 8.8.8.8" {
		t.Fatalf("round trip: %q", got2)
	}
	joined := strings.Join(lines2, "\n")
	if !strings.Contains(joined, "    proxy-server-nameserver:\n        - https://dns.alidns.com/dns-query") {
		t.Fatalf("neighbour keys damaged:\n%s", joined)
	}
	if strings.Contains(joined, "geolocation-!cn") {
		t.Fatalf("old entry left behind:\n%s", joined)
	}
	if v, err := normalizeConfigFieldValue(configField{Path: "x", Kind: "map"}, " geosite:cn = a , b \n"); err != nil || v != "geosite:cn = a, b" {
		t.Fatalf("normalize: %q %v", v, err)
	}
	if _, err := normalizeConfigFieldValue(configField{Path: "x", Kind: "map"}, "no-separator"); err == nil {
		t.Fatal("expected error for missing separator")
	}
}
func TestYAMLUnquoteAndScalar(t *testing.T) {
	if got := yamlUnquote(`"123456"`); got != "123456" {
		t.Fatalf("unquote double: %q", got)
	}
	if got := yamlUnquote(`'*'`); got != "*" {
		t.Fatalf("unquote single: %q", got)
	}
	if got := yamlUnquote("plain"); got != "plain" {
		t.Fatalf("unquote plain: %q", got)
	}
	if got := yamlScalar("*"); got != `"*"` {
		t.Fatalf("scalar star: %q", got)
	}
	if got := yamlScalar("https://dns.alidns.com/dns-query"); got != "https://dns.alidns.com/dns-query" {
		t.Fatalf("scalar url: %q", got)
	}
	if got := yamlScalar("https://dns.google/dns-query#默认代理"); got != "https://dns.google/dns-query#默认代理" {
		t.Fatalf("scalar url with hash: %q", got)
	}
	if got := yamlScalar("a #b"); got != `"a #b"` {
		t.Fatalf("scalar space hash should quote: %q", got)
	}
}

func TestKVHostsField(t *testing.T) {
	cfg := strings.Join([]string{
		"mode: rule",
		"hosts:",
		"    'example.com': 1.2.3.4  # keep comment",
		"    '*.example.org': 5.6.7.8",
		"dns:",
		"    enable: true",
		"",
	}, "\n")
	lines := configLines(cfg)
	got, ok := getYAMLField(lines, []string{"hosts"}, "kv")
	if !ok || got != "example.com = 1.2.3.4\n*.example.org = 5.6.7.8" {
		t.Fatalf("get kv: %q ok=%v", got, ok)
	}
	lines2 := setYAMLField(lines, []string{"hosts"}, "kv", "example.com = 1.2.3.4\nnew.example.net = 9.9.9.9")
	out := strings.Join(lines2, "\n")
	if !strings.Contains(out, "'example.com': 1.2.3.4\n    'new.example.net': 9.9.9.9\ndns:\n") {
		t.Fatalf("set kv output unexpected:\n%s", out)
	}
	if strings.Contains(out, "*.example.org") {
		t.Fatalf("old kv entry left behind:\n%s", out)
	}
	got2, ok2 := getYAMLField(lines2, []string{"hosts"}, "kv")
	if !ok2 || got2 != "example.com = 1.2.3.4\nnew.example.net = 9.9.9.9" {
		t.Fatalf("round trip kv: %q ok=%v", got2, ok2)
	}
	// empty value rewrites to a valid empty mapping
	lines3 := setYAMLField(lines2, []string{"hosts"}, "kv", "")
	if !strings.Contains(strings.Join(lines3, "\n"), "hosts: {}\n") {
		t.Fatalf("empty kv should become {}:\n%s", strings.Join(lines3, "\n"))
	}
	// inserting into a config without hosts appends at the end
	lines4 := setYAMLField(configLines("mode: rule\n"), []string{"hosts"}, "kv", "a.test = 10.0.0.1")
	if !strings.Contains(strings.Join(lines4, "\n"), "hosts:\n    'a.test': 10.0.0.1\n") {
		t.Fatalf("hosts not inserted:\n%s", strings.Join(lines4, "\n"))
	}
	if v, err := normalizeConfigFieldValue(configField{Path: "hosts", Kind: "kv"}, "example.com = 1.2.3.4\n\n  a.test=10.0.0.1 "); err != nil || v != "example.com = 1.2.3.4\na.test = 10.0.0.1" {
		t.Fatalf("normalize kv: %q %v", v, err)
	}
	for _, bad := range []string{"no-separator", " = 1.2.3.4", "example.com = "} {
		if _, err := normalizeConfigFieldValue(configField{Path: "hosts", Kind: "kv"}, bad); err == nil {
			t.Fatalf("expected error for %q", bad)
		}
	}
}

func TestExpandedSchemaFieldsRoundTrip(t *testing.T) {
	lines := configLines("tun:\n  enable: true\ndns:\n  enable: true\n")
	lines = setYAMLField(lines, strings.Split("tun.route-exclude-address", "."), "list", "100.64.0.0/10\nfd7a::/48")
	lines = setYAMLField(lines, strings.Split("dns.respect-rules", "."), "bool", "true")
	lines = setYAMLField(lines, strings.Split("dns.fake-ip-ttl", "."), "int", "60")
	lines = setYAMLField(lines, strings.Split("sniffer.override-destination", "."), "bool", "true")
	lines = setYAMLField(lines, strings.Split("geodata-loader", "."), "select", "memconservative")
	out := strings.Join(lines, "\n")
	checks := []struct{ path, kind, want string }{
		{"tun.route-exclude-address", "list", "100.64.0.0/10\nfd7a::/48"},
		{"dns.respect-rules", "bool", "true"},
		{"dns.fake-ip-ttl", "int", "60"},
		{"sniffer.override-destination", "bool", "true"},
		{"geodata-loader", "select", "memconservative"},
	}
	for _, c := range checks {
		got, ok := getYAMLField(configLines(out), strings.Split(c.path, "."), c.kind)
		if !ok || got != c.want {
			t.Fatalf("%s: got %q ok=%v want %q\n%s", c.path, got, ok, c.want, out)
		}
	}
	if !strings.Contains(out, "sniffer:\n    override-destination: true") {
		t.Fatalf("missing sniffer section:\n%s", out)
	}
}
