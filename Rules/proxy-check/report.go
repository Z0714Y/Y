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
	retries := map[string]int{}
	for _, r := range results {
		counts[r.Category]++
		for _, set := range []map[string]dnsResult{r.A, r.AAAA} {
			for name, v := range set {
				requests[name] += v.Attempts
				if v.Status != "NOERROR" && v.Status != "NODATA" && v.Status != "NXDOMAIN" && v.Status != "" {
					failures[name]++
				}
				if v.Attempts > 1 {
					retries[name] += v.Attempts - 1
				}
			}
		}
	}

	var b strings.Builder
	fmt.Fprintf(&b, "# Proxy 域名检测报告\n\n- 检测时间：%s\n- 输入文件：`Rules/Proxy.txt`\n- 检测规则：`DOMAIN-SUFFIX`、`DOMAIN`\n- 去重域名：%d\n- DNS 请求尝试总数：%d\n- 总耗时：%s\n- 检测范围：A 记录；无 A 地址时补查 AAAA\n\n",
		end.Format("2006-01-02 15:04:05 MST"), len(results), sum(requests), end.Sub(start).Round(time.Millisecond))

	fmt.Fprint(&b, "## 分类统计\n\n| 分类 | 数量 |\n|---|---:|\n")
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(&b, "| %s | %d |\n", k, counts[k])
	}

	fmt.Fprint(&b, "\n## DNS 服务统计\n\n| 服务 | 请求尝试 | 最终失败 | 重试次数 |\n|---|---:|---:|---:|\n")
	for _, p := range providers {
		fmt.Fprintf(&b, "| %s | %d | %d | %d |\n", p.name, requests[p.name], failures[p.name], retries[p.name])
	}

	fmt.Fprint(&b, "\n## 检测明细\n\n| 规则 | 域名 | Cloudflare A | Google A | Quad9 A | AAAA 补查 |\n|---|---|---|---|---|---|\n")
	for _, r := range results {
		fmt.Fprintf(&b, "| %s | `%s` | %s | %s | %s | %s |\n",
			strings.Join(r.Rules, "、"), r.Domain, formatDNS(r.A["Cloudflare"]), formatDNS(r.A["Google"]), formatDNS(r.A["Quad9"]), formatDNSMap(r.AAAA))
	}

	fmt.Fprint(&b, "\n## 判定说明\n\n- **DNS 有地址**：至少一家公共 DNS 返回 A 地址。\n- **DNS 有地址（服务结果不一致）**：有服务返回地址，但其他服务返回无记录或查询失败。\n- **IPv6-only**：未发现 A 地址，但 AAAA 查询返回 IPv6 地址。\n- **存在 CNAME（未取得地址）**：DNS 返回 CNAME，但本次响应未取得 A/AAAA 地址。域名存在 DNS 记录，不应按无效处理。\n- **三家 DNS 均返回 NXDOMAIN**：三家对 A 和 AAAA 查询均返回 NXDOMAIN；属于强疑似不存在，仍需结合复查，不能仅凭此自动删除。\n- **未发现 A/AAAA 地址记录**：查询成功但未取得地址；不代表域名未注册或一定无效。\n- **查询不完整/待复查**：存在网络、HTTP、响应解析或服务端错误，不能作为无效依据。\n- 域名仅接受 ASCII/ punycode 格式；非 ASCII 国际化域名会列为格式不支持，不会发起 DNS 请求。\n- 本工具只检查 DNS，不测试网站 HTTP/HTTPS 可访问性，不修改 `Proxy.txt`。\n")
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
	v := r.Status
	if len(r.IPs) > 0 {
		v += "：" + strings.Join(r.IPs, ", ")
	}
	if r.CNAME {
		v += "（CNAME）"
	}
	if r.Err != "" {
		v += "（" + cleanCell(r.Err) + "）"
	}
	if r.Attempts > 1 {
		v += fmt.Sprintf("（%d 次）", r.Attempts)
	}
	return v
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

func cleanCell(s string) string {
	s = strings.ReplaceAll(s, "|", "/")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	return s
}
