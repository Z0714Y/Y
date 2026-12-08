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
		for _, set := range []map[string]dnsResult{r.A, r.AAAA, r.R2A, r.R2AAAA, r.R3A, r.R3AAAA} {
			for name, v := range set {
				requests[name] += v.Attempts
				if v.Status != "NOERROR" && v.Status != "NODATA" && v.Status != "NXDOMAIN" && v.Status != "" { failures[name]++ }
				if v.Attempts > 1 { retries[name] += v.Attempts - 1 }
			}
		}
	}

	var b strings.Builder
	fmt.Fprintf(&b, "# Proxy 域名检测报告\n\n- 检测时间：%s\n- 输入文件：`Rules/Proxy.txt`\n- 检测规则：`DOMAIN-SUFFIX`、`DOMAIN`\n- 去重域名：%d\n- DNS 请求尝试总数：%d\n- 总耗时：%s\n- 检测方式：全量第一轮；所有通过预检的 DNS 均 NXDOMAIN 的域名最多复查两轮\n- 复查间隔：第二轮 45 秒；第三轮 4 分 30 秒\n\n",
		end.Format("2006-01-02 15:04:05 MST"), len(results), sum(requests), end.Sub(start).Round(time.Millisecond))

	fmt.Fprint(&b, "## 分类统计\n\n| 分类 | 数量 |\n|---|---:|\n")
	keys := make([]string, 0, len(counts))
	for k := range counts { keys = append(keys, k) }
	sort.Strings(keys)
	for _, k := range keys { fmt.Fprintf(&b, "| %s | %d |\n", k, counts[k]) }

	fmt.Fprint(&b, "\n## DNS 服务统计\n\n| 服务 | 请求尝试 | 最终失败 | 重试次数 |\n|---|---:|---:|---:|\n")
	for _, p := range dnsProviders() { fmt.Fprintf(&b, "| %s | %d | %d | %d |\n", p.name, requests[p.name], failures[p.name], retries[p.name]) }

	fmt.Fprint(&b, "\n## 检测明细\n\n| 规则 | 域名 | 第一轮 A | 第一轮 AAAA | 第二轮 | 第三轮 | 最终分类 |\n|---|---|---|---|---|---|---|\n")
	for _, r := range results {
		fmt.Fprintf(&b, "| %s | `%s` | %s | %s | %s | %s | %s |\n",
			strings.Join(r.Rules, "、"), r.Domain, formatDNSMap(r.A), formatDNSMap(r.AAAA),
			formatRound(r.R2A, r.R2AAAA), formatRound(r.R3A, r.R3AAAA), r.Category)
	}

	fmt.Fprint(&b, "\n## 判定说明\n\n- **三轮均返回 NXDOMAIN**：所有通过预检的 DNS 服务在三轮检测中均返回 NXDOMAIN，属于高度疑似失效，仍不能据此自动删除。\n- **第二轮/第三轮复查结果**：只对前一轮所有可用 DNS 均返回 NXDOMAIN 的域名执行。\n- **查询不完整/待复查**：网络、HTTP、响应解析或 DNS 服务异常，不作为域名无效依据。预检失败的 DNS 服务会被排除；至少两家服务通过预检才继续。\n- **未发现 A/AAAA 地址记录**：不代表域名未注册或一定无效。\n- 本工具只检查 DNS，不测试网站 HTTP/HTTPS 可访问性，不修改 `Proxy.txt`。\n- `DOMAIN-SUFFIX` 当前只检测规则中给出的根域名；根域名 NXDOMAIN 不代表所有子域名均不存在。\n")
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
	return v
}

func formatDNSMap(m map[string]dnsResult) string {
	if len(m) == 0 { return "—" }
	var a []string
	for _, p := range dnsProviders() {
		if r, ok := m[p.name]; ok { a = append(a, p.name+"="+formatDNS(r)) }
	}
	return strings.Join(a, "；")
}

func formatRound(a, v6 map[string]dnsResult) string {
	if len(a) == 0 { return "—" }
	return "A[" + formatDNSMap(a) + "] AAAA[" + formatDNSMap(v6) + "]"
}

func cleanCell(s string) string {
	s = strings.ReplaceAll(s, "|", "/")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	return s
}
