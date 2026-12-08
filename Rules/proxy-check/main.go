package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	inputPath = "../Proxy.txt"
	outputPath = "report.md"
	workers = 120
	progressStep = 1000
)

type domainResult struct {
	Rules []string
	Domain string
	A map[string]dnsResult
	AAAA map[string]dnsResult
	Category string
}

type dnsResult struct {
	Status string
	IPs []string
	CNAME bool
	Err string
	Duration time.Duration
	Attempts int
}

func loadRules(path string) ([]domainResult, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	index := map[string]int{}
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
		if domain == "" {
			continue
		}
		if i, ok := index[domain]; ok {
			if !contains(out[i].Rules, rule) {
				out[i].Rules = append(out[i].Rules, rule)
			}
			continue
		}
		index[domain] = len(out)
		out = append(out, domainResult{Rules: []string{rule}, Domain: domain})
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

	client := newDNSClient()
	defer client.CloseIdleConnections()

	jobs := make(chan int)
	var wg sync.WaitGroup
	var done atomic.Int64
	ctx := context.Background()

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range jobs {
				r := &rules[idx]
				if !validDomain(r.Domain) {
					r.Category = "域名格式无效或暂不支持"
				} else {
					r.A = queryAll(ctx, client, r.Domain, 1)
					a := summarize(r.A)
					if !a.hasIP {
						r.AAAA = queryAll(ctx, client, r.Domain, 28)
					}
					r.Category = classify(a, summarize(r.AAAA))
				}

				n := done.Add(1)
				if n%progressStep == 0 || n == int64(len(rules)) {
					fmt.Printf("进度：%d/%d（%.1f%%）\n", n, len(rules), float64(n)*100/float64(len(rules)))
				}
			}
		}()
	}

	for i := range rules {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	if err := writeReport(outputPath, rules, start, time.Now()); err != nil {
		fatal(err)
	}
	fmt.Printf("检测完成：%d 个域名，耗时 %s，报告：%s\n", len(rules), time.Since(start).Round(time.Second), outputPath)
}

func queryAll(ctx context.Context, c *dnsClient, domain string, qtype uint16) map[string]dnsResult {
	out := make(map[string]dnsResult, len(providers))
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, p := range providers {
		p := p
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := c.query(ctx, p, domain, qtype)
			mu.Lock()
			out[p.name] = r
			mu.Unlock()
		}()
	}
	wg.Wait()
	return out
}

type dnsSummary struct {
	hasIP bool
	cname bool
	nx int
	nodata int
	failed int
}

func summarize(results map[string]dnsResult) dnsSummary {
	var s dnsSummary
	for _, r := range results {
		s.hasIP = s.hasIP || len(r.IPs) > 0
		s.cname = s.cname || r.CNAME
		switch r.Status {
		case "NXDOMAIN":
			s.nx++
		case "NODATA":
			s.nodata++
		case "NOERROR":
		default:
			s.failed++
		}
	}
	return s
}

func validDomain(domain string) bool {
	if len(domain) == 0 || len(domain) > 253 || strings.Contains(domain, "..") {
		return false
	}
	for _, label := range strings.Split(domain, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, c := range []byte(label) {
			if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
				return false
			}
		}
	}
	return true
}

func contains(values []string, value string) bool {
	for _, v := range values {
		if v == value {
			return true
		}
	}
	return false
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func classify(a, v6 dnsSummary) string {
	if a.hasIP {
		if a.failed > 0 || a.nx+a.nodata > 0 {
			return "DNS 有地址（服务结果不一致）"
		}
		return "DNS 有地址"
	}
	switch {
	case v6.hasIP && a.nx > 0:
		return "DNS 结果冲突（A NXDOMAIN / AAAA 有地址）"
	case v6.hasIP && a.cname:
		if a.failed+a.nodata+v6.failed+v6.nx+v6.nodata > 0 {
			return "CNAME 指向 IPv6 地址（服务结果不一致）"
		}
		return "CNAME 指向 IPv6 地址"
	case v6.hasIP:
		if a.failed+v6.failed > 0 || v6.nx+v6.nodata > 0 {
			return "存在 IPv6（DNS 服务结果不一致）"
		}
		return "IPv6-only"
	case a.cname || v6.cname:
		if a.failed+v6.failed > 0 || a.cname && a.nx+a.nodata > 0 || v6.cname && v6.nx+v6.nodata > 0 {
			return "存在 CNAME（DNS 结果不一致）"
		}
		return "存在 CNAME（未取得地址）"
	case a.failed+v6.failed > 0:
		return "查询不完整/待复查"
	case a.nx == len(providers) && v6.nx == len(providers):
		return "三家 DNS 均返回 NXDOMAIN"
	case a.nx == len(providers):
		return "A 查询均 NXDOMAIN，AAAA 结果不同"
	default:
		return "未发现 A/AAAA 地址记录"
	}
}
