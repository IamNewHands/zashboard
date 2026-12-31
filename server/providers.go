package main

import (
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
)

// proxyProvider describes one entry under proxy-providers in config.yaml.
// Fields are flattened leaf scalars (e.g. "health-check.url") and carry their
// exact source line so edits can be applied in place without touching the rest
// of the file.
type proxyProvider struct {
	Name   string          `json:"name"`
	Line   int             `json:"line"`
	Fields []providerField `json:"fields"`
	start  int
	end    int
}

type providerField struct {
	Path   string `json:"path"`
	Kind   string `json:"kind"`
	Value  string `json:"value"`
	line   int
	indent int
}

type providerUpdate struct {
	Name   string            `json:"name"`
	Fields map[string]string `json:"fields"`
}

type providerAdd struct {
	Name   string            `json:"name"`
	Fields map[string]string `json:"fields"`
}

type providerChanges struct {
	Updates []providerUpdate `json:"updates"`
	Add     []providerAdd    `json:"add"`
	Delete  []string         `json:"delete"`
}

// splitYAMLValueComment splits a raw value (starting after the key colon) into
// its value token and an optional trailing comment. Quoted scalars may contain #.
func splitYAMLValueComment(s string) (string, string) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", ""
	}
	if s[0] == '\'' || s[0] == '"' {
		q := s[0]
		i := 1
		for i < len(s) {
			if q == '"' && s[i] == '\\' {
				i += 2
				continue
			}
			if s[i] == q {
				if q == '\'' && i+1 < len(s) && s[i+1] == '\'' {
					i += 2
					continue
				}
				i++
				break
			}
			i++
		}
		rest := strings.TrimSpace(s[i:])
		if rest == "" || strings.HasPrefix(rest, "#") {
			return strings.TrimSpace(s[:i]), rest
		}
		return s, ""
	}
	for i := 0; i < len(s); i++ {
		if s[i] == '#' && i > 0 && (s[i-1] == ' ' || s[i-1] == '\t') {
			return strings.TrimSpace(s[:i]), strings.TrimSpace(s[i:])
		}
	}
	return s, ""
}

func providerValueKind(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "string"
	}
	if raw[0] == '\'' || raw[0] == '"' {
		return "string"
	}
	if raw[0] == '{' || raw[0] == '[' {
		return "raw"
	}
	if raw == "true" || raw == "false" {
		return "bool"
	}
	if _, err := strconv.Atoi(raw); err == nil {
		return "int"
	}
	return "string"
}

// keyValueColon returns the byte offset of the colon separating a mapping key
// from its value, skipping colons inside a quoted key.
func keyValueColon(raw string) int {
	s := strings.TrimLeft(raw, " \t")
	off := len(raw) - len(s)
	if s == "" {
		return -1
	}
	if s[0] == '\'' || s[0] == '"' {
		q := s[0]
		i := 1
		for i < len(s) {
			if q == '"' && s[i] == '\\' {
				i += 2
				continue
			}
			if s[i] == q {
				if q == '\'' && i+1 < len(s) && s[i+1] == '\'' {
					i += 2
					continue
				}
				i++
				break
			}
			i++
		}
		if i >= len(s) {
			return -1
		}
		if k := strings.IndexByte(s[i:], ':'); k >= 0 {
			return off + i + k
		}
		return -1
	}
	if k := strings.IndexByte(s, ':'); k >= 0 {
		return off + k
	}
	return -1
}

func splitYAMLKeyValue(line string) (string, string, bool) {
	s := strings.TrimSpace(line)
	if s == "" || strings.HasPrefix(s, "#") || strings.HasPrefix(s, "- ") {
		return "", "", false
	}
	c := keyValueColon(s)
	if c < 0 {
		return "", "", false
	}
	key := strings.TrimSpace(s[:c])
	if key == "" {
		return "", "", false
	}
	return key, s[c+1:], true
}

func (p *proxyProvider) fieldValue(path string) string {
	for _, f := range p.Fields {
		if f.Path == path {
			return f.Value
		}
	}
	return ""
}

func parseProxyProviders(lines []string) []proxyProvider {
	out := []proxyProvider{}
	start, end := findSection(lines, "proxy-providers")
	if start < 0 {
		return out
	}
	providerIndent := -1
	for i := start + 1; i < end; i++ {
		t := strings.TrimSpace(lines[i])
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		ind := indentOf(lines[i])
		if ind == 0 {
			break
		}
		if providerIndent < 0 || ind < providerIndent {
			providerIndent = ind
		}
	}
	if providerIndent < 0 {
		return out
	}
	for i := start + 1; i < end; {
		raw := strings.TrimRight(lines[i], " \t")
		t := strings.TrimSpace(raw)
		if t == "" || strings.HasPrefix(t, "#") || indentOf(raw) != providerIndent || strings.HasPrefix(t, "- ") {
			i++
			continue
		}
		keyPart, _, ok := splitYAMLKeyValue(raw)
		if !ok {
			i++
			continue
		}
		name := yamlUnquote(strings.TrimSpace(keyPart))
		j := i + 1
		for j < end {
			tj := strings.TrimSpace(lines[j])
			if tj == "" || strings.HasPrefix(tj, "#") {
				j++
				continue
			}
			if indentOf(lines[j]) <= providerIndent {
				break
			}
			j++
		}
		p := proxyProvider{Name: name, Line: i + 1, start: i, end: j, Fields: []providerField{}}
		parseProviderFields(lines, i+1, j, providerIndent, "", &p.Fields)
		out = append(out, p)
		i = j
	}
	return out
}

func parseProviderFields(lines []string, from, to, parentIndent int, prefix string, out *[]providerField) {
	childIndent := -1
	for i := from; i < to; i++ {
		t := strings.TrimSpace(lines[i])
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		ind := indentOf(lines[i])
		if ind <= parentIndent {
			continue
		}
		if childIndent < 0 || ind < childIndent {
			childIndent = ind
		}
	}
	if childIndent < 0 {
		return
	}
	for i := from; i < to; {
		raw := strings.TrimRight(lines[i], " \t")
		t := strings.TrimSpace(raw)
		if t == "" || strings.HasPrefix(t, "#") || strings.HasPrefix(t, "- ") || indentOf(raw) != childIndent {
			i++
			continue
		}
		keyPart, valPart, ok := splitYAMLKeyValue(raw)
		if !ok {
			i++
			continue
		}
		key := yamlUnquote(strings.TrimSpace(keyPart))
		if key == "" {
			i++
			continue
		}
		path := key
		if prefix != "" {
			path = prefix + "." + key
		}
		valRaw, _ := splitYAMLValueComment(valPart)
		j := i + 1
		for j < to {
			tj := strings.TrimSpace(lines[j])
			if tj == "" || strings.HasPrefix(tj, "#") {
				j++
				continue
			}
			if indentOf(lines[j]) <= childIndent {
				break
			}
			j++
		}
		if valRaw == "" {
			hasChild := false
			for k := i + 1; k < j; k++ {
				tk := strings.TrimSpace(lines[k])
				if tk == "" || strings.HasPrefix(tk, "#") || strings.HasPrefix(tk, "- ") {
					continue
				}
				hasChild = true
				break
			}
			if hasChild {
				parseProviderFields(lines, i+1, j, childIndent, path, out)
			} else {
				*out = append(*out, providerField{Path: path, Kind: "string", Value: "", line: i + 1, indent: childIndent})
			}
			i = j
			continue
		}
		kind := providerValueKind(valRaw)
		value := yamlUnquote(valRaw)
		if kind == "raw" {
			value = valRaw
		}
		*out = append(*out, providerField{Path: path, Kind: kind, Value: value, line: i + 1, indent: childIndent})
		i = j
	}
}

func (s *Server) providerList() []proxyProvider {
	cfg, err := s.readConfigText()
	if err != nil {
		return []proxyProvider{}
	}
	return parseProxyProviders(configLines(cfg))
}

func validateHTTPURL(v string) error {
	u, err := url.Parse(v)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("expected an http/https URL")
	}
	return nil
}

func providerTrimmedPath(path string) bool {
	switch path {
	case "type", "url", "proxy", "path", "exclude-type", "health-check.url":
		return true
	}
	return false
}

func validateProviderTextField(path, value string) error {
	switch path {
	case "type":
		if value != "http" && value != "file" {
			return fmt.Errorf("expected http or file")
		}
	case "url", "health-check.url":
		if err := validateHTTPURL(value); err != nil {
			return err
		}
	case "proxy", "path":
		if value == "" {
			return fmt.Errorf("value is empty")
		}
	}
	return nil
}

func normalizeExistingProviderField(providerName string, f providerField, value string) (string, string, error) {
	if strings.ContainsAny(value, "\r\n") {
		return "", "", fmt.Errorf("%s.%s: value must be a single line", providerName, f.Path)
	}
	if len(value) > 8192 {
		return "", "", fmt.Errorf("%s.%s: value is too long", providerName, f.Path)
	}
	switch f.Kind {
	case "bool":
		v := strings.TrimSpace(value)
		if v != "true" && v != "false" {
			return "", "", fmt.Errorf("%s.%s: expected true or false", providerName, f.Path)
		}
		return v, v, nil
	case "int":
		v := strings.TrimSpace(value)
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return "", "", fmt.Errorf("%s.%s: expected a non-negative integer", providerName, f.Path)
		}
		if strings.HasSuffix(f.Path, "interval") && n <= 0 {
			return "", "", fmt.Errorf("%s.%s: interval must be greater than 0", providerName, f.Path)
		}
		s := strconv.Itoa(n)
		return s, s, nil
	case "raw":
		return strings.TrimSpace(value), strings.TrimSpace(value), nil
	}
	v := value
	if providerTrimmedPath(f.Path) {
		v = strings.TrimSpace(v)
	}
	if err := validateProviderTextField(f.Path, v); err != nil {
		return "", "", fmt.Errorf("%s.%s: %v", providerName, f.Path, err)
	}
	return v, yamlScalar(v), nil
}

func setProviderFieldValue(lines []string, providerName, path, value string) ([]string, bool, error) {
	providers := parseProxyProviders(lines)
	var target *proxyProvider
	for i := range providers {
		if providers[i].Name == providerName {
			target = &providers[i]
			break
		}
	}
	if target == nil {
		return lines, false, fmt.Errorf("proxy-provider %q not found in config", providerName)
	}
	for _, f := range target.Fields {
		if f.Path != path {
			continue
		}
		if path == "type" {
			want := strings.TrimSpace(value)
			if want == "file" && target.fieldValue("path") == "" {
				return lines, false, fmt.Errorf("%s.type: path is required when type is file", providerName)
			}
			if want == "http" && target.fieldValue("url") == "" {
				return lines, false, fmt.Errorf("%s.type: url is required when type is http", providerName)
			}
		}
		norm, formatted, err := normalizeExistingProviderField(providerName, f, value)
		if err != nil {
			return lines, false, err
		}
		if norm == f.Value {
			return lines, false, nil
		}
		raw := lines[f.line-1]
		colon := keyValueColon(raw)
		if colon < 0 {
			return lines, false, fmt.Errorf("%s.%s: malformed source line %d", providerName, path, f.line)
		}
		prefix := raw[:colon]
		_, comment := splitYAMLValueComment(raw[colon+1:])
		newLine := prefix + ": " + formatted
		if comment != "" {
			newLine += " " + comment
		}
		out := make([]string, len(lines))
		copy(out, lines)
		out[f.line-1] = newLine
		return out, true, nil
	}
	return lines, false, fmt.Errorf("proxy-provider %q has no editable field %q", providerName, path)
}

var providerAddOrder = []string{
	"type", "url", "path", "interval", "proxy",
	"filter", "exclude-filter", "exclude-type",
	"health-check.enable", "health-check.url", "health-check.interval", "health-check.lazy",
	"override.additional-prefix",
}

var providerAddKinds = map[string]string{
	"type": "string", "url": "string", "path": "string", "interval": "int", "proxy": "string",
	"filter": "string", "exclude-filter": "string", "exclude-type": "string",
	"health-check.enable": "bool", "health-check.url": "string", "health-check.interval": "int", "health-check.lazy": "bool",
	"override.additional-prefix": "string",
}

type providerNode struct {
	order  []string
	scalar map[string]string
	child  map[string]*providerNode
}

func newProviderNode() *providerNode {
	return &providerNode{scalar: map[string]string{}, child: map[string]*providerNode{}}
}

func (n *providerNode) set(path []string, formatted string) {
	key := path[0]
	if _, ok := n.scalar[key]; !ok {
		if _, ok2 := n.child[key]; !ok2 {
			n.order = append(n.order, key)
		}
	}
	if len(path) == 1 {
		n.scalar[key] = formatted
		return
	}
	if n.child[key] == nil {
		n.child[key] = newProviderNode()
	}
	n.child[key].set(path[1:], formatted)
}

func (n *providerNode) emit(b *strings.Builder, indent int) {
	pad := strings.Repeat(" ", indent)
	for _, key := range n.order {
		if v, ok := n.scalar[key]; ok {
			b.WriteString(pad + key + ": " + v + "\n")
		} else if c := n.child[key]; c != nil {
			b.WriteString(pad + key + ":\n")
			c.emit(b, indent+4)
		}
	}
}

func yamlKeyText(k string) string {
	if k == "" {
		return yamlQuoteKey(k)
	}
	safe := true
	for _, r := range k {
		if r < 128 {
			if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-' || r == '.') {
				safe = false
				break
			}
		}
	}
	switch strings.ToLower(k) {
	case "true", "false", "null", "~", "yes", "no", "on", "off":
		safe = false
	}
	if !safe {
		return yamlQuoteKey(k)
	}
	return k
}

func buildProxyProviderBlock(name string, fields map[string]string, providerIndent, fieldIndent int) ([]string, error) {
	for key := range fields {
		if _, ok := providerAddKinds[key]; !ok {
			return nil, fmt.Errorf("unsupported proxy-provider field %q", key)
		}
	}
	cleaned := map[string]string{}
	for key, raw := range fields {
		if strings.ContainsAny(raw, "\r\n") {
			return nil, fmt.Errorf("%s: value must be a single line", key)
		}
		if len(raw) > 8192 {
			return nil, fmt.Errorf("%s: value is too long", key)
		}
		switch providerAddKinds[key] {
		case "bool":
			v := strings.TrimSpace(raw)
			if v != "true" && v != "false" {
				return nil, fmt.Errorf("%s: expected true or false", key)
			}
			cleaned[key] = v
		case "int":
			n, err := strconv.Atoi(strings.TrimSpace(raw))
			if err != nil || n <= 0 {
				return nil, fmt.Errorf("%s: expected a positive integer", key)
			}
			cleaned[key] = strconv.Itoa(n)
		default:
			v := raw
			if providerTrimmedPath(key) {
				v = strings.TrimSpace(v)
			}
			if v == "" {
				continue
			}
			cleaned[key] = v
		}
	}
	typ := cleaned["type"]
	if typ != "http" && typ != "file" {
		return nil, fmt.Errorf("type: expected http or file")
	}
	if typ == "http" {
		if _, ok := cleaned["url"]; !ok {
			return nil, fmt.Errorf("url: required when type is http")
		}
		if err := validateHTTPURL(cleaned["url"]); err != nil {
			return nil, fmt.Errorf("url: %v", err)
		}
	} else if _, ok := cleaned["path"]; !ok {
		return nil, fmt.Errorf("path: required when type is file")
	}
	if v, ok := cleaned["health-check.url"]; ok {
		if err := validateHTTPURL(v); err != nil {
			return nil, fmt.Errorf("health-check.url: %v", err)
		}
	}
	node := newProviderNode()
	for _, key := range providerAddOrder {
		v, ok := cleaned[key]
		if !ok {
			continue
		}
		formatted := v
		if providerAddKinds[key] == "string" {
			formatted = yamlScalar(v)
		}
		node.set(strings.Split(key, "."), formatted)
	}
	var b strings.Builder
	b.WriteString(strings.Repeat(" ", providerIndent) + yamlKeyText(name) + ":\n")
	node.emit(&b, fieldIndent)
	return strings.Split(strings.TrimRight(b.String(), "\n"), "\n"), nil
}

func addProxyProvider(lines []string, rawName string, fields map[string]string) ([]string, error) {
	name := strings.TrimSpace(rawName)
	if name == "" {
		return lines, fmt.Errorf("proxy-provider name is required")
	}
	if strings.ContainsAny(name, "\r\n") || len(name) > 128 {
		return lines, fmt.Errorf("invalid proxy-provider name")
	}
	for _, p := range parseProxyProviders(lines) {
		if p.Name == name {
			return lines, fmt.Errorf("proxy-provider %q already exists", name)
		}
	}
	start, end := findSection(lines, "proxy-providers")
	providerIndent, fieldIndent := 4, 8
	inlineEmpty := false
	if start >= 0 {
		after := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(lines[start]), "proxy-providers:"))
		if val, _ := splitYAMLValueComment(after); val != "" {
			inlineEmpty = true
		} else {
			pi, fi := -1, -1
			for i := start + 1; i < end; i++ {
				t := strings.TrimSpace(lines[i])
				if t == "" || strings.HasPrefix(t, "#") {
					continue
				}
				ind := indentOf(lines[i])
				if ind <= 0 {
					continue
				}
				if pi < 0 {
					pi = ind
					continue
				}
				if ind > pi && (fi < 0 || ind < fi) {
					fi = ind
				}
			}
			if pi > 0 {
				providerIndent = pi
			}
			if fi > providerIndent {
				fieldIndent = fi
			} else {
				fieldIndent = providerIndent + 4
			}
		}
	}
	block, err := buildProxyProviderBlock(name, fields, providerIndent, fieldIndent)
	if err != nil {
		return lines, err
	}
	if start < 0 {
		out := append([]string{}, lines...)
		for len(out) > 0 && strings.TrimSpace(out[len(out)-1]) == "" {
			out = out[:len(out)-1]
		}
		out = append(out, "proxy-providers:")
		out = append(out, block...)
		out = append(out, "")
		return out, nil
	}
	if inlineEmpty {
		out := make([]string, 0, len(lines)+len(block))
		out = append(out, lines[:start]...)
		out = append(out, "proxy-providers:")
		out = append(out, block...)
		out = append(out, lines[start+1:]...)
		return out, nil
	}
	insertAt := end
	for insertAt > start+1 && strings.TrimSpace(lines[insertAt-1]) == "" {
		insertAt--
	}
	out := make([]string, 0, len(lines)+len(block))
	out = append(out, lines[:insertAt]...)
	out = append(out, block...)
	out = append(out, lines[insertAt:]...)
	return out, nil
}

func providerGroupsUsing(lines []string, providerName string) []string {
	gs, ge := findSection(lines, "proxy-groups")
	if gs < 0 {
		return nil
	}
	minInd := -1
	for i := gs + 1; i < ge; i++ {
		t := strings.TrimSpace(lines[i])
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		ind := indentOf(lines[i])
		if ind > 0 && (minInd < 0 || ind < minInd) {
			minInd = ind
		}
	}
	if minInd <= 0 {
		return nil
	}
	refs := []string{}
	for i := gs + 1; i < ge; {
		t := strings.TrimSpace(lines[i])
		if t == "" || strings.HasPrefix(t, "#") {
			i++
			continue
		}
		if indentOf(lines[i]) != minInd || !strings.HasPrefix(t, "- ") {
			i++
			continue
		}
		j := i + 1
		for j < ge {
			tj := strings.TrimSpace(lines[j])
			if tj == "" || strings.HasPrefix(tj, "#") {
				j++
				continue
			}
			if indentOf(lines[j]) <= minInd {
				break
			}
			j++
		}
		name := ""
		hasUse := false
		useIndent := -1
		inUseList := false
		for k := i; k < j; k++ {
			raw := strings.TrimRight(lines[k], " \t")
			tk := strings.TrimSpace(raw)
			if tk == "" || strings.HasPrefix(tk, "#") {
				continue
			}
			ind := indentOf(raw)
			if strings.HasPrefix(tk, "- ") {
				item := yamlUnquote(strings.TrimSpace(strings.TrimPrefix(tk, "- ")))
				if inUseList && ind > useIndent && item == providerName {
					hasUse = true
				}
				if k == i {
					// first list item can carry a mapping key, e.g. "- name: G"
					tk = item
					ind += 2
				} else {
					continue
				}
			}
			if inUseList && ind <= useIndent {
				inUseList = false
			}
			keyPart, valPart, ok := splitYAMLKeyValue(tk)
			if !ok {
				continue
			}
			key := yamlUnquote(strings.TrimSpace(keyPart))
			valRaw, _ := splitYAMLValueComment(valPart)
			if key == "name" && valRaw != "" {
				name = yamlUnquote(valRaw)
			}
			if key == "use" {
				if strings.HasPrefix(valRaw, "[") && strings.HasSuffix(valRaw, "]") {
					inner := strings.TrimSpace(valRaw[1 : len(valRaw)-1])
					for _, p := range strings.Split(inner, ",") {
						if yamlUnquote(strings.TrimSpace(p)) == providerName {
							hasUse = true
						}
					}
				} else if valRaw == "" {
					inUseList = true
					useIndent = ind
				} else if yamlUnquote(valRaw) == providerName {
					hasUse = true
				}
			}
		}
		if hasUse {
			if name == "" {
				name = fmt.Sprintf("group #%d", len(refs)+1)
			}
			refs = append(refs, name)
		}
		i = j
	}
	return refs
}

func deleteProxyProvider(lines []string, rawName string) ([]string, bool, error) {
	name := strings.TrimSpace(rawName)
	providers := parseProxyProviders(lines)
	var target *proxyProvider
	for i := range providers {
		if providers[i].Name == name {
			target = &providers[i]
			break
		}
	}
	if target == nil {
		return lines, false, nil
	}
	if refs := providerGroupsUsing(lines, name); len(refs) > 0 {
		return lines, false, fmt.Errorf("cannot delete proxy-provider %q: still used by proxy-group(s): %s", name, strings.Join(refs, ", "))
	}
	out := make([]string, 0, len(lines)-(target.end-target.start))
	out = append(out, lines[:target.start]...)
	out = append(out, lines[target.end:]...)
	return out, true, nil
}

func applyProviderChanges(lines []string, ch providerChanges) ([]string, bool, error) {
	changed := false
	deletes := map[string]bool{}
	for _, n := range ch.Delete {
		if s := strings.TrimSpace(n); s != "" {
			deletes[s] = true
		}
	}
	for _, u := range ch.Updates {
		name := strings.TrimSpace(u.Name)
		if deletes[name] {
			continue
		}
		keys := make([]string, 0, len(u.Fields))
		for k := range u.Fields {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			nl, c, err := setProviderFieldValue(lines, name, k, u.Fields[k])
			if err != nil {
				return lines, false, err
			}
			if c {
				lines = nl
				changed = true
			}
		}
	}
	for _, n := range ch.Delete {
		nl, c, err := deleteProxyProvider(lines, n)
		if err != nil {
			return lines, false, err
		}
		if c {
			lines = nl
			changed = true
		}
	}
	for _, a := range ch.Add {
		nl, err := addProxyProvider(lines, a.Name, a.Fields)
		if err != nil {
			return lines, false, err
		}
		lines = nl
		changed = true
	}
	return lines, changed, nil
}
