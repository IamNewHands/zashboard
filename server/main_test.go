package main

import (
	"strings"
	"testing"
)

func TestParseCustomRuleNoResolve(t *testing.T) {
	r, ok := parseCustomRule("    - IP-CIDR,100.64.0.0/10,直接连接,no-resolve")
	if !ok {
		t.Fatal("expected rule to parse")
	}
	if r.Type != "IP-CIDR" || r.Payload != "100.64.0.0/10" || r.Policy != "直接连接" || !r.NoResolve {
		t.Fatalf("unexpected rule: %+v", r)
	}
}

func TestParseCustomRuleWithoutNoResolve(t *testing.T) {
	r, ok := parseCustomRule("    - DOMAIN-SUFFIX,ts.net,直接连接")
	if !ok {
		t.Fatal("expected rule to parse")
	}
	if r.Type != "DOMAIN-SUFFIX" || r.Payload != "ts.net" || r.Policy != "直接连接" || r.NoResolve {
		t.Fatalf("unexpected rule: %+v", r)
	}
}

func TestParseCustomRuleKeepsLogicPayload(t *testing.T) {
	r, ok := parseCustomRule("    - AND,((NETWORK,UDP),(DST-PORT,41641)),直接连接")
	if !ok {
		t.Fatal("expected rule to parse")
	}
	if r.Payload != "((NETWORK,UDP),(DST-PORT,41641))" || r.Policy != "直接连接" || r.NoResolve {
		t.Fatalf("unexpected rule: %+v", r)
	}
}

func TestParseCustomRuleRejectsNonRule(t *testing.T) {
	for _, line := range []string{"# comment", "    # zadmin:custom-start", "- DOMAIN,example.com", ""} {
		if _, ok := parseCustomRule(line); ok {
			t.Fatalf("line %q should not parse", line)
		}
	}
}

func TestReplaceCustomBlockNoResolve(t *testing.T) {
	cfg := strings.Join([]string{
		"rules:",
		"    # zadmin:custom-start",
		"    - IP-CIDR,100.64.0.0/10,直接连接",
		"    # zadmin:custom-end",
		"    - MATCH,兜底流量",
	}, "\n")
	out, err := replaceCustomBlock(cfg, []customRule{
		{Type: "IP-CIDR", Payload: "100.64.0.0/10", Policy: "直接连接", NoResolve: true},
		{Type: "DOMAIN-SUFFIX", Payload: "ts.net", Policy: "直接连接"},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Join([]string{
		"rules:",
		"    # zadmin:custom-start",
		"    - IP-CIDR,100.64.0.0/10,直接连接,no-resolve",
		"    - DOMAIN-SUFFIX,ts.net,直接连接",
		"    # zadmin:custom-end",
		"    - MATCH,兜底流量",
	}, "\n")
	if out != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out, want)
	}
}

func TestValidateRulesNoResolveWarning(t *testing.T) {
	issues, count := validateRules("IP-CIDR,100.64.0.0/10\nIP-CIDR6,fd7a:115c:a1e0::/48")
	if count != 2 {
		t.Fatalf("count=%d", count)
	}
	warns := 0
	for _, it := range issues {
		if it.Level == "warn" && strings.Contains(it.Message, "no-resolve") {
			warns++
		}
	}
	if warns != 2 {
		t.Fatalf("expected 2 no-resolve warnings, got %d (%+v)", warns, issues)
	}
}

func TestValidateRulesNoResolveSilencesWarning(t *testing.T) {
	issues, count := validateRules("IP-CIDR,100.64.0.0/10,no-resolve\nIP-CIDR6,fd7a:115c:a1e0::/48,no-resolve")
	if count != 2 {
		t.Fatalf("count=%d", count)
	}
	for _, it := range issues {
		if strings.Contains(it.Message, "no-resolve") {
			t.Fatalf("unexpected no-resolve issue: %+v", it)
		}
	}
}
