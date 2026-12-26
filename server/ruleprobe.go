package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// probeConn is the subset of a mihomo /connections entry the rule test needs.
type probeConn struct {
	Metadata struct {
		Host            string `json:"host"`
		SniffHost       string `json:"sniffHost"`
		DestinationPort string `json:"destinationPort"`
	} `json:"metadata"`
	Rule        string   `json:"rule"`
	RulePayload string   `json:"rulePayload"`
	Chains      []string `json:"chains"`
}

type ruleProbe struct {
	Type    string
	Payload string
	Chains  []string
}

// mixedPort reads mixed-port from config.yaml, falling back to 7890.
func (s *Server) mixedPort() int {
	if cfg, err := s.readConfigText(); err == nil {
		lines := configLines(cfg)
		if v, ok := getYAMLField(lines, []string{"mixed-port"}, "int"); ok {
			if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && n > 0 {
				return n
			}
		}
	}
	return 7890
}

// probeConnections fetches the mihomo connection table.
func (s *Server) probeConnections() ([]probeConn, error) {
	req, err := http.NewRequest(http.MethodGet, s.apiBase+"/connections", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+s.secret)
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("mihomo /connections returned %d", resp.StatusCode)
	}
	var payload struct{ Connections []probeConn }
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&payload); err != nil {
		return nil, err
	}
	return payload.Connections, nil
}

// lookupProbeConnection looks for the connection created by probeRuleMatch.
func (s *Server) lookupProbeConnection(domain string, port int) (ruleProbe, bool) {
	conns, err := s.probeConnections()
	if err != nil {
		return ruleProbe{}, false
	}
	wantPort := strconv.Itoa(port)
	for _, c := range conns {
		host := strings.ToLower(strings.TrimSpace(c.Metadata.Host))
		sniff := strings.ToLower(strings.TrimSpace(c.Metadata.SniffHost))
		if host != domain && sniff != domain {
			continue
		}
		if c.Metadata.DestinationPort != "" && c.Metadata.DestinationPort != wantPort {
			continue
		}
		if strings.TrimSpace(c.Rule) == "" {
			continue
		}
		return ruleProbe{Type: c.Rule, Payload: c.RulePayload, Chains: c.Chains}, true
	}
	return ruleProbe{}, false
}

// probeRuleMatch opens HTTP CONNECT tunnels through the mixed port and reads
// back which rule mihomo actually applied. It evaluates rule-sets (mrs),
// GEOIP and IP rules the same way real traffic does. Ports are tried in order
// because a dead destination port makes the connection record vanish too fast
// to observe.
func (s *Server) probeRuleMatch(domain string) (ruleProbe, bool) {
	for _, port := range []int{443, 80} {
		if p, ok := s.probeRuleMatchPort(domain, port); ok {
			return p, true
		}
	}
	return ruleProbe{}, false
}

func (s *Server) probeRuleMatchPort(domain string, port int) (ruleProbe, bool) {
	conn, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(s.mixedPort())), 3*time.Second)
	if err != nil {
		return ruleProbe{}, false
	}
	defer conn.Close()
	req := fmt.Sprintf("CONNECT %s:%d HTTP/1.1\r\nHost: %s:%d\r\nProxy-Connection: keep-alive\r\n\r\n", domain, port, domain, port)
	if _, err := conn.Write([]byte(req)); err != nil {
		return ruleProbe{}, false
	}
	go func() {
		br := bufio.NewReader(conn)
		_, _ = br.ReadString('\n')
		// Keep the tunnel alive until probeRuleMatchPort returns.
		_, _ = br.ReadByte()
	}()
	deadline := time.Now().Add(1500 * time.Millisecond)
	for time.Now().Before(deadline) {
		if p, ok := s.lookupProbeConnection(domain, port); ok {
			return p, true
		}
		time.Sleep(50 * time.Millisecond)
	}
	return ruleProbe{}, false
}

// ruleIndex finds the 1-based index of a rule in the mihomo rule list.
func ruleIndex(rules []clashRule, typ, payload, proxy string) int {
	t := normalizeRuleType(typ)
	want := strings.TrimSpace(payload)
	for i, r := range rules {
		if normalizeRuleType(r.Type) != t || strings.TrimSpace(r.Payload) != want {
			continue
		}
		if proxy == "" || r.Proxy == proxy {
			return i + 1
		}
	}
	for i, r := range rules {
		if normalizeRuleType(r.Type) == t && strings.TrimSpace(r.Payload) == want {
			return i + 1
		}
	}
	return 0
}
