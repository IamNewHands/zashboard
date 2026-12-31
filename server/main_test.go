package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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

func conflictConfig() string {
	return strings.Join([]string{
		"proxy-groups:",
		"    - name: 直接连接",
		"      type: select",
		"    - name: 香港策略",
		"      type: select",
		"rules:",
		"    # zadmin:custom-start",
		"    - DOMAIN-SUFFIX,ts.net,直接连接",
		"    # zadmin:custom-end",
		"    - RULE-SET,AI,人工智能",
		"    - DOMAIN-KEYWORD,speedtest,网络测试",
		"    - MATCH,兜底流量",
		"secret: x",
	}, "\n")
}

func TestConfigRulesOutsideCustomBlock(t *testing.T) {
	existing := configRulesOutsideCustomBlock(conflictConfig())
	if len(existing) != 1 || existing[0].Type != "DOMAIN-KEYWORD" || existing[0].Payload != "speedtest" || existing[0].Policy != "网络测试" {
		t.Fatalf("unexpected existing rules: %+v", existing)
	}
}

func TestCheckCustomRuleConflictsDuplicate(t *testing.T) {
	issues := checkCustomRuleConflicts([]customRule{
		{Type: "DOMAIN-SUFFIX", Payload: "example.com", Policy: "直接连接"},
		{Type: "DOMAIN-SUFFIX", Payload: "Example.com.", Policy: "直接连接"},
	}, nil)
	found := false
	for _, it := range issues {
		if it.Level == "error" && it.Line == 2 && strings.Contains(it.Message, "duplicate of line 1") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected duplicate error on line 2, got %+v", issues)
	}
}

func TestCheckCustomRuleConflictsExisting(t *testing.T) {
	existing := configRulesOutsideCustomBlock(conflictConfig())
	issues := checkCustomRuleConflicts([]customRule{
		{Type: "DOMAIN-SUFFIX", Payload: "speedtest.net", Policy: "直接连接"},
		{Type: "DOMAIN-KEYWORD", Payload: "speedtest", Policy: "网络测试"},
	}, existing)
	conflict, duplicate := false, false
	for _, it := range issues {
		if it.Level == "error" && strings.Contains(it.Message, "overlapping match, different policy") {
			conflict = true
		}
		if it.Level == "error" && strings.Contains(it.Message, "duplicates existing rule") {
			duplicate = true
		}
	}
	if !conflict || !duplicate {
		t.Fatalf("expected conflict and duplicate errors against existing rules, got %+v", issues)
	}
}

func TestCheckCustomRuleConflictsIPRange(t *testing.T) {
	issues := checkCustomRuleConflicts([]customRule{
		{Type: "IP-CIDR", Payload: "10.0.0.0/8", Policy: "直接连接", NoResolve: true},
		{Type: "IP-CIDR", Payload: "10.1.0.0/16", Policy: "香港策略", NoResolve: true},
	}, nil)
	if len(issues) != 1 || issues[0].Level != "error" || !strings.Contains(issues[0].Message, "overlapping match, different policy") {
		t.Fatalf("expected overlapping conflict error, got %+v", issues)
	}
}

func TestCheckCustomRuleOverlapSamePolicyOnlyWarns(t *testing.T) {
	issues := checkCustomRuleConflicts([]customRule{
		{Type: "DOMAIN-SUFFIX", Payload: "example.com", Policy: "直接连接"},
		{Type: "DOMAIN-SUFFIX", Payload: "sub.example.com", Policy: "直接连接"},
	}, nil)
	if len(issues) != 1 || issues[0].Level != "warn" {
		t.Fatalf("expected single warn, got %+v", issues)
	}
}

func TestCustomRulesPutRejectsConflictWithoutSaving(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	original := conflictConfig()
	if err := os.WriteFile(cfgPath, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	s := &Server{clashDir: dir, configPath: cfgPath}
	body := `{"Rules":[{"Text":"DOMAIN-SUFFIX,example.com","Policy":"直接连接"},{"Text":"DOMAIN-SUFFIX,EXAMPLE.COM","Policy":"直接连接"}]}`
	req := httptest.NewRequest(http.MethodPut, "/api/customrules", strings.NewReader(body))
	rec := httptest.NewRecorder()
	s.handleCustomRulesPut(rec, req)
	if rec.Code != 422 {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var resp struct {
		OK     bool
		Issues []ruleIssue
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	hasDup := false
	for _, it := range resp.Issues {
		if it.Level == "error" && it.Line == 2 && strings.Contains(it.Message, "duplicate of line 1") {
			hasDup = true
		}
	}
	if resp.OK || !hasDup {
		t.Fatalf("unexpected response: %s", rec.Body.String())
	}
	after, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != original {
		t.Fatal("config file should not be modified when save is rejected")
	}
}
