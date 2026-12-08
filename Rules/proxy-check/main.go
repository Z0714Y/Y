package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	inputPath  = "Rules/Proxy.txt"
	outputPath = "Rules/proxy-check/report.md"
	workers    = 1000
)

type domainResult struct {
	Rule     string
	Domain   string
	A        map[string]dnsResult
	AAAA     map[string]dnsResult
	Category string
}

type dnsResult struct {
	Status   string
	IPs      []string
	Err      string
	Duration time.Duration
}

func loadRules(path string) ([]domainResult, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	seen := map[string]bool{}
	var out []domainResult
	s := bufio.NewScanner(f)
	s.Buffer(make([]byte, 4096), 2*1024*1024)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		p := strings.SplitN(line, ",", 2)
		if len(p) != 2 {
			continue
		}
		rule, domain := strings.TrimSpace(p[0]), strings.TrimSpace(p[1])
		if rule != "DOMAIN" && rule != "DOMAIN-SUFFIX" {
			continue
		}
		domain = strings.TrimSuffix(strings.ToLower(domain), ".")
		if domain == "" || seen[domain] {
			continue
		}
		seen[domain] = true
		out = append(out, domainResult{Rule: rule, Domain: domain})
	}
	return out, s.Err()
}

func main() {
	start := time.Now()
	rules, err := loadRules(inputPath)
	if err != nil {
		fatal(err)
	}
	if len(rules) == 0 {
		fatal(fmt.Errorf("no DOMAIN or DOMAIN-SUFFIX rules found in %s", inputPath))
	}

	ctx := context.Background()
	client := newDNSClient()
	sem := make(chan struct{}, workers)
	jobs := make(chan int)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range jobs {
				r := &rules[idx]
				r.A = queryAll(ctx, client, sem, r.Domain, 1)
				ips, nx, nodata, uncertain := summarize(r.A)
				switch {
				case ips:
					if nx+nodata+uncertain > 0 {
						r.Category = "DNS 正常（多服务结果不一致）"
					} else {
						r.Category = "DNS 正常"
					}
				case nx == 3:
					r.Category = "强疑似不存在"
				case nodata == 3:
					r.AAAA = queryAll(ctx, client, sem, r.Domain, 28)
					v6, _, _, _ := summarize(r.AAAA)
					if v6 {
						r.Category = "IPv6-only"
					} else {
						r.Category = "无 A/AAAA 记录"
					}
				case uncertain == 3:
					r.Category = "DNS 查询失败"
				default:
					r.AAAA = queryAll(ctx, client, sem, r.Domain, 28)
					v6, _, _, _ := summarize(r.AAAA)
					if v6 {
						r.Category = "DNS 结果不一致（存在 IPv6）"
					} else {
						r.Category = "DNS 结果不一致/待复查"
					}
				}
			}
		}()
	}
	for i := range rules {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	client.CloseIdleConnections()

	if err := writeReport(outputPath, rules, start, time.Now()); err != nil {
		fatal(err)
	}
	fmt.Printf("检测完成：%d 个域名，耗时 %s，报告：%s\n", len(rules), time.Since(start).Round(time.Second), outputPath)
}

func queryAll(ctx context.Context, c *dnsClient, sem chan struct{}, domain string, qtype uint16) map[string]dnsResult {
	out := make(map[string]dnsResult, len(providers))
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, p := range providers {
		p := p
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			r := c.query(ctx, p, domain, qtype)
			<-sem
			mu.Lock()
			out[p.name] = r
			mu.Unlock()
		}()
	}
	wg.Wait()
	return out
}

func summarize(results map[string]dnsResult) (hasIP bool, nx, nodata, uncertain int) {
	for _, r := range results {
		if len(r.IPs) > 0 {
			hasIP = true
		}
		switch r.Status {
		case "NXDOMAIN":
			nx++
		case "NODATA":
			nodata++
		case "NOERROR":
			if len(r.IPs) == 0 {
				nodata++
			}
		default:
			uncertain++
		}
	}
	return
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
