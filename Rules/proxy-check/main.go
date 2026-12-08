package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	proxyInputPath = "../Proxy.txt"
	directInputPath = "../Direct.txt"
	proxyOutputPath = "Proxy-report.txt"
	directOutputPath = "Direct-report.txt"
	workers = 120
	progressStep = 1000
	runBudget = 9*time.Minute + 15*time.Second
	secondWait = 5*time.Second
	thirdWait = 5*time.Second
)

var activeProviders []dnsProvider

type domainResult struct {
	Rules []string
	Domain string
	A map[string]dnsResult
	AAAA map[string]dnsResult
	R2A map[string]dnsResult
	R2AAAA map[string]dnsResult
	R3A map[string]dnsResult
	R3AAAA map[string]dnsResult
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
	if err != nil { return nil, err }
	defer f.Close()

	index := map[string]int{}
	var out []domainResult
	s := bufio.NewScanner(f)
	s.Buffer(make([]byte, 4096), 2*1024*1024)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "#") { continue }
		p := strings.SplitN(line, ",", 2)
		if len(p) != 2 { continue }
		rule, domain := strings.TrimSpace(p[0]), strings.TrimSpace(p[1])
		if rule != "DOMAIN" && rule != "DOMAIN-SUFFIX" { continue }
		domain = strings.TrimSuffix(strings.ToLower(domain), ".")
		if domain == "" { continue }
		if i, ok := index[domain]; ok {
			if !contains(out[i].Rules, rule) { out[i].Rules = append(out[i].Rules, rule) }
			continue
		}
		index[domain] = len(out)
		out = append(out, domainResult{Rules: []string{rule}, Domain: domain})
	}
	return out, s.Err()
}

func main() {
	start := time.Now()
	proxyRules, err := loadRules(proxyInputPath)
	if err != nil { fatal(err) }
	directRules, err := loadRules(directInputPath)
	if err != nil { fatal(err) }
	if len(proxyRules)+len(directRules) == 0 { fatal(fmt.Errorf("no DOMAIN or DOMAIN-SUFFIX rules found")) }

	rules := mergeRules(proxyRules, directRules)
	fmt.Printf("Proxy.txt：%d 个域名；Direct.txt：%d 个域名；合并去重：%d 个域名。\\n", len(proxyRules), len(directRules), len(rules))

	ctx, cancel := context.WithTimeout(context.Background(), runBudget)
	defer cancel()
	client := newDNSClient()
	defer client.CloseIdleConnections()

	if err := preflight(ctx, client); err != nil { fatal(err) }
	fmt.Println("DNS 预检通过，开始第一轮全量检测。")
	indices := make([]int, len(rules))
	for i := range indices { indices[i] = i }
	runRound(ctx, client, rules, indices, 1)

	candidates := nxCandidates(rules, 1)
	fmt.Printf("第一轮完成：%d 个域名，%d 个进入复查。\\n", len(rules), len(candidates))
	if len(candidates) > 0 {
		if !wait(ctx, secondWait) { markPending(rules, candidates, "检测时间预算不足，未完成第二轮") }
		if ctx.Err() == nil {
			runRound(ctx, client, rules, candidates, 2)
			if ctx.Err() != nil {
				for _, i := range candidates {
					if rules[i].R2A == nil { rules[i].Category = "检测时间预算不足，第二轮未完成" }
				}
			}
			candidates = nxCandidates(rules, 2)
			fmt.Printf("第二轮完成：%d 个域名仍需第三轮复查。\\n", len(candidates))
		} else { candidates = nil }
	}
	if len(candidates) > 0 {
		if !wait(ctx, thirdWait) { markPending(rules, candidates, "检测时间预算不足，未完成第三轮") }
		if ctx.Err() == nil {
			runRound(ctx, client, rules, candidates, 3)
			if ctx.Err() != nil {
				for _, i := range candidates {
					if rules[i].R3A == nil { rules[i].Category = "检测时间预算不足，第三轮未完成" }
				}
			}
		}
	}

	for i := range rules {
		r := &rules[i]
		switch {
		case strings.HasPrefix(r.Category, "检测时间预算不足"):
		case r.R3A != nil && allNX(r.R3A, r.R3AAAA):
			r.Category = "三轮均返回 NXDOMAIN"
		case r.R3A != nil:
			r.Category = "第三轮复查结果：" + classify(summarize(r.R3A), summarize(r.R3AAAA))
		case r.R2A != nil:
			r.Category = "第二轮复查结果：" + classify(summarize(r.R2A), summarize(r.R2AAAA))
		}
	}
	for i := range rules {
		if rules[i].Category == "" { rules[i].Category = "查询不完整/时间预算耗尽" }
	}

	end := time.Now()
	if err := writeReport(proxyOutputPath, "Proxy.txt", selectResults(proxyRules, rules), start, end); err != nil { fatal(err) }
	if err := writeReport(directOutputPath, "Direct.txt", selectResults(directRules, rules), start, end); err != nil { fatal(err) }
	fmt.Printf("检测完成：%d 个合并域名，耗时 %s。报告：%s、%s\\n", len(rules), end.Sub(start).Round(time.Second), proxyOutputPath, directOutputPath)
	if ctx.Err() != nil { fmt.Fprintln(os.Stderr, "警告：达到检测时间预算，部分复查未完成。") }
}

func mergeRules(groups ...[]domainResult) []domainResult {
	index := make(map[string]int)
	var out []domainResult
	for _, group := range groups {
		for _, r := range group {
			if i, ok := index[r.Domain]; ok {
				for _, rule := range r.Rules {
					if !contains(out[i].Rules, rule) { out[i].Rules = append(out[i].Rules, rule) }
				}
				continue
			}
			index[r.Domain] = len(out)
			out = append(out, domainResult{Rules: append([]string(nil), r.Rules...), Domain: r.Domain})
		}
	}
	return out
}

func selectResults(source, all []domainResult) []domainResult {
	index := make(map[string]int, len(all))
	for i := range all { index[all[i].Domain] = i }
	out := make([]domainResult, 0, len(source))
	for _, r := range source {
		if i, ok := index[r.Domain]; ok {
			result := all[i]
			result.Rules = append([]string(nil), r.Rules...)
			out = append(out, result)
		}
	}
	return out
}

func preflight(ctx context.Context, c *dnsClient) error {
	var b [6]byte
	if _, err := rand.Read(b[:]); err != nil { return err }
	random := "nx-" + hex.EncodeToString(b[:]) + ".invalid"
	for _, p := range providers {
		a := c.query(ctx, p, "example.com", 1)
		nx := c.query(ctx, p, random, 1)
		if a.Status == "NOERROR" && len(a.IPs) > 0 && nx.Status == "NXDOMAIN" {
			activeProviders = append(activeProviders, p)
		} else {
			fmt.Printf("DNS 预检未通过，暂不使用 %s：example.com=%s，随机域名=%s\n", p.name, a.Status, nx.Status)
		}
	}
	if len(activeProviders) < 2 { return fmt.Errorf("可用 DNS 服务不足两家，终止检测") }
	fmt.Printf("DNS 预检通过：%d/%d 家服务可用。\n", len(activeProviders), len(providers))
	return nil
}

func dnsProviders() []dnsProvider {
	if len(activeProviders) == 0 { return providers }
	return activeProviders
}

func runRound(ctx context.Context, c *dnsClient, rules []domainResult, indices []int, round int) {
	jobs := make(chan int)
	var wg sync.WaitGroup
	var done atomic.Int64
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range jobs {
				r := &rules[idx]
				if ctx.Err() != nil {
					r.Category = "检测时间预算不足，复查未完成"
					continue
				}
				if !validDomain(r.Domain) {
					r.Category = "域名格式无效或暂不支持"
				} else {
					a, v6 := queryDomain(ctx, c, r.Domain)
					switch round {
					case 1: r.A, r.AAAA = a, v6
					case 2: r.R2A, r.R2AAAA = a, v6
					case 3: r.R3A, r.R3AAAA = a, v6
					}
					if round == 1 { r.Category = classify(summarize(a), summarize(v6)) }
				}
				n := done.Add(1)
				if round == 1 && (n%progressStep == 0 || n == int64(len(indices))) {
					fmt.Printf("第一轮进度：%d/%d（%.1f%%）\n", n, len(indices), float64(n)*100/float64(len(indices)))
				}
			}
		}()
	}
	for _, idx := range indices {
		if ctx.Err() != nil { break }
		jobs <- idx
	}
	close(jobs)
	wg.Wait()
}

func queryDomain(ctx context.Context, c *dnsClient, domain string) (map[string]dnsResult, map[string]dnsResult) {
	a := queryAll(ctx, c, domain, 1)
	if summarize(a).hasIP { return a, nil }
	return a, queryAll(ctx, c, domain, 28)
}

func nxCandidates(rules []domainResult, round int) []int {
	var out []int
	for i := range rules {
		r := &rules[i]
		var a, v6 map[string]dnsResult
		if round == 1 { a, v6 = r.A, r.AAAA } else { a, v6 = r.R2A, r.R2AAAA }
		if allNX(a, v6) { out = append(out, i) }
	}
	return out
}

func allNX(a, v6 map[string]dnsResult) bool {
	if len(a) != len(dnsProviders()) || len(v6) != len(dnsProviders()) { return false }
	for _, p := range dnsProviders() {
		if a[p.name].Status != "NXDOMAIN" || v6[p.name].Status != "NXDOMAIN" { return false }
	}
	return true
}

func markPending(rules []domainResult, indices []int, message string) {
	for _, i := range indices { rules[i].Category = message }
}

func wait(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C: return true
	case <-ctx.Done(): return false
	}
}

func queryAll(ctx context.Context, c *dnsClient, domain string, qtype uint16) map[string]dnsResult {
	out := make(map[string]dnsResult, len(dnsProviders()))
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, p := range dnsProviders() {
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
		case "NXDOMAIN": s.nx++
		case "NODATA": s.nodata++
		case "NOERROR":
		default: s.failed++
		}
	}
	return s
}

func validDomain(domain string) bool {
	if len(domain) == 0 || len(domain) > 253 || strings.Contains(domain, "..") { return false }
	for _, label := range strings.Split(domain, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' { return false }
		for _, c := range []byte(label) {
			if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') { return false }
		}
	}
	return true
}

func contains(values []string, value string) bool {
	for _, v := range values { if v == value { return true } }
	return false
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func classify(a, v6 dnsSummary) string {
	if a.hasIP {
		if a.failed > 0 || a.nx+a.nodata > 0 { return "DNS 有地址（服务结果不一致）" }
		return "DNS 有地址"
	}
	switch {
	case v6.hasIP && a.nx > 0: return "DNS 结果冲突（A NXDOMAIN / AAAA 有地址）"
	case v6.hasIP && a.cname:
		if a.failed+a.nodata+v6.failed+v6.nx+v6.nodata > 0 { return "CNAME 指向 IPv6 地址（服务结果不一致）" }
		return "CNAME 指向 IPv6 地址"
	case v6.hasIP:
		if a.failed+v6.failed > 0 || v6.nx+v6.nodata > 0 { return "存在 IPv6（DNS 服务结果不一致）" }
		return "IPv6-only"
	case a.cname || v6.cname:
		if a.failed+v6.failed > 0 || a.cname && a.nx+a.nodata > 0 || v6.cname && v6.nx+v6.nodata > 0 { return "存在 CNAME（DNS 结果不一致）" }
		return "存在 CNAME（未取得地址）"
	case a.failed+v6.failed > 0: return "查询不完整/待复查"
	case a.nx == len(dnsProviders()) && v6.nx == len(dnsProviders()): return "所有可用 DNS 均返回 NXDOMAIN"
	case a.nx == len(dnsProviders()): return "A 查询均 NXDOMAIN，AAAA 结果不同"
	default: return "未发现 A/AAAA 地址记录"
	}
}
