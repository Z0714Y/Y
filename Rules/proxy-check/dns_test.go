package main

import (
	"encoding/binary"
	"net/netip"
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
