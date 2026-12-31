package main

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

const progVersion = "1.0.0"

type customRule struct {
	Type      string `json:"type"`
	Payload   string `json:"payload"`
	Policy    string `json:"policy"`
	NoResolve bool   `json:"noResolve,omitempty"`
	Line      int    `json:"line"`
}

type policyGroup struct {
	Name   string `json:"name"`
	Type   string `json:"type"`
	Hidden bool   `json:"hidden"`
}

type ruleMatch struct {
	Index int
	Rule  clashRule
}

type Server struct {
	clashDir   string
	configPath string
	rulesDir   string
	mihomoBin  string
	secret     string
	apiBase    string
	allowHosts []string
	keep       int
	mihomoVer  string
	reloadCmd  string
	restartCmd string
}

type clashRule struct {
	Type    string
	Payload string
	Proxy   string
}

type ruleIssue struct {
	Line    int
	Level   string
	Message string
	Text    string
}

func main() {
	time.Local = time.FixedZone("Asia/Shanghai", 8*3600)
	listen := flag.String("listen", "127.0.0.1:7789", "listen address")
	clashDir := flag.String("clash-dir", "/opt/clash", "mihomo workdir")
	mihomoBin := flag.String("mihomo", "/opt/clash/mihomo", "mihomo binary")
	secret := flag.String("secret", "", "bearer token, required")
	apiBase := flag.String("api", "http://127.0.0.1:7788", "mihomo api base")
	allowHost := flag.String("allow-host", "", "cors origin hosts, comma separated, empty allows only localhost")
	keep := flag.Int("keep", 5, "backups to keep")
	configPathFlag := flag.String("config", "", "config file to edit, defaults to <clash-dir>/config.yaml")
	reloadCmd := flag.String("reload-cmd", "", "shell command to reload the core instead of the mihomo API hot reload")
	restartCmd := flag.String("restart-cmd", "/etc/init.d/clash-f50 restart", "shell command to fully restart the core")
	flag.Parse()
	if *secret == "" {
		log.Fatal("secret flag is required")
	}
	s := &Server{
		clashDir:   *clashDir,
		configPath: filepath.Join(*clashDir, "config.yaml"),
		rulesDir:   filepath.Join(*clashDir, "custom_rules"),
		mihomoBin:  *mihomoBin,
		secret:     *secret,
		apiBase:    strings.TrimRight(*apiBase, "/"),
		allowHosts: splitHosts(*allowHost),
		keep:       *keep,
		reloadCmd:  *reloadCmd,
		restartCmd: *restartCmd,
	}
	if *configPathFlag != "" {
		s.configPath = *configPathFlag
	}
	s.mihomoVer = s.binaryVersion()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/ping", s.handlePing)
	mux.HandleFunc("GET /api/state", s.handleState)
	mux.HandleFunc("GET /api/config", s.handleConfigGet)
	mux.HandleFunc("PUT /api/config", s.handleConfigPut)
	mux.HandleFunc("POST /api/config/validate", s.handleConfigValidate)
	mux.HandleFunc("POST /api/reload", s.handleReload)
	mux.HandleFunc("GET /api/configfields", s.handleConfigFieldsGet)
	mux.HandleFunc("PUT /api/configfields", s.handleConfigFieldsPut)
	mux.HandleFunc("GET /api/rulesets", s.handleRuleSetsGet)
	mux.HandleFunc("PUT /api/rulesets", s.handleRuleSetsPut)
	mux.HandleFunc("GET /api/customrules", s.handleCustomRulesGet)
	mux.HandleFunc("PUT /api/customrules", s.handleCustomRulesPut)
	mux.HandleFunc("GET /api/backups", s.handleBackups)
	mux.HandleFunc("POST /api/backups/restore", s.handleRestore)
	mux.HandleFunc("POST /api/backups/delete", s.handleBackupDelete)
	mux.HandleFunc("GET /api/rule-test", s.handleRuleTest)
	mux.HandleFunc("POST /api/profile/fetch", s.handleProfileFetch)
	h := s.withCORS(s.withAuth(mux))
	log.Printf("zashboard-admin %s on %s dir=%s %s", progVersion, *listen, s.clashDir, s.mihomoVer)
	if err := http.ListenAndServe(*listen, h); err != nil {
		log.Fatal(err)
	}
}

func (s *Server) writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encode: %v", err)
	}
}

func (s *Server) fail(w http.ResponseWriter, code int, msg string) {
	s.writeJSON(w, code, map[string]any{"error": msg})
}

func (s *Server) originAllowed(origin string) bool {
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" {
		return false
	}
	if u.Port() != "7788" {
		return false
	}
	host := u.Hostname()
	if host == "localhost" || host == "127.0.0.1" || host == "::1" {
		return true
	}
	for _, h := range s.allowHosts {
		if host == h {
			return true
		}
	}
	return false
}

func splitHosts(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		if h := strings.TrimSpace(part); h != "" {
			out = append(out, h)
		}
	}
	return out
}

func (s *Server) withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && s.originAllowed(origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.Header().Set("Access-Control-Allow-Methods", "GET, PUT, POST, OPTIONS")
			w.Header().Set("Access-Control-Max-Age", "600")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) withAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
		if subtle.ConstantTimeCompare([]byte(got), []byte(s.secret)) != 1 {
			s.fail(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) binaryVersion() string {
	out, err := exec.Command(s.mihomoBin, "-v").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(strings.SplitN(string(out), "\n", 2)[0])
}

func (s *Server) validateConfig(content string) (bool, string) {
	tmp := filepath.Join(s.clashDir, ".admin-validate.yaml")
	if err := os.WriteFile(tmp, []byte(content), 0o644); err != nil {
		return false, "write temp failed: " + err.Error()
	}
	defer os.Remove(tmp)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, s.mihomoBin, "-t", "-d", s.clashDir, "-f", tmp)
	out, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		return false, "validate timeout"
	}
	if err != nil {
		return false, strings.TrimSpace(string(out))
	}
	return true, strings.TrimSpace(string(out))
}

func writeAtomic(path string, data []byte) error {
	tmp := path + ".tmp-admin"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

func (s *Server) backupConfig() (string, error) {
	src, err := os.ReadFile(s.configPath)
	if err != nil {
		return "", err
	}
	stamp := time.Now().Format("20060102-150405")
	name := "config.yaml.bak-" + stamp
	dst := filepath.Join(s.clashDir, name)
	for i := 2; ; i++ {
		if _, statErr := os.Stat(dst); os.IsNotExist(statErr) {
			break
		}
		name = fmt.Sprintf("config.yaml.bak-%s-%d", stamp, i)
		dst = filepath.Join(s.clashDir, name)
	}
	if err := os.WriteFile(dst, src, 0o644); err != nil {
		return "", err
	}
	s.rotateBackups()
	return name, nil
}

func (s *Server) rotateBackups() {
	entries, err := os.ReadDir(s.clashDir)
	if err != nil {
		return
	}
	names := []string{}
	for _, e := range entries {
		if !e.IsDir() && strings.HasPrefix(e.Name(), "config.yaml.bak-") {
			names = append(names, e.Name())
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(names)))
	for i, n := range names {
		if i >= s.keep {
			os.Remove(filepath.Join(s.clashDir, n))
		}
	}
}

func runShell(ctx context.Context, command string) (string, error) {
	cmd := exec.CommandContext(ctx, "/bin/sh", "-c", command)
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func (s *Server) hotReload() (int, string) {
	if s.reloadCmd != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
		defer cancel()
		out, err := runShell(ctx, s.reloadCmd)
		if err != nil {
			if out == "" {
				out = err.Error()
			}
			return 500, out
		}
		if out == "" {
			out = "reloaded"
		}
		return 200, out
	}
	body, err := json.Marshal(map[string]string{"path": s.configPath})
	if err != nil {
		return 0, err.Error()
	}
	req, err := http.NewRequest(http.MethodPut, s.apiBase+"/configs?force=true", bytes.NewReader(body))
	if err != nil {
		return 0, err.Error()
	}
	req.Header.Set("Authorization", "Bearer "+s.secret)
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 90 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err.Error()
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	return resp.StatusCode, strings.TrimSpace(string(out))
}

func (s *Server) fullRestart() (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	return runShell(ctx, s.restartCmd)
}

func dirBytes(path string) int64 {
	var total int64
	filepath.Walk(path, func(_ string, info os.FileInfo, err error) error {
		if err == nil && info != nil && !info.IsDir() {
			total += info.Size()
		}
		return nil
	})
	return total
}

func (s *Server) listBackups() []map[string]any {
	out := []map[string]any{}
	add := func(rel, name, kind string, info os.FileInfo) {
		size := info.Size()
		if info.IsDir() {
			size = dirBytes(filepath.Join(s.clashDir, filepath.FromSlash(rel)))
		}
		restorable := !info.IsDir() && (strings.HasPrefix(rel, "config.yaml.") || rel == "config_bak.yaml")
		out = append(out, map[string]any{"name": name, "path": rel, "kind": kind, "size": size, "modTime": info.ModTime().In(time.Local).Format("2006-01-02 15:04:05"), "restorable": restorable})
	}
	if entries, err := os.ReadDir(s.clashDir); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			name := e.Name()
			kind := ""
			switch {
			case strings.HasPrefix(name, "config.yaml.bak-"):
				kind = "admin"
			case strings.HasPrefix(name, "config.yaml.pre-"):
				kind = "manual"
			case name == "config_bak.yaml":
				kind = "legacy"
			case strings.HasPrefix(name, "config.yaml."):
				kind = "other"
			case strings.HasPrefix(name, "zadmin-server.bak-"):
				kind = "server"
			default:
				continue
			}
			if info, ierr := e.Info(); ierr == nil {
				add(name, name, kind, info)
			}
		}
	}
	if entries, err := os.ReadDir(filepath.Join(s.clashDir, "WebUI")); err == nil {
		for _, e := range entries {
			name := e.Name()
			kind := ""
			if name == "zashboard.stock" {
				kind = "stock"
			} else if strings.HasPrefix(name, "zashboard.prev-") {
				kind = "ui"
			} else {
				continue
			}
			if info, ierr := e.Info(); ierr == nil {
				add("WebUI/"+name, name, kind, info)
			}
		}
	}
	if entries, err := os.ReadDir(s.rulesDir); err == nil {
		for _, e := range entries {
			name := e.Name()
			if e.IsDir() || !strings.Contains(name, ".txt.bak-") {
				continue
			}
			if info, ierr := e.Info(); ierr == nil {
				add("custom_rules/"+name, name, "rulefile", info)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i]["modTime"].(string) > out[j]["modTime"].(string)
	})
	return out
}

func (s *Server) backupPathAllowed(rel string) bool {
	if rel == "" || strings.HasPrefix(rel, "/") || strings.Contains(rel, "\\") || strings.Contains(rel, "..") {
		return false
	}
	clean := filepath.ToSlash(filepath.Clean(rel))
	if clean != rel {
		return false
	}
	base := filepath.Base(clean)
	switch {
	case strings.HasPrefix(clean, "custom_rules/") && strings.Contains(base, ".txt.bak-"):
		return true
	case strings.HasPrefix(clean, "WebUI/"):
		return strings.HasPrefix(base, "zashboard.prev-") || base == "zashboard.stock"
	case strings.HasPrefix(clean, "config.yaml.") || clean == "config_bak.yaml":
		return true
	case strings.HasPrefix(clean, "zadmin-server.bak-"):
		return true
	}
	return false
}

func (s *Server) resolveBackupPath(rel string) (string, error) {
	if !s.backupPathAllowed(rel) {
		return "", fmt.Errorf("illegal backup path: %s", rel)
	}
	target := filepath.Join(s.clashDir, filepath.FromSlash(rel))
	abs, err := filepath.Abs(target)
	if err != nil {
		return "", fmt.Errorf("bad path: %s", rel)
	}
	root, err := filepath.Abs(s.clashDir)
	if err != nil || !strings.HasPrefix(abs, root+string(filepath.Separator)) {
		return "", fmt.Errorf("illegal backup path: %s", rel)
	}
	return target, nil
}

func (s *Server) handleBackupDelete(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path  string
		Paths []string
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&req); err != nil {
		s.fail(w, 400, "bad body: "+err.Error())
		return
	}
	raw := append([]string{}, req.Paths...)
	if strings.TrimSpace(req.Path) != "" {
		raw = append(raw, req.Path)
	}
	paths := make([]string, 0, len(raw))
	seen := map[string]bool{}
	for _, rel := range raw {
		rel = strings.TrimSpace(rel)
		if rel == "" || seen[rel] {
			continue
		}
		seen[rel] = true
		paths = append(paths, rel)
	}
	if len(paths) == 0 {
		s.fail(w, 400, "no backup selected")
		return
	}
	targets := make([]string, 0, len(paths))
	for _, rel := range paths {
		target, err := s.resolveBackupPath(rel)
		if err != nil {
			s.fail(w, 400, err.Error())
			return
		}
		targets = append(targets, target)
	}
	deleted := []string{}
	failed := []map[string]string{}
	for i, rel := range paths {
		info, err := os.Stat(targets[i])
		if err != nil {
			failed = append(failed, map[string]string{"path": rel, "error": err.Error()})
			continue
		}
		var derr error
		if info.IsDir() {
			derr = os.RemoveAll(targets[i])
		} else {
			derr = os.Remove(targets[i])
		}
		if derr != nil {
			failed = append(failed, map[string]string{"path": rel, "error": derr.Error()})
			continue
		}
		deleted = append(deleted, rel)
	}
	s.writeJSON(w, 200, map[string]any{"ok": len(failed) == 0, "deleted": deleted, "failed": failed, "backups": s.listBackups()})
}

func (s *Server) handlePing(w http.ResponseWriter, r *http.Request) {
	s.writeJSON(w, 200, map[string]any{"ok": true, "version": progVersion, "mihomo": s.mihomoVer})
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	cfg := map[string]any{"path": s.configPath, "exists": false}
	if st, err := os.Stat(s.configPath); err == nil {
		cfg["exists"] = true
		cfg["size"] = st.Size()
		cfg["modTime"] = st.ModTime().In(time.Local).Format(time.RFC3339)
	}
	s.writeJSON(w, 200, map[string]any{"version": progVersion, "mihomoVersion": s.mihomoVer, "api": s.apiBase, "config": cfg, "groups": s.groupList(), "backups": s.listBackups()})
}

func (s *Server) handleConfigGet(w http.ResponseWriter, r *http.Request) {
	data, err := os.ReadFile(s.configPath)
	if err != nil {
		s.fail(w, 404, "read config failed: "+err.Error())
		return
	}
	resp := map[string]any{"path": s.configPath, "content": string(data), "bytes": len(data)}
	if st, serr := os.Stat(s.configPath); serr == nil {
		resp["modTime"] = st.ModTime().In(time.Local).Format(time.RFC3339)
	}
	s.writeJSON(w, 200, resp)
}

func (s *Server) handleConfigValidate(w http.ResponseWriter, r *http.Request) {
	var req struct{ Content string }
	if err := json.NewDecoder(io.LimitReader(r.Body, 8<<20)).Decode(&req); err != nil {
		s.fail(w, 400, "bad body: "+err.Error())
		return
	}
	ok, out := s.validateConfig(req.Content)
	s.writeJSON(w, 200, map[string]any{"ok": ok, "output": out})
}

func (s *Server) handleConfigPut(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Content string
		Reload  bool
		Full    bool
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 8<<20)).Decode(&req); err != nil {
		s.fail(w, 400, "bad body: "+err.Error())
		return
	}
	if strings.TrimSpace(req.Content) == "" {
		s.fail(w, 400, "content is empty")
		return
	}
	ok, out := s.validateConfig(req.Content)
	if !ok {
		s.writeJSON(w, 422, map[string]any{"ok": false, "stage": "validate", "output": out})
		return
	}
	backup, err := s.backupConfig()
	if err != nil {
		s.fail(w, 500, "backup failed, nothing written: "+err.Error())
		return
	}
	if werr := writeAtomic(s.configPath, []byte(req.Content)); werr != nil {
		s.fail(w, 500, "write failed: "+werr.Error())
		return
	}
	resp := map[string]any{"ok": true, "backup": backup, "validate": out}
	if req.Reload {
		if req.Full {
			msg, rerr := s.fullRestart()
			resp["reload"] = map[string]any{"mode": "restart", "ok": rerr == nil, "output": msg}
		} else {
			code, body := s.hotReload()
			resp["reload"] = map[string]any{"mode": "hot", "status": code, "output": body}
		}
	}
	s.writeJSON(w, 200, resp)
}

func (s *Server) handleReload(w http.ResponseWriter, r *http.Request) {
	var req struct{ Full bool }
	json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&req)
	if req.Full {
		msg, err := s.fullRestart()
		s.writeJSON(w, 200, map[string]any{"mode": "restart", "ok": err == nil, "output": msg})
		return
	}
	code, body := s.hotReload()
	s.writeJSON(w, 200, map[string]any{"mode": "hot", "status": code, "output": body})
}

const (
	customBlockStart = "# zadmin:custom-start"
	customBlockEnd   = "# zadmin:custom-end"
)

func findCustomBlock(lines []string) (int, int) {
	start, end := -1, -1
	for i, raw := range lines {
		t := strings.TrimSpace(raw)
		if t == customBlockStart && start < 0 {
			start = i
		}
		if t == customBlockEnd && start >= 0 {
			end = i
			break
		}
	}
	return start, end
}

func parseCustomRule(line string) (customRule, bool) {
	t := strings.TrimSpace(line)
	if !strings.HasPrefix(t, "- ") {
		return customRule{}, false
	}
	t = strings.TrimSpace(strings.TrimPrefix(t, "- "))
	if t == "" || strings.HasPrefix(t, "#") {
		return customRule{}, false
	}
	parts := strings.Split(t, ",")
	if len(parts) < 3 {
		return customRule{}, false
	}
	noResolve := false
	if strings.EqualFold(strings.TrimSpace(parts[len(parts)-1]), "no-resolve") {
		noResolve = true
		parts = parts[:len(parts)-1]
	}
	if len(parts) < 3 {
		return customRule{}, false
	}
	return customRule{
		Type:      strings.TrimSpace(parts[0]),
		Payload:   strings.TrimSpace(strings.Join(parts[1:len(parts)-1], ",")),
		Policy:    strings.TrimSpace(parts[len(parts)-1]),
		NoResolve: noResolve,
	}, true
}

func (s *Server) customRuleList() []customRule {
	out := []customRule{}
	cfg, err := s.readConfigText()
	if err != nil {
		return out
	}
	lines := configLines(cfg)
	start, end := findCustomBlock(lines)
	if start < 0 || end < 0 {
		return out
	}
	for i := start + 1; i < end; i++ {
		if r, ok := parseCustomRule(lines[i]); ok {
			r.Line = i + 1
			out = append(out, r)
		}
	}
	return out
}

func replaceCustomBlock(cfg string, rules []customRule) (string, error) {
	lines := configLines(cfg)
	block := []string{"    " + customBlockStart}
	for _, r := range rules {
		line := "    - " + r.Type + "," + r.Payload + "," + r.Policy
		if r.NoResolve {
			line += ",no-resolve"
		}
		block = append(block, line)
	}
	block = append(block, "    "+customBlockEnd)
	start, end := findCustomBlock(lines)
	if start >= 0 && end >= 0 {
		out := make([]string, 0, len(lines)-(end-start+1)+len(block))
		out = append(out, lines[:start]...)
		out = append(out, block...)
		out = append(out, lines[end+1:]...)
		return strings.Join(out, "\n"), nil
	}
	rs, _ := findSection(lines, "rules")
	if rs < 0 {
		return "", fmt.Errorf("config has no rules section")
	}
	out := make([]string, 0, len(lines)+len(block))
	out = append(out, lines[:rs+1]...)
	out = append(out, block...)
	out = append(out, lines[rs+1:]...)
	return strings.Join(out, "\n"), nil
}

func (s *Server) handleCustomRulesGet(w http.ResponseWriter, r *http.Request) {
	s.writeJSON(w, 200, map[string]any{"rules": s.customRuleList(), "groups": s.groupList()})
}

func (s *Server) handleCustomRulesPut(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Rules []struct {
			Text      string
			Policy    string
			NoResolve bool
		}
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 2<<20)).Decode(&req); err != nil {
		s.fail(w, 400, "bad body: "+err.Error())
		return
	}
	texts := make([]string, 0, len(req.Rules))
	policies := make([]string, 0, len(req.Rules))
	noResolves := make([]bool, 0, len(req.Rules))
	issues := []ruleIssue{}
	for i, it := range req.Rules {
		text := strings.TrimSpace(it.Text)
		if text == "" {
			continue
		}
		noResolve := it.NoResolve
		policy := strings.TrimSpace(it.Policy)
		parts := strings.Split(text, ",")
		if len(parts) >= 2 && strings.EqualFold(strings.TrimSpace(parts[len(parts)-1]), "no-resolve") {
			noResolve = true
			parts = parts[:len(parts)-1]
			text = strings.Join(parts, ",")
		}
		if len(parts) >= 3 && s.policyExists(strings.TrimSpace(parts[len(parts)-1])) {
			policy = strings.TrimSpace(parts[len(parts)-1])
			text = strings.Join(parts[:len(parts)-1], ",")
		}
		if cut := strings.Index(text, ","); cut > 0 {
			typ := strings.ToUpper(strings.TrimSpace(text[:cut]))
			payload := strings.TrimSpace(text[cut+1:])
			if typ == "DOMAIN" || typ == "DOMAIN-SUFFIX" {
				payload = normalizeDomain(payload)
			}
			text = typ + "," + payload
		}
		texts = append(texts, text)
		policies = append(policies, policy)
		noResolves = append(noResolves, noResolve)
		if policy == "" {
			issues = append(issues, ruleIssue{i + 1, "error", "missing policy group", text})
		} else if !s.policyExists(policy) {
			issues = append(issues, ruleIssue{i + 1, "error", "unknown policy group: " + policy, text})
		}
	}
	valTexts := make([]string, len(texts))
	for i, text := range texts {
		valTexts[i] = text
		if noResolves[i] {
			valTexts[i] = text + ",no-resolve"
		}
	}
	parsed, count := validateRules(strings.Join(valTexts, "\n"))
	issues = append(issues, parsed...)
	rules := make([]customRule, 0, len(texts))
	for i, text := range texts {
		parts := strings.SplitN(text, ",", 2)
		payload := ""
		if len(parts) > 1 {
			payload = strings.TrimSpace(parts[1])
		}
		rules = append(rules, customRule{
			Type:      strings.ToUpper(strings.TrimSpace(parts[0])),
			Payload:   payload,
			Policy:    policies[i],
			NoResolve: noResolves[i],
		})
	}
	cfg, err := s.readConfigText()
	if err != nil {
		s.fail(w, 500, "read config failed: "+err.Error())
		return
	}
	issues = append(issues, checkCustomRuleConflicts(rules, configRulesOutsideCustomBlock(cfg))...)
	hasError := false
	for _, it := range issues {
		if it.Level == "error" {
			hasError = true
			break
		}
	}
	if hasError {
		s.writeJSON(w, 422, map[string]any{"ok": false, "issues": issues, "rules": count})
		return
	}
	next, err := replaceCustomBlock(cfg, rules)
	if err != nil {
		s.fail(w, 500, err.Error())
		return
	}
	if next == cfg {
		s.writeJSON(w, 200, map[string]any{"ok": true, "rules": len(rules), "changed": false, "issues": issues})
		return
	}
	backup, vout, cerr := s.commitConfig(next)
	if cerr != nil {
		if backup == "" {
			s.writeJSON(w, 422, map[string]any{"ok": false, "stage": "validate", "output": vout})
			return
		}
		s.fail(w, 500, "write config failed: "+cerr.Error())
		return
	}
	code, body := s.hotReload()
	s.writeJSON(w, 200, map[string]any{"ok": true, "rules": len(rules), "changed": true, "issues": issues, "backup": backup, "validate": vout, "reload": map[string]any{"mode": "hot", "status": code, "output": body}})
}

var domainLike = regexp.MustCompile("^[0-9A-Za-z._*:-]+$")

var ruleAllowed = map[string]bool{
	"AND": true, "OR": true, "NOT": true,
	"DOMAIN": true, "DOMAIN-SUFFIX": true, "DOMAIN-KEYWORD": true, "DOMAIN-REGEX": true,
	"DOMAIN-WILDCARD": true, "IP-CIDR": true, "IP-CIDR6": true, "IP-SUFFIX": true,
	"IP-ASN": true, "GEOIP": true, "GEOSITE": true, "SRC-GEOIP": true,
	"SRC-IP-CIDR": true, "SRC-IP-SUFFIX": true, "SRC-IP-ASN": true,
	"DST-PORT": true, "SRC-PORT": true, "NETWORK": true, "UID": true,
	"PROCESS-NAME": true, "PROCESS-PATH": true, "PROCESS-NAME-REGEX": true, "PROCESS-PATH-REGEX": true,
}

func validateRules(content string) ([]ruleIssue, int) {
	issues := []ruleIssue{}
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	count := 0
	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		n := i + 1
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		count++
		parts := strings.Split(line, ",")
		for j := range parts {
			parts[j] = strings.TrimSpace(parts[j])
		}
		typ := strings.ToUpper(strings.Trim(parts[0], "[]"))
		if typ == "MATCH" {
			issues = append(issues, ruleIssue{n, "error", "MATCH is not allowed inside a rule-provider file", line})
			continue
		}
		if typ == "RULE-SET" {
			issues = append(issues, ruleIssue{n, "error", "RULE-SET cannot be nested inside a rule-provider file", line})
			continue
		}
		if !ruleAllowed[typ] {
			issues = append(issues, ruleIssue{n, "error", "unsupported rule type: " + parts[0], line})
			continue
		}
		if typ == "AND" || typ == "OR" || typ == "NOT" {
			if !strings.Contains(line, "(") {
				issues = append(issues, ruleIssue{n, "warn", "logic rule payload should look like ((NETWORK,UDP),(DST-PORT,443))", line})
			}
			continue
		}
		if len(parts) < 2 || parts[1] == "" {
			issues = append(issues, ruleIssue{n, "error", "missing payload, expected TYPE,PAYLOAD", line})
			continue
		}
		if len(parts) > 2 {
			extra := strings.ToLower(parts[2])
			if extra != "no-resolve" && extra != "src" {
				issues = append(issues, ruleIssue{n, "warn", "third field should be no-resolve; the policy is set by RULE-SET", line})
			}
		}
		if (typ == "IP-CIDR" || typ == "IP-CIDR6") && !strings.Contains(strings.ToLower(line), "no-resolve") {
			issues = append(issues, ruleIssue{n, "warn", "IP rules should add no-resolve to avoid DNS lookups", line})
		}
		if typ == "DOMAIN" || typ == "DOMAIN-SUFFIX" {
			p := parts[1]
			if strings.Contains(p, "://") || strings.Contains(p, "/") {
				issues = append(issues, ruleIssue{n, "error", "write the domain only, no scheme or path", line})
			} else if !domainLike.MatchString(p) {
				issues = append(issues, ruleIssue{n, "warn", "domain has unusual characters, please double check", line})
			}
		}
	}
	return issues, count
}

func parseConfigRule(line string) (customRule, bool) {
	t := strings.TrimSpace(line)
	if !strings.HasPrefix(t, "- ") {
		return customRule{}, false
	}
	t = strings.TrimSpace(strings.TrimPrefix(t, "- "))
	if t == "" || strings.HasPrefix(t, "#") {
		return customRule{}, false
	}
	parts := strings.Split(t, ",")
	if len(parts) < 2 {
		return customRule{}, false
	}
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	noResolve := false
	if len(parts) >= 3 && strings.EqualFold(parts[len(parts)-1], "no-resolve") {
		noResolve = true
		parts = parts[:len(parts)-1]
	}
	typ := strings.ToUpper(parts[0])
	if len(parts) == 2 {
		return customRule{Type: typ, Payload: "", Policy: parts[1], NoResolve: noResolve}, true
	}
	return customRule{
		Type:      typ,
		Payload:   strings.Join(parts[1:len(parts)-1], ","),
		Policy:    parts[len(parts)-1],
		NoResolve: noResolve,
	}, true
}

func configRulesOutsideCustomBlock(cfg string) []customRule {
	lines := configLines(cfg)
	start, end := findSection(lines, "rules")
	if start < 0 {
		return nil
	}
	out := []customRule{}
	inCustom := false
	for i := start + 1; i < end; i++ {
		t := strings.TrimSpace(lines[i])
		if t == customBlockStart {
			inCustom = true
			continue
		}
		if t == customBlockEnd {
			inCustom = false
			continue
		}
		if inCustom {
			continue
		}
		r, ok := parseConfigRule(lines[i])
		if !ok || r.Type == "MATCH" || r.Type == "RULE-SET" {
			continue
		}
		r.Line = i + 1
		out = append(out, r)
	}
	return out
}

func normalizeRulePayload(typ, payload string) string {
	p := strings.TrimSpace(payload)
	switch typ {
	case "IP-CIDR", "IP-CIDR6":
		if pref, err := netip.ParsePrefix(p); err == nil {
			return pref.Masked().String()
		}
	case "DOMAIN", "DOMAIN-SUFFIX":
		return strings.TrimSuffix(strings.ToLower(p), ".")
	}
	return strings.ToLower(p)
}

func isSubdomainOf(a, b string) bool {
	a = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(a)), ".")
	b = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(b)), ".")
	if a == "" || b == "" {
		return false
	}
	return a == b || strings.HasSuffix(a, "."+b)
}

func prefixesOverlap(a, b netip.Prefix) bool {
	if a.Addr().Is4() != b.Addr().Is4() {
		return false
	}
	return a.Masked().Contains(b.Addr()) || b.Masked().Contains(a.Addr())
}

type ruleRelation int

const (
	ruleRelNone ruleRelation = iota
	ruleRelDuplicate
	ruleRelConflict
	ruleRelOverlapConflict
	ruleRelOverlapSamePolicy
)

func isDomainRuleType(t string) bool {
	switch t {
	case "DOMAIN", "DOMAIN-SUFFIX", "DOMAIN-KEYWORD":
		return true
	}
	return false
}

func domainRulesOverlap(ta, pa, tb, pb string) bool {
	switch {
	case ta == "DOMAIN" && tb == "DOMAIN-SUFFIX":
		return isSubdomainOf(pa, pb)
	case ta == "DOMAIN-SUFFIX" && tb == "DOMAIN":
		return isSubdomainOf(pb, pa)
	case ta == "DOMAIN" && tb == "DOMAIN-KEYWORD":
		return pb != "" && strings.Contains(pa, pb)
	case ta == "DOMAIN-KEYWORD" && tb == "DOMAIN":
		return pa != "" && strings.Contains(pb, pa)
	case ta == "DOMAIN-SUFFIX" && tb == "DOMAIN-KEYWORD":
		return pb != "" && strings.Contains(pa, pb)
	case ta == "DOMAIN-KEYWORD" && tb == "DOMAIN-SUFFIX":
		return pa != "" && strings.Contains(pb, pa)
	}
	return false
}

func compareRulePair(a, b customRule) ruleRelation {
	ta := strings.ToUpper(strings.TrimSpace(a.Type))
	tb := strings.ToUpper(strings.TrimSpace(b.Type))
	if strings.TrimSpace(a.Payload) == "" || strings.TrimSpace(b.Payload) == "" {
		return ruleRelNone
	}
	pa := normalizeRulePayload(ta, a.Payload)
	pb := normalizeRulePayload(tb, b.Payload)
	samePolicy := a.Policy == b.Policy
	sameAction := samePolicy && a.NoResolve == b.NoResolve

	if ta == tb {
		switch ta {
		case "IP-CIDR", "IP-CIDR6":
			fa, errA := netip.ParsePrefix(strings.TrimSpace(a.Payload))
			fb, errB := netip.ParsePrefix(strings.TrimSpace(b.Payload))
			if errA == nil && errB == nil {
				if fa.Masked() == fb.Masked() {
					if sameAction {
						return ruleRelDuplicate
					}
					return ruleRelConflict
				}
				if prefixesOverlap(fa, fb) {
					if samePolicy {
						return ruleRelOverlapSamePolicy
					}
					return ruleRelOverlapConflict
				}
				return ruleRelNone
			}
		case "DOMAIN-SUFFIX":
			if pa == pb {
				if sameAction {
					return ruleRelDuplicate
				}
				return ruleRelConflict
			}
			if isSubdomainOf(pa, pb) || isSubdomainOf(pb, pa) {
				if samePolicy {
					return ruleRelOverlapSamePolicy
				}
				return ruleRelOverlapConflict
			}
			return ruleRelNone
		case "DOMAIN-KEYWORD":
			if pa == pb {
				if sameAction {
					return ruleRelDuplicate
				}
				return ruleRelConflict
			}
			if pa != "" && pb != "" && (strings.Contains(pa, pb) || strings.Contains(pb, pa)) {
				if samePolicy {
					return ruleRelOverlapSamePolicy
				}
				return ruleRelOverlapConflict
			}
			return ruleRelNone
		}
		if pa == pb {
			if sameAction {
				return ruleRelDuplicate
			}
			return ruleRelConflict
		}
		return ruleRelNone
	}

	if isDomainRuleType(ta) && isDomainRuleType(tb) {
		if !domainRulesOverlap(ta, pa, tb, pb) {
			return ruleRelNone
		}
		if samePolicy {
			return ruleRelOverlapSamePolicy
		}
		return ruleRelOverlapConflict
	}
	if (ta == "IP-CIDR" || ta == "IP-CIDR6") && (tb == "IP-CIDR" || tb == "IP-CIDR6") {
		fa, errA := netip.ParsePrefix(strings.TrimSpace(a.Payload))
		fb, errB := netip.ParsePrefix(strings.TrimSpace(b.Payload))
		if errA == nil && errB == nil && prefixesOverlap(fa, fb) {
			if samePolicy {
				return ruleRelOverlapSamePolicy
			}
			return ruleRelOverlapConflict
		}
	}
	return ruleRelNone
}

func ruleIssueText(r customRule) string {
	s := strings.ToUpper(strings.TrimSpace(r.Type)) + "," + strings.TrimSpace(r.Payload)
	if r.NoResolve {
		s += ",no-resolve"
	}
	return s
}

func existingRuleText(r customRule) string {
	s := r.Type + "," + r.Payload + "," + r.Policy
	if r.NoResolve {
		s += ",no-resolve"
	}
	return s
}

func checkCustomRuleConflicts(rules []customRule, existing []customRule) []ruleIssue {
	issues := []ruleIssue{}
	for i := 0; i < len(rules); i++ {
		for j := 0; j < i; j++ {
			rel := compareRulePair(rules[i], rules[j])
			text := ruleIssueText(rules[i])
			switch rel {
			case ruleRelDuplicate:
				issues = append(issues, ruleIssue{i + 1, "error", fmt.Sprintf("duplicate of line %d", j+1), text})
			case ruleRelConflict:
				issues = append(issues, ruleIssue{i + 1, "error", fmt.Sprintf("conflicts with line %d: same match, different policy or no-resolve", j+1), text})
			case ruleRelOverlapConflict:
				issues = append(issues, ruleIssue{i + 1, "error", fmt.Sprintf("conflicts with line %d: overlapping match, different policy (%s vs %s)", j+1, rules[j].Policy, rules[i].Policy), text})
			case ruleRelOverlapSamePolicy:
				issues = append(issues, ruleIssue{i + 1, "warn", fmt.Sprintf("overlaps with line %d (same policy)", j+1), text})
			}
		}
	}
	for i, r := range rules {
		text := ruleIssueText(r)
		for _, ex := range existing {
			switch compareRulePair(r, ex) {
			case ruleRelDuplicate:
				issues = append(issues, ruleIssue{i + 1, "error", fmt.Sprintf("duplicates existing rule at line %d (%s)", ex.Line, existingRuleText(ex)), text})
			case ruleRelConflict:
				issues = append(issues, ruleIssue{i + 1, "error", fmt.Sprintf("conflicts with existing rule at line %d: same match, different policy or no-resolve (%s)", ex.Line, existingRuleText(ex)), text})
			case ruleRelOverlapConflict:
				issues = append(issues, ruleIssue{i + 1, "error", fmt.Sprintf("conflicts with existing rule at line %d: overlapping match, different policy (%s)", ex.Line, existingRuleText(ex)), text})
			case ruleRelOverlapSamePolicy:
				issues = append(issues, ruleIssue{i + 1, "warn", fmt.Sprintf("overlaps with existing rule at line %d (same policy)", ex.Line), text})
			}
		}
	}
	return issues
}

func (s *Server) handleBackups(w http.ResponseWriter, r *http.Request) {
	s.writeJSON(w, 200, map[string]any{"backups": s.listBackups(), "keep": s.keep})
}

var backupNameRe = regexp.MustCompile("^config[0-9A-Za-z._-]*\\.ya?ml[0-9A-Za-z._-]*$")

func (s *Server) handleRestore(w http.ResponseWriter, r *http.Request) {
	var req struct{ Name string }
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&req); err != nil {
		s.fail(w, 400, "bad body: "+err.Error())
		return
	}
	if !backupNameRe.MatchString(req.Name) || strings.Contains(req.Name, "..") {
		s.fail(w, 400, "illegal backup name")
		return
	}
	data, err := os.ReadFile(filepath.Join(s.clashDir, req.Name))
	if err != nil {
		s.fail(w, 404, "read backup failed: "+err.Error())
		return
	}
	ok, out := s.validateConfig(string(data))
	if !ok {
		s.writeJSON(w, 422, map[string]any{"ok": false, "stage": "validate", "output": out})
		return
	}
	backup, berr := s.backupConfig()
	if berr != nil {
		s.fail(w, 500, "backup of current config failed: "+berr.Error())
		return
	}
	if werr := writeAtomic(s.configPath, data); werr != nil {
		s.fail(w, 500, "write failed: "+werr.Error())
		return
	}
	code, body := s.hotReload()
	s.writeJSON(w, 200, map[string]any{"ok": true, "from": req.Name, "backup": backup, "validate": out, "reload": map[string]any{"mode": "hot", "status": code, "output": body}})
}

func normalizeRuleType(t string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(t) {
		if r >= 65 && r <= 90 {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func normalizeDomain(in string) string {
	d := strings.TrimSpace(in)
	if strings.Contains(d, "://") {
		if u, err := url.Parse(d); err == nil {
			d = u.Hostname()
		}
	} else if i := strings.IndexAny(d, "/?#"); i >= 0 {
		d = d[:i]
	}
	if !strings.Contains(d, "::") {
		if h, _, ok := strings.Cut(d, ":"); ok {
			d = h
		}
	}
	return strings.TrimSuffix(strings.ToLower(d), ".")
}

func (s *Server) fetchClashRules() ([]clashRule, error) {
	req, err := http.NewRequest(http.MethodGet, s.apiBase+"/rules", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+s.secret)
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("mihomo /rules returned %d", resp.StatusCode)
	}
	var payload struct{ Rules []clashRule }
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&payload); err != nil {
		return nil, err
	}
	return payload.Rules, nil
}

func ruleMatchesDomain(domain string, r clashRule) bool {
	t := normalizeRuleType(r.Type)
	p := strings.ToLower(r.Payload)
	switch t {
	case "DOMAIN":
		return domain == p
	case "DOMAINSUFFIX":
		return domain == p || strings.HasSuffix(domain, "."+p)
	case "DOMAINKEYWORD":
		return p != "" && strings.Contains(domain, p)
	case "DOMAINREGEX":
		re, err := regexp.Compile(p)
		return err == nil && re.MatchString(domain)
	case "MATCH":
		return true
	}
	return false
}

func (s *Server) matchRule(domain string, rules []clashRule) (ruleMatch, bool) {
	for i, r := range rules {
		t := normalizeRuleType(r.Type)
		if t == "RULESET" || t == "RULEPROVIDER" {
			continue
		}
		if t == "GEOSITE" || t == "GEOIP" || t == "IPCIDR" || t == "IPCIDR6" {
			continue
		}
		if ruleMatchesDomain(domain, r) {
			return ruleMatch{Index: i + 1, Rule: r}, true
		}
	}
	return ruleMatch{}, false
}

func (s *Server) handleRuleTest(w http.ResponseWriter, r *http.Request) {
	domain := normalizeDomain(r.URL.Query().Get("domain"))
	if domain == "" {
		s.fail(w, 400, "missing domain")
		return
	}
	rules, err := s.fetchClashRules()
	if err != nil {
		s.fail(w, 502, "read rules failed: "+err.Error())
		return
	}
	resp := map[string]any{"domain": domain, "matched": false, "total": len(rules), "probe": false}
	// Preferred path: ask the core which rule it really applies to this host
	// (this honours rule-sets, .mrs providers, GEOIP and IP rules).
	if p, ok := s.probeRuleMatch(domain); ok {
		proxy := ""
		if len(p.Chains) > 0 {
			proxy = p.Chains[len(p.Chains)-1]
		}
		resp["matched"] = true
		resp["probe"] = true
		resp["type"] = p.Type
		resp["payload"] = p.Payload
		resp["proxy"] = proxy
		resp["chain"] = p.Chains
		resp["index"] = ruleIndex(rules, p.Type, p.Payload, proxy)
		s.writeJSON(w, 200, resp)
		return
	}
	// Fallback when no live connection could be observed: static scan of the
	// hand-written domain rules only (rule-sets cannot be evaluated offline).
	if m, matched := s.matchRule(domain, rules); matched {
		resp["matched"] = true
		resp["index"] = m.Index
		resp["type"] = m.Rule.Type
		resp["payload"] = m.Rule.Payload
		resp["proxy"] = m.Rule.Proxy
		resp["chain"] = []string{m.Rule.Proxy}
	}
	s.writeJSON(w, 200, resp)
}

func (s *Server) handleProfileFetch(w http.ResponseWriter, r *http.Request) {
	var req struct{ URL string }
	if err := json.NewDecoder(io.LimitReader(r.Body, 8192)).Decode(&req); err != nil {
		s.fail(w, 400, "bad body: "+err.Error())
		return
	}
	u, err := url.Parse(strings.TrimSpace(req.URL))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		s.fail(w, 400, "only http/https subscription url is supported")
		return
	}
	httpReq, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		s.fail(w, 400, err.Error())
		return
	}
	httpReq.Header.Set("User-Agent", "clash-verge/v2.0.0")
	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		s.fail(w, 502, "fetch subscription failed: "+err.Error())
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		s.fail(w, 502, fmt.Sprintf("subscription returned HTTP %d", resp.StatusCode))
		return
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		s.fail(w, 502, "read subscription failed: "+err.Error())
		return
	}
	content := string(body)
	if !strings.Contains(content, "proxies:") && !strings.Contains(content, "proxy-groups:") {
		s.fail(w, 502, "response is not a clash/mihomo yaml, maybe a base64 subscription that needs conversion")
		return
	}
	ok, out := s.validateConfig(content)
	s.writeJSON(w, 200, map[string]any{"ok": ok, "output": out, "content": content, "bytes": len(body), "note": "preview only, config.yaml was not modified"})
}

func configLines(cfg string) []string {
	return strings.Split(strings.ReplaceAll(cfg, "\r\n", "\n"), "\n")
}

func indentOf(line string) int {
	n := 0
	for n < len(line) && line[n] == ' ' {
		n++
	}
	return n
}

func findSection(lines []string, key string) (int, int) {
	target := key + ":"
	for i, raw := range lines {
		if strings.TrimRight(raw, " \t") != target {
			continue
		}
		j := i + 1
		for j < len(lines) {
			t := strings.TrimRight(lines[j], " \t")
			if t == "" {
				j++
				continue
			}
			if indentOf(t) == 0 {
				break
			}
			j++
		}
		return i, j
	}
	return -1, -1
}

func childIndent(lines []string, start, end int) int {
	minChild := -1
	for i := start + 1; i < end; i++ {
		t := strings.TrimRight(lines[i], " \t")
		if t == "" {
			continue
		}
		ind := indentOf(t)
		if ind == 0 {
			break
		}
		if minChild < 0 || ind < minChild {
			minChild = ind
		}
	}
	return minChild
}

func (s *Server) readConfigText() (string, error) {
	b, err := os.ReadFile(s.configPath)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func (s *Server) groupList() []policyGroup {
	out := []policyGroup{}
	cfg, err := s.readConfigText()
	if err != nil {
		return out
	}
	lines := configLines(cfg)
	start, end := findSection(lines, "proxy-groups")
	if start < 0 {
		return out
	}
	minChild := childIndent(lines, start, end)
	if minChild < 0 {
		return out
	}
	i := start + 1
	for i < end {
		t := strings.TrimRight(lines[i], " \t")
		if t == "" || indentOf(t) != minChild || !strings.HasPrefix(strings.TrimSpace(t), "- ") {
			i++
			continue
		}
		g := policyGroup{}
		applyGroupKV(&g, strings.TrimPrefix(strings.TrimSpace(t), "- "))
		j := i + 1
		for j < end {
			u := strings.TrimRight(lines[j], " \t")
			if u == "" {
				j++
				continue
			}
			if indentOf(u) <= minChild {
				break
			}
			applyGroupKV(&g, strings.TrimSpace(u))
			j++
		}
		if g.Name != "" {
			out = append(out, g)
		}
		i = j
	}
	return out
}

func applyGroupKV(g *policyGroup, kv string) {
	k, v, ok := strings.Cut(kv, ":")
	if !ok {
		return
	}
	switch strings.TrimSpace(k) {
	case "name":
		g.Name = strings.TrimSpace(v)
	case "type":
		g.Type = strings.TrimSpace(v)
	case "hidden":
		g.Hidden = strings.TrimSpace(v) == "true"
	}
}

func (s *Server) policyExists(policy string) bool {
	switch policy {
	case "":
		return false
	case "DIRECT", "REJECT", "REJECT-DROP", "PASS", "COMPATIBLE":
		return true
	}
	for _, g := range s.groupList() {
		if g.Name == policy {
			return true
		}
	}
	return false
}

func (s *Server) commitConfig(content string) (string, string, error) {
	ok, out := s.validateConfig(content)
	if !ok {
		return "", out, fmt.Errorf("%s", out)
	}
	backup, err := s.backupConfig()
	if err != nil {
		return "", out, err
	}
	if err := writeAtomic(s.configPath, []byte(content)); err != nil {
		return backup, out, err
	}
	return backup, out, nil
}
