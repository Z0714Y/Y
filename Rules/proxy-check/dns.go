package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"strings"
	"time"
)

type dnsProvider struct{ name, url string }

var providers = []dnsProvider{
	{"Cloudflare", "https://cloudflare-dns.com/dns-query"},
	{"Google", "https://dns.google/dns-query"},
	{"Quad9", "https://dns.quad9.net/dns-query"},
}

type dnsClient struct{ http *http.Client }

func newDNSClient() *dnsClient {
	tr := &http.Transport{
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          3000,
		MaxIdleConnsPerHost:   1000,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   2 * time.Second,
	}
	return &dnsClient{http: &http.Client{Transport: tr, Timeout: 2 * time.Second}}
}

func (c *dnsClient) CloseIdleConnections() { c.http.CloseIdleConnections() }

func (c *dnsClient) query(ctx context.Context, p dnsProvider, domain string, qtype uint16) dnsResult {
	start := time.Now()
	packet, id, err := makeQuery(domain, qtype)
	if err != nil {
		return dnsResult{Status: "INVALID", Err: err.Error(), Duration: time.Since(start)}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.url, bytes.NewReader(packet))
	if err != nil {
		return dnsResult{Status: "ERROR", Err: err.Error(), Duration: time.Since(start)}
	}
	req.Header.Set("Content-Type", "application/dns-message")
	req.Header.Set("Accept", "application/dns-message")
	resp, err := c.http.Do(req)
	if err != nil {
		return dnsResult{Status: "ERROR", Err: err.Error(), Duration: time.Since(start)}
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return dnsResult{Status: fmt.Sprintf("HTTP_%d", resp.StatusCode), Err: resp.Status, Duration: time.Since(start)}
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 65536))
	if err != nil {
		return dnsResult{Status: "ERROR", Err: err.Error(), Duration: time.Since(start)}
	}
	status, ips, err := parseResponse(body, id, qtype)
	if err != nil {
		return dnsResult{Status: "ERROR", Err: err.Error(), Duration: time.Since(start)}
	}
	return dnsResult{Status: status, IPs: ips, Duration: time.Since(start)}
}

func makeQuery(domain string, qtype uint16) ([]byte, uint16, error) {
	var idb [2]byte
	if _, err := rand.Read(idb[:]); err != nil {
		return nil, 0, err
	}
	id := binary.BigEndian.Uint16(idb[:])
	if len(domain) > 253 {
		return nil, 0, fmt.Errorf("domain name is too long")
	}
	packet := make([]byte, 12, 64)
	binary.BigEndian.PutUint16(packet[0:2], id)
	binary.BigEndian.PutUint16(packet[2:4], 0x0100)
	binary.BigEndian.PutUint16(packet[4:6], 1)
	for _, label := range strings.Split(strings.TrimSuffix(domain, "."), ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return nil, 0, fmt.Errorf("invalid domain label")
		}
		for _, c := range []byte(label) {
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-') {
				return nil, 0, fmt.Errorf("non-ASCII or invalid domain character")
			}
		}
		packet = append(packet, byte(len(label)))
		packet = append(packet, label...)
	}
	packet = append(packet, 0, byte(qtype>>8), byte(qtype), 0, 1)
	return packet, id, nil
}

func parseResponse(packet []byte, id, qtype uint16) (string, []string, error) {
	if len(packet) < 12 {
		return "", nil, fmt.Errorf("short DNS response")
	}
	if binary.BigEndian.Uint16(packet[:2]) != id {
		return "", nil, fmt.Errorf("DNS transaction ID mismatch")
	}
	flags := binary.BigEndian.Uint16(packet[2:4])
	if flags&0x8000 == 0 {
		return "", nil, fmt.Errorf("not a DNS response")
	}
	rcode := flags & 0x000f
	if rcode == 3 {
		return "NXDOMAIN", nil, nil
	}
	if rcode != 0 {
		return fmt.Sprintf("RCODE_%d", rcode), nil, nil
	}
	qd := int(binary.BigEndian.Uint16(packet[4:6]))
	an := int(binary.BigEndian.Uint16(packet[6:8]))
	off := 12
	for i := 0; i < qd; i++ {
		var err error
		off, err = skipName(packet, off)
		if err != nil || off+4 > len(packet) {
			return "", nil, fmt.Errorf("invalid DNS question")
		}
		off += 4
	}
	var ips []string
	for i := 0; i < an; i++ {
		var err error
		off, err = skipName(packet, off)
		if err != nil || off+10 > len(packet) {
			return "", nil, fmt.Errorf("invalid DNS answer")
		}
		typ := binary.BigEndian.Uint16(packet[off : off+2])
		rdlen := int(binary.BigEndian.Uint16(packet[off+8 : off+10]))
		off += 10
		if off+rdlen > len(packet) {
			return "", nil, fmt.Errorf("truncated DNS record")
		}
		if typ == qtype && (typ == 1 && rdlen == 4 || typ == 28 && rdlen == 16) {
			if ip, ok := netip.AddrFromSlice(packet[off : off+rdlen]); ok {
				ips = append(ips, ip.String())
			}
		}
		off += rdlen
	}
	if len(ips) == 0 {
		return "NODATA", nil, nil
	}
	return "NOERROR", ips, nil
}

func skipName(packet []byte, off int) (int, error) {
	for steps := 0; steps < 128; steps++ {
		if off >= len(packet) {
			return 0, fmt.Errorf("truncated DNS name")
		}
		v := int(packet[off])
		if v == 0 {
			return off + 1, nil
		}
		if v&0xc0 == 0xc0 {
			if off+1 >= len(packet) {
				return 0, fmt.Errorf("truncated DNS pointer")
			}
			return off + 2, nil
		}
		if v&0xc0 != 0 || off+1+v > len(packet) {
			return 0, fmt.Errorf("invalid DNS label")
		}
		off += 1 + v
	}
	return 0, fmt.Errorf("DNS name too deep")
}
