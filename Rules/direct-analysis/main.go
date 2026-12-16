package main

import (
	"context"
	"encoding/csv"
	"flag"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/oschwald/maxminddb-golang/v2"
)

type rule struct {
	kind   string
	domain string
	custom bool
}

type result struct {
	rule
	status string
	hosts  int
	ips    string
	geoip  string
	err    string
}

type countryRecord struct {
	Country struct {
		ISOCode string \`maxminddb:"iso_code"\`
	} \`maxminddb:"country"\`
}

type lookupResult struct {
	ips        []string
	geoip      []string
	hasCN      bool
	hasOther   bool
	hasPrivate bool
	err        string
}

func main() {
	input := flag.String("input", "../Direct.txt", "Generated Direct rule file")
	custom := flag.String("custom", "../data/direct.txt", "Custom direct rules to protect")
	mmdb := flag.String("mmdb", "../../GeoIP/cn-private.mmdb", "CN GeoIP database")
	subdomains := flag.String("subdomains", "", "Optional file containing known fully qualified subdomains")
	output := flag.String("output", "report", "Output directory")
	workers := flag.Int("workers", 32, "Concurrent DNS lookups")
	timeout := flag.Duration("timeout", 5*time.Second, "DNS timeout per hostname")
	flag.Parse()

	if err := run(*input, *custom, *mmdb, *subdomains, *output, *workers, *timeout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(input, custom, database, subdomains, output string, workers int, timeout time.Duration) error {
	if workers < 1 || timeout <= 0 {
		return fmt.Errorf("workers and timeout must be positive")
	}

	customRules, err := readRuleSet(custom)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("read custom rules: %w", err)
	}
	rules, err := readRules(input, customRules)
	if err != nil {
		return err
	}
	hosts, err := readHosts(subdomains)
	if err != nil {
		return err
	}
	reader, err := maxminddb.Open(database)
	if err != nil {
		return fmt.Errorf("open GeoIP database: %w", err)
	}
	defer reader.Close()

	results := make([]result, len(rules))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for index := range jobs {
				results[index] = analyze(rules[index], hosts, reader, timeout)
			}
		}()
	}
	for index := range rules {
		jobs <- index
	}
	close(jobs)
	wg.Wait()

	if err := os.MkdirAll(output, 0755); err != nil {
		return err
	}
	if err := writeCSV(filepath.Join(output, "direct-analysis.csv"), results); err != nil {
		return err
	}
	if err := writeRules(filepath.Join(output, "direct-candidates.txt"), results, true); err != nil {
		return err
	}
	if err := writeRules(filepath.Join(output, "direct-review.txt"), results, false); err != nil {
		return err
	}
	if err := writeSummary(filepath.Join(output, "summary.md"), results); err != nil {
		return err
	}

	fmt.Printf("Rules: %d\n", len(results))
	counts := map[string]int{}
	for _, item := range results {
		counts[item.status]++
	}
	for _, status := range []string{"CN_CANDIDATE", "NOT_IN_CN_DB", "MIXED", "PRIVATE_ONLY", "DNS_FAILED", "SUFFIX_REVIEW", "CUSTOM_PROTECTED"} {
		fmt.Printf("%s: %d\n", status, counts[status])
	}
	fmt.Printf("Reports: %s\n", output)
	return nil
}

func readRuleSet(path string) (map[string]bool, error) {
	rules, err := readRules(path, nil)
	if err != nil {
		return nil, err
	}
	set := make(map[string]bool, len(rules))
	for _, item := range rules {
		set[item.kind+","+item.domain] = true
	}
	return set, nil
}

func readRules(path string, custom map[string]bool) ([]rule, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var rules []rule
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
			continue
		}
		kind, domain, ok := strings.Cut(line, ",")
		kind, domain = strings.ToUpper(strings.TrimSpace(kind)), strings.TrimSpace(domain)
		if !ok || kind != "DOMAIN" && kind != "DOMAIN-SUFFIX" {
			continue
		}
		domain = strings.TrimSuffix(strings.ToLower(domain), ".")
		if domain == "" || strings.ContainsAny(domain, "*_") {
			continue
		}
		key := kind + "," + domain
		if seen[key] {
			continue
		}
		seen[key] = true
		protected := custom[key] || coveredByCustom(kind, domain, custom)
		rules = append(rules, rule{kind: kind, domain: domain, custom: protected})
	}
	return rules, nil
}

func coveredByCustom(kind, domain string, custom map[string]bool) bool {
	for key := range custom {
		customKind, suffix, ok := strings.Cut(key, ",")
		if !ok || customKind != "DOMAIN-SUFFIX" {
			continue
		}
		if domain == suffix || strings.HasSuffix(domain, "."+suffix) {
			return true
		}
	}
	return false
}

func readHosts(path string) (map[string][]string, error) {
	bySuffix := map[string][]string{}
	if path == "" {
		return bySuffix, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, line := range strings.Split(string(data), "\n") {
		host := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(line)), ".")
		if host == "" || strings.HasPrefix(host, "#") || strings.ContainsAny(host, " /_:*") || seen[host] {
			continue
		}
		seen[host] = true
		parts := strings.Split(host, ".")
		for i := 1; i < len(parts)-1; i++ {
			suffix := strings.Join(parts[i:], ".")
			bySuffix[suffix] = append(bySuffix[suffix], host)
		}
	}
	for suffix := range bySuffix {
		sort.Strings(bySuffix[suffix])
	}
	return bySuffix, nil
}

func analyze(item rule, hosts map[string][]string, reader *maxminddb.Reader, timeout time.Duration) result {
	out := result{rule: item}
	if item.custom {
		out.status = "CUSTOM_PROTECTED"
		return out
	}

	names := []string{item.domain}
	if item.kind == "DOMAIN-SUFFIX" {
		names = append(names, hosts[item.domain]...)
	}
	sort.Strings(names)
	names = unique(names)

	ips := map[string]bool{}
	geoip := map[string]bool{}
	hasCN, hasOther, hasPrivate := false, false, false
	resolved := 0
	var errors []string
	for _, host := range names {
		lookup := lookupHost(host, reader, timeout)
		if lookup.err != "" {
			errors = append(errors, host+": "+lookup.err)
			continue
		}
		resolved++
		for _, ip := range lookup.ips {
			ips[ip] = true
		}
		for _, entry := range lookup.geoip {
			geoip[entry] = true
		}
		hasCN = hasCN || lookup.hasCN
		hasOther = hasOther || lookup.hasOther
		hasPrivate = hasPrivate || lookup.hasPrivate
	}
	out.hosts = resolved
	out.ips = joinSet(ips)
	out.geoip = joinSet(geoip)
	out.err = strings.Join(errors, " | ")

	switch {
	case resolved == 0:
		out.status = "DNS_FAILED"
	case hasCN && (hasOther || hasPrivate):
		out.status = "MIXED"
	case hasCN:
		out.status = "CN_CANDIDATE"
	case hasPrivate && !hasOther:
		out.status = "PRIVATE_ONLY"
	case hasOther:
		out.status = "NOT_IN_CN_DB"
	default:
		out.status = "UNKNOWN"
	}
	if item.kind == "DOMAIN-SUFFIX" {
		out.status = "SUFFIX_REVIEW"
		if len(names) == 1 {
			out.err = appendNote(out.err, "only apex queried; subdomains not enumerated")
		} else {
			out.err = appendNote(out.err, fmt.Sprintf("%d known names sampled; not exhaustive", len(names)))
		}
	}
	return out
}

func lookupHost(host string, reader *maxminddb.Reader, timeout time.Duration) lookupResult {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil || len(ips) == 0 {
		if err != nil {
			return lookupResult{err: err.Error()}
		}
		return lookupResult{err: "no A or AAAA records"}
	}

	out := lookupResult{}
	for _, ip := range ips {
		ip = ip.Unmap()
		if !ip.IsValid() {
			continue
		}
		address := ip.String()
		out.ips = append(out.ips, address)

		var record countryRecord
		err := reader.Lookup(ip).Decode(&record)
		if err != nil {
			out.geoip = append(out.geoip, address+"=NOT_IN_DB")
			out.hasOther = true
			continue
		}
		code := strings.ToUpper(record.Country.ISOCode)
		switch code {
		case "CN":
			out.geoip = append(out.geoip, address+"=CN")
			out.hasCN = true
		case "PRIVATE":
			out.geoip = append(out.geoip, address+"=PRIVATE")
			out.hasPrivate = true
		case "":
			out.geoip = append(out.geoip, address+"=UNKNOWN")
			out.hasOther = true
		default:
			out.geoip = append(out.geoip, address+"="+code)
			out.hasOther = true
		}
	}
	if len(out.ips) == 0 {
		out.err = "no usable IP records"
	}
	sort.Strings(out.ips)
	sort.Strings(out.geoip)
	out.ips = unique(out.ips)
	out.geoip = unique(out.geoip)
	return out
}

func joinSet(values map[string]bool) string {
	items := make([]string, 0, len(values))
	for value := range values {
		items = append(items, value)
	}
	sort.Strings(items)
	return strings.Join(items, ";")
}

func unique(values []string) []string {
	if len(values) < 2 {
		return values
	}
	out := values[:1]
	for _, value := range values[1:] {
		if value != out[len(out)-1] {
			out = append(out, value)
		}
	}
	return out
}

func appendNote(current, note string) string {
	if current == "" {
		return note
	}
	return current + " | " + note
}

func writeCSV(path string, results []result) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	if err := writer.Write([]string{"type", "domain", "status", "custom", "resolved_hosts", "ips", "ip_geoip", "notes"}); err != nil {
		return err
	}
	for _, item := range results {
		if err := writer.Write([]string{item.kind, item.domain, item.status, fmt.Sprint(item.custom), fmt.Sprint(item.hosts), item.ips, item.geoip, item.err}); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}

func writeRules(path string, results []result, candidates bool) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	for _, item := range results {
		include := item.status == "CN_CANDIDATE" && item.kind == "DOMAIN" && !item.custom
		if !candidates {
			include = !include
		}
		if include {
			if _, err := fmt.Fprintf(file, "%s,%s\n", item.kind, item.domain); err != nil {
				return err
			}
		}
	}
	return nil
}

func writeSummary(path string, results []result) error {
	counts := map[string]int{}
	for _, item := range results {
		counts[item.status]++
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	fmt.Fprintln(file, "# Direct GeoIP Analysis")
	fmt.Fprintf(file, "\n- Total rules: %d\n", len(results))
	for _, status := range []string{"CN_CANDIDATE", "NOT_IN_CN_DB", "MIXED", "PRIVATE_ONLY", "DNS_FAILED", "SUFFIX_REVIEW", "CUSTOM_PROTECTED", "UNKNOWN"} {
		fmt.Fprintf(file, "- %s: %d\n", status, counts[status])
	}
	fmt.Fprintln(file, "\nCN_CANDIDATE is only a current DNS observation, not proof that a domain can be deleted.")
	fmt.Fprintln(file, "NOT_IN_CN_DB means no matching entry in this CN-focused database; it does not prove the IP is outside China.")
	fmt.Fprintln(file, "SUFFIX_REVIEW is never automatically treated as redundant. Subdomain samples are incomplete.")
	return nil
}
