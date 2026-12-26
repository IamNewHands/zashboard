package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type kv struct{ Key, Value string }

type ruleSetItem struct {
	Name     string `json:"name"`
	Behavior string `json:"behavior"`
	Format   string `json:"format"`
	Type     string `json:"type"`
	URL      string `json:"url"`
	Path     string `json:"path"`
	Interval string `json:"interval"`
	Policy   string `json:"policy"`
	Order    int    `json:"order"`
	Index    int    `json:"index"`
}

type providerBlock struct {
	Name   string
	Fields []kv
	Start  int
	End    int
	Indent int
}

var ruleSetNameRe = regexp.MustCompile(`^[A-Za-z0-9_-]{1,32}$`)

func providerBlocksFromLines(lines []string) []providerBlock {
	start, end := findSection(lines, "rule-providers")
	if start < 0 {
		return nil
	}
	minChild := childIndent(lines, start, end)
	if minChild < 0 {
		return nil
	}
	out := []providerBlock{}
	for i := start + 1; i < end; i++ {
		t := strings.TrimRight(lines[i], " \t")
		if strings.TrimSpace(t) == "" || indentOf(t) != minChild || !strings.HasSuffix(strings.TrimSpace(t), ":") {
			continue
		}
		b := providerBlock{Name: strings.TrimSuffix(strings.TrimSpace(t), ":"), Start: i, Indent: minChild}
		j := i + 1
		for j < end {
			u := strings.TrimRight(lines[j], " \t")
			if strings.TrimSpace(u) == "" {
				j++
				continue
			}
			if indentOf(u) <= minChild {
				break
			}
			if k, v, ok := strings.Cut(strings.TrimSpace(u), ":"); ok {
				b.Fields = append(b.Fields, kv{Key: strings.TrimSpace(k), Value: yamlUnquote(strings.TrimSpace(v))})
			}
			j++
		}
		for j > i+1 && strings.TrimSpace(lines[j-1]) == "" {
			j--
		}
		b.End = j
		out = append(out, b)
		i = j - 1
	}
	return out
}

func ruleSetPolicyOf(lines []string, name string) string {
	start, end := findSection(lines, "rules")
	if start < 0 {
		return ""
	}
	prefix := "RULE-SET," + name + ","
	for i := start + 1; i < end; i++ {
		t := strings.TrimPrefix(strings.TrimSpace(lines[i]), "- ")
		if !strings.HasPrefix(t, prefix) {
			continue
		}
		rest := strings.TrimPrefix(t, prefix)
		if k, _, ok := strings.Cut(rest, ","); ok {
			return strings.TrimSpace(k)
		}
		return strings.TrimSpace(rest)
	}
	return ""
}

// ruleSetRulePositions returns the line indexes of every RULE-SET rule in rules:.
func ruleSetRulePositions(lines []string) []int {
	start, end := findSection(lines, "rules")
	out := []int{}
	if start < 0 {
		return out
	}
	for i := start + 1; i < end; i++ {
		t := strings.TrimPrefix(strings.TrimSpace(lines[i]), "- ")
		if strings.HasPrefix(t, "RULE-SET,") {
			out = append(out, i)
		}
	}
	return out
}

func (s *Server) ruleSetList() []ruleSetItem {
	out := []ruleSetItem{}
	cfg, err := s.readConfigText()
	if err != nil {
		return out
	}
	lines := configLines(cfg)
	orderOf := map[string]int{}
	indexOf := map[string]int{}
	for k, i := range ruleSetRulePositions(lines) {
		t := strings.TrimPrefix(strings.TrimSpace(lines[i]), "- ")
		parts := strings.Split(t, ",")
		if len(parts) < 3 {
			continue
		}
		nm := strings.TrimSpace(parts[1])
		orderOf[nm] = k + 1
		indexOf[nm] = i + 1
	}
	for _, b := range providerBlocksFromLines(lines) {
		item := ruleSetItem{Name: b.Name, Policy: ruleSetPolicyOf(lines, b.Name), Order: orderOf[b.Name], Index: indexOf[b.Name]}
		for _, f := range b.Fields {
			switch f.Key {
			case "behavior":
				item.Behavior = f.Value
			case "format":
				item.Format = f.Value
			case "type":
				item.Type = f.Value
			case "url":
				item.URL = f.Value
			case "path":
				item.Path = f.Value
			case "interval":
				item.Interval = f.Value
			}
		}
		out = append(out, item)
	}
	sort.SliceStable(out, func(i, j int) bool {
		oi, oj := out[i].Order, out[j].Order
		if oi == 0 {
			oi = 1 << 30
		}
		if oj == 0 {
			oj = 1 << 30
		}
		if oi != oj {
			return oi < oj
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// applyRuleSetOrder rewrites the RULE-SET rules so they follow the given name order.
func applyRuleSetOrder(cfg string, order []string) (string, error) {
	lines := configLines(cfg)
	pos := ruleSetRulePositions(lines)
	if len(pos) == 0 {
		return cfg, nil
	}
	byName := map[string]string{}
	names := []string{}
	for _, i := range pos {
		t := strings.TrimPrefix(strings.TrimSpace(lines[i]), "- ")
		parts := strings.Split(t, ",")
		if len(parts) < 2 {
			continue
		}
		nm := strings.TrimSpace(parts[1])
		if _, seen := byName[nm]; seen {
			continue
		}
		byName[nm] = lines[i]
		names = append(names, nm)
	}
	seen := map[string]bool{}
	seq := make([]string, 0, len(names))
	for _, n := range order {
		if _, ok := byName[n]; ok && !seen[n] {
			seq = append(seq, n)
			seen[n] = true
		}
	}
	for _, n := range names {
		if !seen[n] {
			seq = append(seq, n)
			seen[n] = true
		}
	}
	if len(seq) != len(pos) {
		return cfg, nil
	}
	for k, i := range pos {
		lines[i] = byName[seq[k]]
	}
	return strings.Join(lines, "\n"), nil
}

func (s *Server) handleRuleSetsGet(w http.ResponseWriter, r *http.Request) {
	s.writeJSON(w, 200, map[string]any{"items": s.ruleSetList(), "groups": s.groupList()})
}

func buildProviderBlock(name string, indent int, fields []kv) []string {
	pad := strings.Repeat(" ", indent)
	fieldPad := strings.Repeat(" ", indent+4)
	out := []string{pad + name + ":"}
	for _, f := range fields {
		out = append(out, fieldPad+f.Key+": "+yamlScalar(f.Value))
	}
	return out
}

func upsertRuleSetRuleLine(lines []string, name, policy string) []string {
	start, end := findSection(lines, "rules")
	if start < 0 {
		return lines
	}
	prefix := "RULE-SET," + name + ","
	for i := start + 1; i < end; i++ {
		t := strings.TrimPrefix(strings.TrimSpace(lines[i]), "- ")
		if !strings.HasPrefix(t, prefix) {
			continue
		}
		rest := strings.TrimPrefix(t, prefix)
		extra := ""
		if idx := strings.Index(rest, ","); idx >= 0 {
			extra = rest[idx:]
		}
		lines[i] = strings.Repeat(" ", indentOf(lines[i])) + "- RULE-SET," + name + "," + policy + extra
		return lines
	}
	insertAt := start + 1
	for i, raw := range lines {
		if strings.TrimSpace(raw) == customBlockEnd {
			insertAt = i + 1
			break
		}
	}
	out := make([]string, 0, len(lines)+1)
	out = append(out, lines[:insertAt]...)
	out = append(out, "    - RULE-SET,"+name+","+policy)
	out = append(out, lines[insertAt:]...)
	return out
}

func applyRuleSetSave(cfg string, item ruleSetItem) (string, error) {
	lines := configLines(cfg)
	blocks := providerBlocksFromLines(lines)
	existing := -1
	indent := 4
	if len(blocks) > 0 {
		indent = blocks[0].Indent
	}
	for i, b := range blocks {
		if b.Name == item.Name {
			existing = i
			indent = b.Indent
			break
		}
	}
	managed := map[string]string{
		"behavior": item.Behavior,
		"format":   item.Format,
		"interval": item.Interval,
		"type":     item.Type,
		"url":      item.URL,
		"path":     item.Path,
	}
	fields := []kv{}
	for _, k := range []string{"behavior", "format", "interval", "type", "url", "path"} {
		if v := strings.TrimSpace(managed[k]); v != "" {
			fields = append(fields, kv{Key: k, Value: v})
		}
	}
	if existing >= 0 {
		for _, f := range blocks[existing].Fields {
			if _, ok := managed[f.Key]; !ok {
				fields = append(fields, f)
			}
		}
	}
	block := buildProviderBlock(item.Name, indent, fields)
	if existing >= 0 {
		b := blocks[existing]
		out := make([]string, 0, len(lines)-(b.End-b.Start)+len(block))
		out = append(out, lines[:b.Start]...)
		out = append(out, block...)
		out = append(out, lines[b.End:]...)
		lines = out
	} else {
		start, end := findSection(lines, "rule-providers")
		if start < 0 {
			return "", fmt.Errorf("config has no rule-providers section")
		}
		insertAt := end
		for insertAt > start+1 && strings.TrimSpace(lines[insertAt-1]) == "" {
			insertAt--
		}
		out := make([]string, 0, len(lines)+len(block))
		out = append(out, lines[:insertAt]...)
		out = append(out, block...)
		out = append(out, lines[insertAt:]...)
		lines = out
	}
	if strings.TrimSpace(item.Policy) != "" {
		lines = upsertRuleSetRuleLine(lines, item.Name, item.Policy)
	}
	return strings.Join(lines, "\n"), nil
}

func applyRuleSetDelete(cfg, name string) (string, error) {
	lines := configLines(cfg)
	blocks := providerBlocksFromLines(lines)
	found := false
	for _, b := range blocks {
		if b.Name != name {
			continue
		}
		out := make([]string, 0, len(lines)-(b.End-b.Start))
		out = append(out, lines[:b.Start]...)
		out = append(out, lines[b.End:]...)
		lines = out
		found = true
		break
	}
	if !found {
		return "", fmt.Errorf("rule set not found: %s", name)
	}
	start, end := findSection(lines, "rules")
	if start >= 0 {
		prefix := "RULE-SET," + name + ","
		for i := start + 1; i < end; i++ {
			t := strings.TrimPrefix(strings.TrimSpace(lines[i]), "- ")
			if !strings.HasPrefix(t, prefix) {
				continue
			}
			out := make([]string, 0, len(lines)-1)
			out = append(out, lines[:i]...)
			out = append(out, lines[i+1:]...)
			lines = out
			break
		}
	}
	return strings.Join(lines, "\n"), nil
}

func normalizeRuleSetItem(req ruleSetItem) (ruleSetItem, error) {
	item := req
	item.Name = strings.TrimSpace(item.Name)
	if !ruleSetNameRe.MatchString(item.Name) {
		return item, fmt.Errorf("name must be 1-32 letters, digits, dash or underscore")
	}
	item.Behavior = strings.ToLower(strings.TrimSpace(item.Behavior))
	if item.Behavior != "domain" && item.Behavior != "ipcidr" && item.Behavior != "classical" {
		return item, fmt.Errorf("behavior must be domain, ipcidr or classical")
	}
	item.Format = strings.ToLower(strings.TrimSpace(item.Format))
	if item.Format != "mrs" && item.Format != "yaml" && item.Format != "text" {
		return item, fmt.Errorf("format must be mrs, yaml or text")
	}
	if item.Behavior == "classical" && item.Format == "mrs" {
		return item, fmt.Errorf("classical behavior does not support the mrs format")
	}
	item.Type = strings.ToLower(strings.TrimSpace(item.Type))
	if item.Type != "file" {
		item.Type = "http"
	}
	item.URL = strings.TrimSpace(item.URL)
	item.Path = strings.TrimSpace(item.Path)
	item.Interval = strings.TrimSpace(item.Interval)
	item.Policy = strings.TrimSpace(item.Policy)
	if item.Type == "http" {
		if !strings.HasPrefix(item.URL, "http://") && !strings.HasPrefix(item.URL, "https://") {
			return item, fmt.Errorf("url must start with http:// or https://")
		}
		if item.Interval == "" {
			item.Interval = "86400"
		}
		if n, err := strconv.Atoi(item.Interval); err != nil || n < 1 {
			return item, fmt.Errorf("interval must be a positive number of seconds")
		}
	} else {
		if item.Path == "" {
			return item, fmt.Errorf("path is required for a file rule set")
		}
		item.URL = ""
		item.Interval = ""
	}
	return item, nil
}

func (s *Server) handleRuleSetsPut(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ruleSetItem
		Items  []ruleSetItem
		Order  []string
		Action string
		Reload bool
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&req); err != nil {
		s.fail(w, 400, "bad body: "+err.Error())
		return
	}
	name := strings.TrimSpace(req.Name)
	action := strings.ToLower(strings.TrimSpace(req.Action))
	if action == "" {
		action = "save"
	}
	cfg, err := s.readConfigText()
	if err != nil {
		s.fail(w, 500, "read config failed: "+err.Error())
		return
	}
	var next string
	if action == "delete" {
		if !ruleSetNameRe.MatchString(name) {
			s.fail(w, 400, "invalid name")
			return
		}
		next, err = applyRuleSetDelete(cfg, name)
		if err != nil {
			s.fail(w, 404, err.Error())
			return
		}
	} else if len(req.Items) > 0 || len(req.Order) > 0 {
		items := make([]ruleSetItem, 0, len(req.Items))
		for _, raw := range req.Items {
			item, verr := normalizeRuleSetItem(raw)
			if verr != nil {
				s.fail(w, 400, verr.Error())
				return
			}
			if item.Policy != "" && !s.policyExists(item.Policy) {
				s.fail(w, 400, "unknown policy group: "+item.Policy)
				return
			}
			items = append(items, item)
		}
		next = cfg
		for _, item := range items {
			next, err = applyRuleSetSave(next, item)
			if err != nil {
				s.fail(w, 500, err.Error())
				return
			}
		}
	} else {
		item, verr := normalizeRuleSetItem(req.ruleSetItem)
		if verr != nil {
			s.fail(w, 400, verr.Error())
			return
		}
		if item.Policy != "" && !s.policyExists(item.Policy) {
			s.fail(w, 400, "unknown policy group: "+item.Policy)
			return
		}
		next, err = applyRuleSetSave(cfg, item)
		if err != nil {
			s.fail(w, 500, err.Error())
			return
		}
	}
	if action != "delete" && len(req.Order) > 0 {
		next, err = applyRuleSetOrder(next, req.Order)
		if err != nil {
			s.fail(w, 500, err.Error())
			return
		}
	}
	if next == cfg {
		s.writeJSON(w, 200, map[string]any{"ok": true, "changed": false, "items": s.ruleSetList()})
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
	resp := map[string]any{"ok": true, "changed": true, "backup": backup, "validate": vout, "items": s.ruleSetList()}
	if req.Reload {
		code, body := s.hotReload()
		resp["reload"] = map[string]any{"mode": "hot", "status": code, "output": body}
	}
	s.writeJSON(w, 200, resp)
}
