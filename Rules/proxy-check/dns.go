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
	"sort"
	"strings"
	"sync"
	"time"
)

type dnsProvider struct {
	name string
	url string
}

var proxyProviders=[]dnsProvider{{"Cloudflare","https://cloudflare-dns.com/dns-query"},{"Google","https://dns.google/dns-query"},{"Quad9","https://dns.quad9.net/dns-query"}}
var directProviders=[]dnsProvider{{"AliDNS","https://dns.alidns.com/dns-query"},{"DNSPod","https://doh.pub/dns-query"}}

type dnsClient struct {
	http *http.Client
	limits map[string]chan struct{}
	rateMu map[string]*sync.Mutex
	last map[string]time.Time
}

func newDNSClient(ps []dnsProvider,limit int)*dnsClient {
	tr:=&http.Transport{ForceAttemptHTTP2:true,MaxIdleConns:180,MaxIdleConnsPerHost:60,MaxConnsPerHost:60,IdleConnTimeout:90*time.Second,TLSHandshakeTimeout:4*time.Second,ResponseHeaderTimeout:4*time.Second}
	c:=&dnsClient{http:&http.Client{Transport:tr,Timeout:5*time.Second},limits:make(map[string]chan struct{},len(ps)),rateMu:make(map[string]*sync.Mutex,len(ps)),last:make(map[string]time.Time,len(ps))}
	for _,p:=range ps { c.limits[p.name]=make(chan struct{},limit); c.rateMu[p.name]=&sync.Mutex{} }
	return c
}
func (c *dnsClient) waitRate(ctx context.Context,name string) bool {
	if name!="DNSPod" { return true }
	mu:=c.rateMu[name]; mu.Lock(); defer mu.Unlock()
	delay:=time.Until(c.last[name].Add(55*time.Millisecond))
	if delay>0 { t:=time.NewTimer(delay); defer t.Stop(); select { case <-t.C: case <-ctx.Done(): return false } }
	c.last[name]=time.Now(); return true
}

func (c *dnsClient) CloseIdleConnections() {
	c.http.CloseIdleConnections()
}

func (c *dnsClient) query(ctx context.Context, p dnsProvider, domain string, qtype uint16) dnsResult {
	start := time.Now()
	packet, id, err := makeQuery(domain, qtype)
	if err != nil {
		return dnsResult{Status: "INVALID", Err: err.Error(), Duration: time.Since(start)}
	}

	var lastErr string
	for attempt := 1; attempt <= 3; attempt++ {
		select {
		case c.limits[p.name] <- struct{}{}:
		case <-ctx.Done():
			return dnsResult{Status: "CANCELED", Err: ctx.Err().Error(), Duration: time.Since(start), Attempts: attempt - 1}
		}

		if !c.waitRate(ctx,p.name) { <-c.limits[p.name]; return dnsResult{Status:"CANCELED",Err:ctx.Err().Error(),Duration:time.Since(start),Attempts:attempt-1} }
		r, retry := c.queryOnce(ctx, p, packet, id, qtype)
		<-c.limits[p.name]
		r.Attempts = attempt
		if !retry {
			r.Duration = time.Since(start)
			return r
		}
		lastErr = r.Err
		if attempt < 3 {
			delay := time.Duration(attempt) * 300 * time.Millisecond
			select {
			case <-time.After(delay):
			case <-ctx.Done():
				return dnsResult{Status: "CANCELED", Err: ctx.Err().Error(), Duration: time.Since(start), Attempts: attempt}
			}
		}
	}
	return dnsResult{Status: "RETRY_EXHAUSTED", Err: lastErr, Duration: time.Since(start), Attempts: 3}
}

func (c *dnsClient) queryOnce(ctx context.Context, p dnsProvider, packet []byte, id, qtype uint16) (dnsResult, bool) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.url, bytes.NewReader(packet))
	if err != nil {
		return dnsResult{Status: "ERROR", Err: err.Error()}, false
	}
	req.Header.Set("Content-Type", "application/dns-message")
	req.Header.Set("Accept", "application/dns-message")
	req.Header.Set("User-Agent", "proxy-check/1.0")

	resp, err := c.http.Do(req)
	if err != nil {
		return dnsResult{Status: "NETWORK_ERROR", Err: err.Error()}, true
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		retry := resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500
		return dnsResult{Status: fmt.Sprintf("HTTP_%d", resp.StatusCode), Err: resp.Status, HTTPProto: resp.Proto, ResponseHeaders: diagnosticHeaders(resp.Header)}, retry
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 65537))
	if err != nil {
		return dnsResult{Status: "READ_ERROR", Err: err.Error(), HTTPProto: resp.Proto, ResponseHeaders: diagnosticHeaders(resp.Header)}, true
	}
	if len(body) > 65536 {
		return dnsResult{Status: "RESPONSE_TOO_LARGE", Err: "DNS response exceeds 64 KiB", HTTPProto: resp.Proto, ResponseHeaders: diagnosticHeaders(resp.Header)}, false
	}
	status, ips, cname, err := parseResponse(body, id, qtype)
	if err != nil {
		return dnsResult{Status: "BAD_RESPONSE", Err: err.Error(), HTTPProto: resp.Proto, ResponseHeaders: diagnosticHeaders(resp.Header)}, false
	}
	return dnsResult{Status: status, IPs: ips, CNAME: cname, HTTPProto: resp.Proto}, status == "RCODE_2"
}

func makeQuery(domain string, qtype uint16) ([]byte, uint16, error) {
	var idb [2]byte
	if _, err := rand.Read(idb[:]); err != nil {
		return nil, 0, err
	}
	id := binary.BigEndian.Uint16(idb[:])
	if !validDomain(domain) {
		return nil, 0, fmt.Errorf("invalid or unsupported domain")
	}

	packet := make([]byte, 12, 64)
	binary.BigEndian.PutUint16(packet[:2], id)
	binary.BigEndian.PutUint16(packet[2:4], 0x0100)
	binary.BigEndian.PutUint16(packet[4:6], 1)
	for _, label := range strings.Split(domain, ".") {
		packet = append(packet, byte(len(label)))
		packet = append(packet, label...)
	}
	packet = append(packet, 0, byte(qtype>>8), byte(qtype), 0, 1)
	return packet, id, nil
}

func parseResponse(packet []byte, id, qtype uint16) (string, []string, bool, error) {
	if len(packet) < 12 {
		return "", nil, false, fmt.Errorf("short DNS response")
	}
	if binary.BigEndian.Uint16(packet[:2]) != id {
		return "", nil, false, fmt.Errorf("transaction ID mismatch")
	}
	flags := binary.BigEndian.Uint16(packet[2:4])
	if flags&0x8000 == 0 || flags&0x7800 != 0 {
		return "", nil, false, fmt.Errorf("invalid DNS response flags")
	}
	if flags&0x0200 != 0 {
		return "", nil, false, fmt.Errorf("truncated DNS response")
	}
	qd := int(binary.BigEndian.Uint16(packet[4:6]))
	an := int(binary.BigEndian.Uint16(packet[6:8]))
	if qd != 1 {
		return "", nil, false, fmt.Errorf("unexpected question count: %d", qd)
	}

	off, err := skipName(packet, 12)
	if err != nil || off+4 > len(packet) {
		return "", nil, false, fmt.Errorf("invalid DNS question")
	}
	if binary.BigEndian.Uint16(packet[off:off+2]) != qtype || binary.BigEndian.Uint16(packet[off+2:off+4]) != 1 {
		return "", nil, false, fmt.Errorf("DNS question mismatch")
	}
	off += 4

	rcode := flags & 0x000f
	if rcode == 3 {
		return "NXDOMAIN", nil, false, nil
	}
	if rcode != 0 {
		return fmt.Sprintf("RCODE_%d", rcode), nil, false, nil
	}

	var ips []string
	cname := false
	for i := 0; i < an; i++ {
		off, err = skipName(packet, off)
		if err != nil || off+10 > len(packet) {
			return "", nil, false, fmt.Errorf("invalid DNS answer")
		}
		typ := binary.BigEndian.Uint16(packet[off:off+2])
		class := binary.BigEndian.Uint16(packet[off+2:off+4])
		rdlen := int(binary.BigEndian.Uint16(packet[off+8:off+10]))
		off += 10
		if off+rdlen > len(packet) {
			return "", nil, false, fmt.Errorf("truncated DNS record")
		}
		if class == 1 && typ == 5 {
			cname = true
		}
		if class == 1 && typ == qtype && (typ == 1 && rdlen == 4 || typ == 28 && rdlen == 16) {
			if ip, ok := netip.AddrFromSlice(packet[off:off+rdlen]); ok {
				ips = append(ips, ip.String())
			}
		}
		off += rdlen
	}
	if len(ips) == 0 && !cname {
		return "NODATA", nil, false, nil
	}
	return "NOERROR", ips, cname, nil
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
			ptr := (v&0x3f)<<8 | int(packet[off+1])
			if ptr >= len(packet) {
				return 0, fmt.Errorf("DNS pointer out of range")
			}
			return off + 2, nil
		}
		if v&0xc0 != 0 || v > 63 || off+1+v > len(packet) {
			return 0, fmt.Errorf("invalid DNS label")
		}
		off += 1 + v
	}
	return 0, fmt.Errorf("DNS name too deep")
}


func diagnosticHeaders(h http.Header) string {
	keys := []string{"Alt-Svc", "CF-Ray", "Content-Type", "Date", "Retry-After", "Server", "Via", "X-Cache", "X-Request-Id", "X-RateLimit-Limit", "X-RateLimit-Remaining", "X-RateLimit-Reset"}
	var values []string
	for _, key := range keys {
		if value := strings.Join(h.Values(key), ", "); value != "" {
			value = strings.ReplaceAll(value, "\r", " ")
			value = strings.ReplaceAll(value, "\n", " ")
			values = append(values, key+"="+value)
		}
	}
	sort.Strings(values)
	return strings.Join(values, "; ")
}
