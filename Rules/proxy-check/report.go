package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

func writeReport(path string, results []domainResult, start, end time.Time) error {
	counts := map[string]int{}
	requests := map[string]int{}
	failures := map[string]int{}
	for _, r := range results {
		counts[r.Category]++
		for _, set := range []map[string]dnsResult{r.A, r.AAAA} {
			for name, result := range set {
				requests[name]++
				if result.Status == "ERROR" || strings.HasPrefix(result.Status, "HTTP_") || strings.HasPrefix(result.Status, "RCODE_") {
					failures[name]++
				}
			}
		}
	}

	var b strings.Builder
	fmt.Fprintf(&b, "# Proxy 域名检测报告\n\n- 检测时间：%s\n- 输入文件：`Rules/Proxy.txt`\n- 检测规则：`DOMAIN-SUFFIX`、`DOMAIN`\n- 去重域名：%d\n- DNS 请求总数：%d\n- 总耗时：%s\n\n",
		end.Format("2006-01-02 15:04:05 MST"), len(results), sum(requests), end.Sub(start).Round(time.Millisecond))

	fmt.Fprint(&b, "## 分类统计\n\n")
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(&b, "- %s：%d\n", k, counts[k])
	}

	fmt.Fprint(&b, "\n## DNS 服务统计\n\n| 服务 | 请求数 | 失败数 | 失败率 |\n|---|---:|---:|---:|\n")
	for _, p := range providers {
		n, f := requests[p.name], failures[p.name]
		rate := 0.0
		if n > 0 {
			rate = float64(f) / float64(n) * 100
		}
		fmt.Fprintf(&b, "| %s | %d | %d | %.2f%% |\n", p.name, n, f, rate)
	}

	fmt.Fprint(&b, "\n## 检测明细\n\n| 规则 | 域名 | Cloudflare A | Google A | Quad9 A | AAAA 补查 |\n|---|---|---|---|---|---|\n")
	for _, r := range results {
		fmt.Fprintf(&b, "| %s | `%s` | %s | %s | %s | %s |\n",
			r.Rule, r.Domain, formatDNS(r.A["Cloudflare"]), formatDNS(r.A["Google"]), formatDNS(r.A["Quad9"]), formatDNSMap(r.AAAA))
	}

	fmt.Fprint(&b, "\n## 判定说明\n\n- **DNS 正常**：三家公共 DNS 均返回地址。\n- **DNS 正常（多服务结果不一致）**：至少一家返回地址，但其他服务返回不同结果。\n- **强疑似不存在**：三家公共 DNS 的 A 查询均返回 NXDOMAIN；仍不自动删除。\n- **IPv6-only**：三家 A 查询均无地址，且补查 AAAA 后至少一家返回 IPv6 地址。\n- **无 A/AAAA 记录**：A、AAAA 均无地址；不等于域名未注册。\n- **DNS 查询失败/结果不一致**：网络错误、服务端错误或不同 DNS 结果不一致，不作为删除依据。\n- 本工具不执行 HTTP/HTTPS 可访问性检测，不修改 `Proxy.txt`。\n")
	if err := os.MkdirAll("Rules/proxy-check", 0755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(b.String()), 0644)
}

func sum(values map[string]int) int {
	total := 0
	for _, n := range values {
		total += n
	}
	return total
}

func formatDNS(r dnsResult) string {
	if r.Status == "" {
		return "—"
	}
	if len(r.IPs) > 0 {
		return r.Status + "：" + strings.Join(r.IPs, ", ")
	}
	if r.Err != "" {
		return r.Status + "（" + strings.ReplaceAll(r.Err, "|", "/") + "）"
	}
	return r.Status
}

func formatDNSMap(m map[string]dnsResult) string {
	if len(m) == 0 {
		return "—"
	}
	var a []string
	for _, p := range providers {
		if r, ok := m[p.name]; ok {
			a = append(a, p.name+"="+formatDNS(r))
		}
	}
	return strings.Join(a, "；")
}
