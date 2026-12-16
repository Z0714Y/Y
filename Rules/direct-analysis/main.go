package main

import (
	"context"
	"encoding/csv"
	"flag"
	"fmt"
	"net"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/oschwald/maxminddb-golang/v2"
)

type rule struct {
	kind   string
	domain string
}

type result struct {
	rule
	status  string
	ips     string
	geoip   string
	country string
	err     string
}

type countryRecord struct {
	Country struct {
		ISOCode string `maxminddb:"iso_code"`
	} `maxminddb:"country"`
}

func main() {
	input := flag.String("input", "../Direct.txt", "Direct rule file")
	mmdb := flag.String("mmdb", "../../GeoIP/cn-private.mmdb", "CN GeoIP database")
	output := flag.String("output", "direct-analysis.csv", "CSV output")
	workers := flag.Int("workers", 32, "Concurrent DNS lookups")
	timeout := flag.Duration("timeout", 5*time.Second, "DNS timeout per domain")
	flag.Parse()

	if err := run(*input, *mmdb, *output, *workers, *timeout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(input, database, output string, workers int, timeout time.Duration) error {
	if workers < 1 || timeout <= 0 {
		return fmt.Errorf("workers and timeout must be positive")
	}

	rules, err := readRules(input)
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
				results[index] = analyze(rules[index], reader, timeout)
			}
		}()
	}
	for index := range rules {
		jobs <- index
	}
	close(jobs)
	wg.Wait()

	if err := writeCSV(output, results); err != nil {
		return err
	}
	counts := map[string]int{}
	for _, item := range results {
		counts[item.status]++
	}
	fmt.Printf("Rules: %d\n", len(results))
	for _, status := range []string{"CN_CANDIDATE", "NON_CN", "MIXED", "DNS_FAILED", "SUFFIX_REVIEW"} {
		fmt.Printf("%s: %d\n", status, counts[status])
	}
	fmt.Printf("CSV: %s\n", output)
	return nil
}

func readRules(path string) ([]rule, error) {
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
		rules = append(rules, rule{kind: kind, domain: domain})
	}
	return rules, nil
}

func analyze(item rule, reader *maxminddb.Reader, timeout time.Duration) result {
	out := result{rule: item}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", item.domain)
	if err != nil || len(ips) == 0 {
		out.status = "DNS_FAILED"
		if err != nil {
			out.err = err.Error()
		} else {
			out.err = "no A or AAAA records"
		}
		if item.kind == "DOMAIN-SUFFIX" {
			out.status = "SUFFIX_REVIEW"
		}
		return out
	}

	addresses := make([]string, 0, len(ips))
	ipGeoIP := make([]string, 0, len(ips))
	countries := map[string]bool{}
	hasCN, hasOther := false, false
	for _, ip := range ips {
		ip = ip.Unmap()
		if !ip.IsValid() {
			continue
		}
		addresses = append(addresses, ip.String())
		var record countryRecord
		if err := reader.Lookup(ip).Decode(&record); err != nil {
			ipGeoIP = append(ipGeoIP, ip.String()+"=?")
			hasOther = true
			continue
		}
		code := strings.ToUpper(record.Country.ISOCode)
		if code == "" {
			ipGeoIP = append(ipGeoIP, ip.String()+"=?")
			hasOther = true
			continue
		}
		ipGeoIP = append(ipGeoIP, ip.String()+"="+code)
		countries[code] = true
		if code == "CN" {
			hasCN = true
		} else {
			hasOther = true
		}
	}

	sort.Strings(addresses)
	countryList := make([]string, 0, len(countries))
	for code := range countries {
		countryList = append(countryList, code)
	}
	sort.Strings(countryList)
	out.ips = strings.Join(unique(addresses), ";")
	sort.Strings(ipGeoIP)
	out.geoip = strings.Join(ipGeoIP, ";")
	out.country = strings.Join(countryList, ";")

	switch {
	case hasCN && hasOther:
		out.status = "MIXED"
	case hasCN:
		out.status = "CN_CANDIDATE"
	case hasOther:
		out.status = "NON_CN"
	default:
		out.status = "DNS_FAILED"
		out.err = "no usable GeoIP records"
	}
	if item.kind == "DOMAIN-SUFFIX" {
		out.status = "SUFFIX_REVIEW"
	}
	return out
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

func writeCSV(path string, results []result) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	if err := writer.Write([]string{"type", "domain", "status", "ips", "ip_geoip", "countries", "error"}); err != nil {
		return err
	}
	for _, item := range results {
		if err := writer.Write([]string{item.kind, item.domain, item.status, item.ips, item.geoip, item.country, item.err}); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}
