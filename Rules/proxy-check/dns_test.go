package main

import (
	"encoding/binary"
	"net/netip"
	"testing"
)

func TestMakeQuery(t *testing.T) {
	packet, id, err := makeQuery("example.com", 1)
	if err != nil {
		t.Fatal(err)
	}
	if binary.BigEndian.Uint16(packet[:2]) != id {
		t.Fatal("query ID mismatch")
	}
	if binary.BigEndian.Uint16(packet[4:6]) != 1 {
		t.Fatal("question count mismatch")
	}
}

func TestParseResponseA(t *testing.T) {
	ip := netip.MustParseAddr("93.184.216.34").As4()
	packet := make([]byte, 12)
	binary.BigEndian.PutUint16(packet[:2], 1234)
	binary.BigEndian.PutUint16(packet[2:4], 0x8180)
	binary.BigEndian.PutUint16(packet[6:8], 1)
	packet = append(packet, 0xc0, 0x0c, 0, 1, 0, 1, 0, 0, 0, 60, 0, 4)
	packet = append(packet, ip[:]...)
	status, ips, err := parseResponse(packet, 1234, 1)
	if err != nil {
		t.Fatal(err)
	}
	if status != "NOERROR" || len(ips) != 1 || ips[0] != "93.184.216.34" {
		t.Fatalf("unexpected response: %s %v", status, ips)
	}
}

func TestParseResponseNXDOMAIN(t *testing.T) {
	packet := make([]byte, 12)
	binary.BigEndian.PutUint16(packet[:2], 99)
	binary.BigEndian.PutUint16(packet[2:4], 0x8183)
	status, _, err := parseResponse(packet, 99, 1)
	if err != nil {
		t.Fatal(err)
	}
	if status != "NXDOMAIN" {
		t.Fatalf("got %s", status)
	}
}
