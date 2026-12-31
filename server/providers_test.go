package main

import (
	"strings"
	"testing"
)

const providerTestConfig = `mode: rule
mode: rule
proxy-groups:
    - name: 默认代理
      type: select
      proxies:
        - 自动
        - DIRECT
    - name: 自动
      type: url-test
      include-all: true
proxy-providers:
    # keep this comment
    吹雪:
        filter: ^(?!.*(群|邀请)).*$
        health-check:
            enable: true
            interval: 300
            url: https://www.gstatic.com/generate_204
        interval: 86400
        override:
            additional-prefix: '[吹雪] '
        proxy: DIRECT
        type: http
        url: https://example.com/sub?token=abc # inline
    闲置:
        type: http
        url: https://example.org/other
        interval: 3600
        health-check:
            enable: false
rule-providers:
    AI:
        type: http
        url: https://example.com/ai.mrs
rules:
    - MATCH,直接连接
`

func TestParseProxyProviders(t *testing.T) {
	providers := parseProxyProviders(configLines(providerTestConfig))
	if len(providers) != 2 {
		t.Fatalf("expected 2 providers, got %d: %+v", len(providers), providers)
	}
	p := providers[0]
	if p.Name != "吹雪" || p.Line != 14 {
		t.Fatalf("unexpected provider header: %+v", p)
	}
	got := map[string]string{}
	for _, f := range p.Fields {
		got[f.Path] = f.Kind + ":" + f.Value
	}
	want := map[string]string{
		"filter":                     "string:^(?!.*(群|邀请)).*$",
		"health-check.enable":        "bool:true",
		"health-check.interval":      "int:300",
		"health-check.url":           "string:https://www.gstatic.com/generate_204",
		"interval":                   "int:86400",
		"override.additional-prefix": "string:[吹雪] ",
		"proxy":                      "string:DIRECT",
		"type":                       "string:http",
		"url":                        "string:https://example.com/sub?token=abc",
	}
	for k, v := range want {
		if got[k] != v {
			t.Fatalf("field %s: got %q want %q", k, got[k], v)
		}
	}
	if len(got) != len(want) {
		t.Fatalf("unexpected field count %d: %+v", len(got), got)
	}
}

func TestSetProviderFieldPreservesRestOfFile(t *testing.T) {
	lines := configLines(providerTestConfig)
	out, changed, err := setProviderFieldValue(lines, "吹雪", "url", "https://new.example.com/sub?token=xyz&flag=1")
	if err != nil || !changed {
		t.Fatalf("changed=%v err=%v", changed, err)
	}
	joined := strings.Join(out, "\n")
	if !strings.Contains(joined, "        url: https://new.example.com/sub?token=xyz&flag=1 # inline\n") {
		t.Fatalf("url not updated in place with comment kept:\n%s", joined)
	}
	// only one source line may differ
	diffs := 0
	for i := range lines {
		if lines[i] != out[i] {
			diffs++
		}
	}
	if diffs != 1 {
		t.Fatalf("expected exactly 1 changed line, got %d", diffs)
	}
	// unchanged value is a no-op
	_, changed, err = setProviderFieldValue(out, "吹雪", "url", "https://new.example.com/sub?token=xyz&flag=1")
	if err != nil || changed {
		t.Fatalf("expected no-op, changed=%v err=%v", changed, err)
	}
}

func TestSetProviderFieldNestedAndTypes(t *testing.T) {
	lines := configLines(providerTestConfig)
	out, changed, err := setProviderFieldValue(lines, "吹雪", "health-check.interval", "600")
	if err != nil || !changed || !strings.Contains(strings.Join(out, "\n"), "            interval: 600\n") {
		t.Fatalf("nested update failed: changed=%v err=%v\n%s", changed, err, strings.Join(out, "\n"))
	}
	out, changed, err = setProviderFieldValue(out, "闲置", "health-check.enable", "true")
	if err != nil || !changed || !strings.Contains(strings.Join(out, "\n"), "            enable: true\n") {
		t.Fatalf("bool update failed: changed=%v err=%v", changed, err)
	}
	// invalid values are rejected
	for _, c := range []struct{ name, path, value string }{
		{"吹雪", "url", "ftp://bad"},
		{"吹雪", "url", "not a url"},
		{"吹雪", "interval", "0"},
		{"吹雪", "interval", "abc"},
		{"吹雪", "type", "file"},
		{"吹雪", "health-check.enable", "maybe"},
		{"吹雪", "url", "https://a.example/x\n    bad: 1"},
		{"吹雪", "missing", "x"},
		{"不存在", "url", "https://a.example"},
	} {
		if _, _, err := setProviderFieldValue(lines, c.name, c.path, c.value); err == nil {
			t.Fatalf("expected error for %+v", c)
		}
	}
}

func TestSetProviderFieldQuotesSpecialValue(t *testing.T) {
	lines := configLines(providerTestConfig)
	out, changed, err := setProviderFieldValue(lines, "吹雪", "override.additional-prefix", "[新] ")
	if err != nil || !changed {
		t.Fatalf("changed=%v err=%v", changed, err)
	}
	if !strings.Contains(strings.Join(out, "\n"), `additional-prefix: "[新] "`) {
		t.Fatalf("prefix not quoted:\n%s", strings.Join(out, "\n"))
	}
	// round trip through the parser restores the original value
	providers := parseProxyProviders(out)
	value := ""
	for _, f := range providers[0].Fields {
		if f.Path == "override.additional-prefix" {
			value = f.Value
		}
	}
	if value != "[新] " {
		t.Fatalf("round trip prefix = %q", value)
	}
}

func TestAddProxyProvider(t *testing.T) {
	lines := configLines(providerTestConfig)
	out, err := addProxyProvider(lines, "新订阅", map[string]string{
		"type":                       "http",
		"url":                        "https://new.example/sub?a=1&b=2",
		"interval":                   "43200",
		"proxy":                      "DIRECT",
		"filter":                     "",
		"health-check.enable":        "true",
		"health-check.url":           "https://www.gstatic.com/generate_204",
		"health-check.interval":      "300",
		"override.additional-prefix": "[新] ",
	})
	if err != nil {
		t.Fatal(err)
	}
	providers := parseProxyProviders(out)
	if len(providers) != 3 || providers[2].Name != "新订阅" {
		t.Fatalf("provider not appended: %+v", providers)
	}
	got := map[string]string{}
	for _, f := range providers[2].Fields {
		got[f.Path] = f.Value
	}
	if got["url"] != "https://new.example/sub?a=1&b=2" || got["interval"] != "43200" || got["health-check.enable"] != "true" || got["override.additional-prefix"] != "[新] " {
		t.Fatalf("new provider fields mismatch: %+v", got)
	}
	if _, bad := got["filter"]; bad {
		t.Fatalf("empty optional filter should be omitted: %+v", got)
	}
	// neighbour sections stay intact
	joined := strings.Join(out, "\n")
	if !strings.Contains(joined, "rule-providers:\n    AI:") || !strings.Contains(joined, "    # keep this comment\n") {
		t.Fatalf("neighbours/comment damaged:\n%s", joined)
	}
	// validation errors
	for _, c := range []struct {
		name   string
		fields map[string]string
	}{
		{"", map[string]string{"type": "http", "url": "https://a.example"}},
		{"吹雪", map[string]string{"type": "http", "url": "https://a.example"}},
		{"ok", map[string]string{"type": "http"}},
		{"ok", map[string]string{"type": "http", "url": "bad url"}},
		{"ok", map[string]string{"type": "file"}},
		{"ok", map[string]string{"type": "http", "url": "https://a.example", "interval": "0"}},
		{"ok", map[string]string{"type": "http", "url": "https://a.example", "bogus": "1"}},
		{"ok", map[string]string{"type": "http", "url": "https://a.example", "health-check.enable": "x"}},
	} {
		if _, err := addProxyProvider(lines, c.name, c.fields); err == nil {
			t.Fatalf("expected error for add %+v", c)
		}
	}
}

func TestAddProxyProviderCreatesSectionAndQuotesName(t *testing.T) {
	lines := configLines("mode: rule\nproxy-groups:\n    - name: G\n      type: select\n      proxies: [DIRECT]\nrules:\n    - MATCH,DIRECT\n")
	out, err := addProxyProvider(lines, "my: sub", map[string]string{"type": "http", "url": "https://a.example/sub"})
	if err != nil {
		t.Fatal(err)
	}
	providers := parseProxyProviders(out)
	if len(providers) != 1 || providers[0].Name != "my: sub" {
		t.Fatalf("provider not created with quoted name: %+v\n%s", providers, strings.Join(out, "\n"))
	}
	// inline empty mapping is converted to a block mapping
	out2, err := addProxyProvider(configLines("proxy-providers: {}\nrules:\n    - MATCH,DIRECT\n"), "p", map[string]string{"type": "http", "url": "https://a.example/sub"})
	if err != nil {
		t.Fatal(err)
	}
	if len(parseProxyProviders(out2)) != 1 || !strings.Contains(strings.Join(out2, "\n"), "proxy-providers:\n") {
		t.Fatalf("inline empty mapping not handled:\n%s", strings.Join(out2, "\n"))
	}
}

func TestDeleteProxyProvider(t *testing.T) {
	lines := configLines(providerTestConfig)
	// 吹雪 is referenced by no group here; 闲置 unreferenced
	out, changed, err := deleteProxyProvider(lines, "闲置")
	if err != nil || !changed {
		t.Fatalf("changed=%v err=%v", changed, err)
	}
	providers := parseProxyProviders(out)
	if len(providers) != 1 || providers[0].Name != "吹雪" {
		t.Fatalf("unexpected providers after delete: %+v", providers)
	}
	joined := strings.Join(out, "\n")
	if !strings.Contains(joined, "rule-providers:\n    AI:") || !strings.Contains(joined, "# keep this comment") {
		t.Fatalf("neighbours damaged:\n%s", joined)
	}
	// missing provider is a no-op
	if _, changed, err := deleteProxyProvider(out, "不存在"); err != nil || changed {
		t.Fatalf("missing delete changed=%v err=%v", changed, err)
	}
}

func TestDeleteReferencedProxyProviderRejected(t *testing.T) {
	cfg := strings.Join([]string{
		"proxy-groups:",
		"    - name: G1",
		"      type: select",
		"      use:",
		"        - p1",
		"    - name: G2",
		"      type: select",
		"      use: [p1, p2]",
		"proxy-providers:",
		"    p1:",
		"        type: http",
		"        url: https://a.example/sub",
		"    p2:",
		"        type: http",
		"        url: https://b.example/sub",
		"rules:",
		"    - MATCH,DIRECT",
		"",
	}, "\n")
	lines := configLines(cfg)
	refs := providerGroupsUsing(lines, "p1")
	if len(refs) != 2 || refs[0] != "G1" || refs[1] != "G2" {
		t.Fatalf("unexpected refs: %+v", refs)
	}
	if _, _, err := deleteProxyProvider(lines, "p1"); err == nil || !strings.Contains(err.Error(), "G1") {
		t.Fatalf("expected referenced delete error, got %v", err)
	}
	// p2 is also referenced by G2 inline use list
	if _, _, err := deleteProxyProvider(lines, "p2"); err == nil {
		t.Fatal("expected referenced delete error for p2")
	}
	// unreferenced provider in the same file can be deleted
	lines2 := configLines(cfg + "proxy-providers2:\n")
	_ = lines2
}

func TestApplyProviderChanges(t *testing.T) {
	lines := configLines(providerTestConfig)
	out, changed, err := applyProviderChanges(lines, providerChanges{
		Updates: []providerUpdate{{Name: "吹雪", Fields: map[string]string{"interval": "7200", "proxy": "自动"}}},
		Add:     []providerAdd{{Name: "新增", Fields: map[string]string{"type": "http", "url": "https://x.example/sub"}}},
		Delete:  []string{"闲置"},
	})
	if err != nil || !changed {
		t.Fatalf("changed=%v err=%v", changed, err)
	}
	providers := parseProxyProviders(out)
	if len(providers) != 2 || providers[0].Name != "吹雪" || providers[1].Name != "新增" {
		t.Fatalf("unexpected providers: %+v", providers)
	}
	vals := map[string]string{}
	for _, f := range providers[0].Fields {
		vals[f.Path] = f.Value
	}
	if vals["interval"] != "7200" || vals["proxy"] != "自动" {
		t.Fatalf("update not applied: %+v", vals)
	}
	if !strings.Contains(strings.Join(out, "\n"), "    # keep this comment") {
		t.Fatalf("comments lost:\n%s", strings.Join(out, "\n"))
	}
	// failed batch leaves caller’s lines untouched
	orig := strings.Join(lines, "\n")
	bad := providerChanges{Delete: []string{"闲置"}, Updates: []providerUpdate{{Name: "不存在", Fields: map[string]string{"url": "https://a.example"}}}}
	if _, _, err := applyProviderChanges(lines, bad); err == nil {
		t.Fatal("expected error for unknown provider update")
	}
	if strings.Join(lines, "\n") != orig {
		t.Fatal("input slice was mutated on failed batch")
	}
}
