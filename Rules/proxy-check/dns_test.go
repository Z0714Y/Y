package main

import (
	"encoding/binary"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testResponse(id, flags, qtype uint16, answer []byte) []byte {
	p := make([]byte, 12)
	binary.BigEndian.PutUint16(p[:2], id)
	binary.BigEndian.PutUint16(p[2:4], flags)
	binary.BigEndian.PutUint16(p[4:6], 1)
	if len(answer) > 0 {
		binary.BigEndian.PutUint16(p[6:8], 1)
	}
	p = append(p, 7, 'e', 'x', 'a', 'm', 'p', 'l', 'e', 3, 'c', 'o', 'm', 0, byte(qtype>>8), byte(qtype), 0, 1)
	return append(p, answer...)
}

func TestMakeQuery(t *testing.T) {
	packet, id, err := makeQuery("example.com", 1)
	if err != nil {
		t.Fatal(err)
	}
	if binary.BigEndian.Uint16(packet[:2]) != id || binary.BigEndian.Uint16(packet[4:6]) != 1 {
		t.Fatal("invalid query header")
	}
	if !validDomain("example.com") || validDomain("-bad.example") || validDomain("例子.测试") {
		t.Fatal("domain validation failed")
	}
}

func TestParseResponseA(t *testing.T) {
	ip := netip.MustParseAddr("93.184.216.34").As4()
	answer := []byte{0xc0, 0x0c, 0, 1, 0, 1, 0, 0, 0, 60, 0, 4}
	answer = append(answer, ip[:]...)
	status, ips, cname, err := parseResponse(testResponse(1234, 0x8180, 1, answer), 1234, 1)
	if err != nil {
		t.Fatal(err)
	}
	if status != "NOERROR" || cname || len(ips) != 1 || ips[0] != "93.184.216.34" {
		t.Fatalf("unexpected response: %s %v %v", status, ips, cname)
	}
}

func TestParseResponseAAAA(t *testing.T) {
	ip := netip.MustParseAddr("2606:4700:4700::1111").As16()
	answer := []byte{0xc0, 0x0c, 0, 28, 0, 1, 0, 0, 0, 60, 0, 16}
	answer = append(answer, ip[:]...)
	status, ips, _, err := parseResponse(testResponse(7, 0x8180, 28, answer), 7, 28)
	if err != nil {
		t.Fatal(err)
	}
	if status != "NOERROR" || len(ips) != 1 || ips[0] != "2606:4700:4700::1111" {
		t.Fatalf("unexpected response: %s %v", status, ips)
	}
}

func TestParseResponseStatuses(t *testing.T) {
	for _, tc := range []struct {
		name string
		flags uint16
		want string
	}{
		{"NXDOMAIN", 0x8183, "NXDOMAIN"},
		{"NODATA", 0x8180, "NODATA"},
		{"SERVFAIL", 0x8182, "RCODE_2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, _, _, err := parseResponse(testResponse(99, tc.flags, 1, nil), 99, 1)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("got %s, want %s", got, tc.want)
			}
		})
	}
}

func TestParseResponseRejectsInvalid(t *testing.T) {
	packet := testResponse(12, 0x8180, 1, nil)
	packet[1] = 0
	if _, _, _, err := parseResponse(packet, 12, 1); err == nil {
		t.Fatal("expected transaction ID error")
	}
	packet = testResponse(12, 0x8180, 28, nil)
	if _, _, _, err := parseResponse(packet, 12, 1); err == nil {
		t.Fatal("expected question mismatch")
	}
	if _, _, _, err := parseResponse([]byte{1, 2}, 12, 1); err == nil {
		t.Fatal("expected short packet error")
	}
}

func TestAllNX(t *testing.T) {
	ps := []dnsProvider{{name: "A"}, {name: "B"}}
	a := map[string]dnsResult{"A": {Status: "NXDOMAIN"}, "B": {Status: "NXDOMAIN"}}
	if !allNX(a, nil, ps) {
		t.Fatal("A NXDOMAIN from every provider should be sufficient")
	}
	v6 := map[string]dnsResult{"A": {Status: "NXDOMAIN"}, "B": {Status: "NODATA"}}
	if allNX(a, v6, ps) {
		t.Fatal("non-NXDOMAIN AAAA response must not pass")
	}
	a["B"] = dnsResult{Status: "NODATA"}
	if allNX(a, nil, ps) {
		t.Fatal("incomplete A NXDOMAIN consensus must not pass")
	}
}

func TestSummarize(t *testing.T) {
	s := summarize(map[string]dnsResult{
		"a": {Status: "NOERROR", IPs: []string{"1.1.1.1"}},
		"b": {Status: "NXDOMAIN"},
		"c": {Status: "NETWORK_ERROR"},
	})
	if !s.hasIP || s.nx != 1 || s.failed != 1 {
		t.Fatalf("unexpected summary: %+v", s)
	}
}

func TestParseResponseCNAME(t *testing.T) {
	answer := []byte{0xc0, 0x0c, 0, 5, 0, 1, 0, 0, 0, 60, 0, 2, 0xc0, 0x0c}
	status, ips, cname, err := parseResponse(testResponse(55, 0x8180, 1, answer), 55, 1)
	if err != nil {
		t.Fatal(err)
	}
	if status != "NOERROR" || !cname || len(ips) != 0 {
		t.Fatalf("unexpected CNAME response: %s %v %v", status, ips, cname)
	}
}

func TestClassify(t *testing.T) {
	tests := []struct {
		name string
		a dnsSummary
		v6 dnsSummary
		want string
	}{
		{"A address", dnsSummary{hasIP: true}, dnsSummary{}, "DNS 有地址"},
		{"A inconsistent", dnsSummary{hasIP: true, nx: 1}, dnsSummary{}, "DNS 有地址（服务结果不一致）"},
		{"IPv6 only", dnsSummary{nodata: 3}, dnsSummary{hasIP: true}, "IPv6-only"},
		{"A and AAAA conflict", dnsSummary{nx: 1}, dnsSummary{hasIP: true}, "DNS 结果冲突（A NXDOMAIN / AAAA 有地址）"},
		{"CNAME with AAAA NODATA", dnsSummary{cname: true}, dnsSummary{nodata: 3}, "存在 CNAME（未取得地址）"},
		{"CNAME mixed A responses", dnsSummary{cname: true, nodata: 1}, dnsSummary{nodata: 3}, "存在 CNAME（DNS 结果不一致）"},
		{"AAAA CNAME with A NODATA", dnsSummary{nodata: 3}, dnsSummary{cname: true}, "存在 CNAME（未取得地址）"},
		{"CNAME with IPv6 address", dnsSummary{cname: true}, dnsSummary{hasIP: true}, "CNAME 指向 IPv6 地址"},
		{"all NXDOMAIN", dnsSummary{nx: 3}, dnsSummary{nx: 3}, "所有可用 DNS 均返回 NXDOMAIN"},
		{"incomplete", dnsSummary{failed: 1}, dnsSummary{failed: 1}, "查询不完整/待复查"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := classify(tc.a, tc.v6); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestLoadRulesDeduplicatesAndKeepsTypes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Proxy.txt")
	data := "# comment\nDOMAIN-SUFFIX,Example.com\nDOMAIN,example.com.\nDOMAIN-KEYWORD,ignored.example\nDOMAIN,other.example\n"
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := loadRules(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d domains, want 2", len(got))
	}
	if got[0].Domain != "example.com" || len(got[0].Rules) != 2 {
		t.Fatalf("unexpected merged rule: %+v", got[0])
	}
	if got[1].Domain != "other.example" || len(got[1].Rules) != 1 {
		t.Fatalf("unexpected second rule: %+v", got[1])
	}
}

func TestDiagnosticHeaders(t *testing.T) {
	h := http.Header{
		"Server": []string{"example"},
		"Retry-After": []string{"3"},
		"Set-Cookie": []string{"private=value"},
	}
	got := diagnosticHeaders(h)
	if !strings.Contains(got, "Server=example") || !strings.Contains(got, "Retry-After=3") {
		t.Fatalf("missing diagnostic headers: %s", got)
	}
	if strings.Contains(got, "private") {
		t.Fatalf("unexpected sensitive header: %s", got)
	}
}

func TestWriteInvalidList(t *testing.T) {
	path := filepath.Join(t.TempDir(), "invalid.txt")
	results := []domainResult{
		{Rules: []string{"DOMAIN-SUFFIX", "DOMAIN"}, Domain: "dead.example", Category: "三轮均返回 NXDOMAIN"},
		{Rules: []string{"DOMAIN"}, Domain: "unknown.example", Category: "查询不完整/待复查"},
		{Rules: []string{"DOMAIN"}, Domain: "live.example", Category: "DNS 有地址"},
	}
	if err := writeInvalidList(path, results); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := "DOMAIN-SUFFIX,dead.example\nDOMAIN,dead.example\n"
	if string(got) != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
