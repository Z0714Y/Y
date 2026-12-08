package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

func writeReport(path,source string,results []domainResult,ps []dnsProvider,start,end time.Time) error {
	counts := map[string]int{}
	requests := map[string]int{}
	failures := map[string]int{}
	retries := map[string]int{}
	for _, r := range results {
		counts[r.Category]++
		for _, set := range []map[string]dnsResult{r.A, r.AAAA, r.R2A, r.R2AAAA, r.R3A, r.R3AAAA} {
			for name, v := range set {
				requests[name] += v.Attempts
				if v.Status != "NOERROR" && v.Status != "NODATA" && v.Status != "NXDOMAIN" && v.Status != "" { failures[name]++ }
				if v.Attempts > 1 { retries[name] += v.Attempts - 1 }
			}
		}
	}

	var b strings.Builder
	fmt.Fprintf(&b, "域名检测报告：%s\n", source)
	fmt.Fprintf(&b, "检测时间：%s\n输入规则：%s\n域名数量：%d\nDNS 请求尝试总数：%d\n总耗时：%s\n复查间隔：第二轮 5 秒；第三轮 5 秒\n", end.Format("2006-01-02 15:04:05 MST"), source, len(results), sum(requests), end.Sub(start).Round(time.Millisecond))
	fmt.Fprintln(&b, "\n分类统计")
	keys := make([]string, 0, len(counts))
	for k := range counts { keys = append(keys, k) }
	sort.Strings(keys)
	for _, k := range keys { fmt.Fprintf(&b, "%s：%d\n", k, counts[k]) }

	fmt.Fprintln(&b, "\nDNS 服务统计")
	for _, p := range ps {
		fmt.Fprintf(&b, "%s：请求尝试 %d，最终失败 %d，重试 %d 次\n", p.name, requests[p.name], failures[p.name], retries[p.name])
	}

	fmt.Fprintln(&b, "\n检测明细")
	fmt.Fprintln(&b, "规则\t域名\t第一轮 A\t第一轮 AAAA\t第二轮 A/AAAA\t第三轮 A/AAAA\t最终分类")
	for _, r := range results {
		fmt.Fprintf(&b, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
			strings.Join(r.Rules, "、"), r.Domain, formatDNSMap(r.A,ps), formatDNSMap(r.AAAA,ps),
			formatRound(r.R2A,r.R2AAAA,ps), formatRound(r.R3A,r.R3AAAA,ps), r.Category)
	}

	fmt.Fprintln(&b, "\n判定说明")
	fmt.Fprintln(&b, "三轮均返回 NXDOMAIN：所有通过预检的 DNS 服务在三轮检测中均返回 NXDOMAIN，属于高度疑似失效，不能据此自动删除。")
	fmt.Fprintln(&b, "查询不完整或时间预算耗尽：不作为域名无效依据。")
	fmt.Fprintln(&b, "未发现 A/AAAA 地址记录：不代表域名未注册或一定无效。")
	fmt.Fprintln(&b, "本工具只检查 DNS，不测试网站 HTTP/HTTPS 可访问性，不修改原始规则文件。")
	fmt.Fprintln(&b, "DOMAIN-SUFFIX 只检测规则中给出的根域名；根域名 NXDOMAIN 不代表所有子域名均不存在。")
	return os.WriteFile(path, []byte(b.String()), 0644)
}

func sum(values map[string]int) int {
	total := 0
	for _, n := range values { total += n }
	return total
}

func formatDNS(r dnsResult) string {
	if r.Status == "" { return "—" }
	v := r.Status
	if len(r.IPs) > 0 { v += "：" + strings.Join(r.IPs, ", ") }
	if r.CNAME { v += "（CNAME）" }
	if r.Err != "" { v += "（" + cleanCell(r.Err) + "）" }
	if r.Attempts > 1 { v += fmt.Sprintf("（%d 次）", r.Attempts) }
	if r.HTTPProto != "" { v += " [" + r.HTTPProto + "]" }
	if r.ResponseHeaders != "" { v += " {响应头：" + r.ResponseHeaders + "}" }
	return v
}

func formatDNSMap(m map[string]dnsResult,ps []dnsProvider) string {
	if len(m) == 0 { return "—" }
	var a []string
	for _, p := range ps {
		if r, ok := m[p.name]; ok { a = append(a, p.name+"="+formatDNS(r)) }
	}
	return strings.Join(a, "；")
}

func formatRound(a,v6 map[string]dnsResult,ps []dnsProvider) string {
	if len(a) == 0 { return "—" }
	return "A[" + formatDNSMap(a,ps) + "] AAAA[" + formatDNSMap(v6,ps) + "]"
}

func cleanCell(s string) string {
	s = strings.ReplaceAll(s, "|", "/")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	return s
}

func writeInvalidList(path string, results []domainResult) error {
	var b strings.Builder
	for _, r := range results {
		if r.Category != "三轮均返回 NXDOMAIN" {
			continue
		}
		for _, rule := range r.Rules {
			fmt.Fprintf(&b, "%s,%s\n", rule, r.Domain)
		}
	}
	return os.WriteFile(path, []byte(b.String()), 0644)
}
