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
func (s *Server) lookupProbeConnection(domain string) (ruleProbe, bool) {
	conns, err := s.probeConnections()
	if err != nil {
		return ruleProbe{}, false
	}
	for _, c := range conns {
		host := strings.ToLower(strings.TrimSpace(c.Metadata.Host))
		sniff := strings.ToLower(strings.TrimSpace(c.Metadata.SniffHost))
		if host != domain && sniff != domain {
			continue
		}
		if strings.TrimSpace(c.Rule) == "" {
			continue
		}
		return ruleProbe{Type: c.Rule, Payload: c.RulePayload, Chains: c.Chains}, true
	}
	return ruleProbe{}, false
}

// probeRuleMatch opens an HTTP CONNECT tunnel through the mixed port and reads
// back which rule mihomo actually applied. It evaluates rule-sets (mrs),
// GEOIP and IP rules the same way real traffic does.
func (s *Server) probeRuleMatch(domain string) (ruleProbe, bool) {
	conn, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(s.mixedPort())), 3*time.Second)
	if err != nil {
		return ruleProbe{}, false
	}
	defer conn.Close()
	req := fmt.Sprintf("CONNECT %s:443 HTTP/1.1\r\nHost: %s:443\r\nProxy-Connection: keep-alive\r\n\r\n", domain, domain)
	if _, err := conn.Write([]byte(req)); err != nil {
		return ruleProbe{}, false
	}
	go func() {
		br := bufio.NewReader(conn)
		_, _ = br.ReadString('\n')
	}()
	deadline := time.Now().Add(6 * time.Second)
	for time.Now().Before(deadline) {
		if p, ok := s.lookupProbeConnection(domain); ok {
			return p, true
		}
		time.Sleep(120 * time.Millisecond)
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
