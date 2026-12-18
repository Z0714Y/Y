package main

import (
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"strings"
	"testing"

	"github.com/maxmind/mmdbwriter"
	"github.com/maxmind/mmdbwriter/mmdbtype"
	"github.com/oschwald/maxminddb-golang/v2"
	"go4.org/netipx"
)

// 验证请求协议限制、授权头传递及响应体大小上限。
func TestRequestHTTPValidatesHTTPSAndResponseSize(t *testing.T) {
	if _, _, err := requestHTTP(http.MethodGet, "http://example.com", nil, nil, 16, false); err == nil {
		t.Fatal("insecure URL was accepted")
	}

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Error("authorization header was not forwarded")
		}
		_, _ = w.Write([]byte("response"))
	}))
	defer server.Close()

	previousClient := client
	client = server.Client()
	defer func() { client = previousClient }()

	headers := make(http.Header)
	headers.Set("Authorization", "Bearer test-token")
	body, status, err := requestHTTP(http.MethodGet, server.URL, nil, headers, 16, false)
	if err != nil {
		t.Fatal(err)
	}
	if status != http.StatusOK || string(body) != "response" {
		t.Fatalf("requestHTTP() = (%q, %d), want (%q, %d)", body, status, "response", http.StatusOK)
	}

	if _, _, err := requestHTTP(http.MethodGet, server.URL, nil, headers, 4, false); err == nil {
		t.Fatal("oversized response was accepted")
	}
}

// 验证配置字段、输入输出定义、路径及 JSON 内容的合法性。
func TestReadGeoIPConfigRejectsInvalidFields(t *testing.T) {
	valid := `{"input":[{"name":"source","type":"private","target":"cn","enabled":true}],"output":[{"target":"cn","args":{"path":"./output/cn.mmdb"}}]}`
	cases := []struct {
		name string
		data string
	}{
		{"wrong enabled type", `{"input":[{"name":"source","type":"private","target":"cn","enabled":"true"}],"output":[]}`},
		{"legacy field", `{"input":[{"name":"source","type":"private","target":"cn","enabled":true,"database":"cn"}],"output":[]}`},
		{"empty input", `{"input":[],"output":[]}`},
		{"missing output", `{"input":[]}`},
		{"multiple JSON values", valid + ` {}`},
		{"missing name", `{"input":[{"type":"private","target":"cn","enabled":true}],"output":[{"target":"cn","args":{"path":"./output/cn.mmdb"}}]}`},
		{"duplicate name", `{"input":[{"name":"source","type":"private","target":"cn","enabled":true},{"name":"source","type":"private","target":"cn","enabled":true}],"output":[{"target":"cn","args":{"path":"./output/cn.mmdb"}}]}`},
		{"unsupported type", `{"input":[{"name":"source","type":"unknown","target":"cn","enabled":true}],"output":[{"target":"cn","args":{"path":"./output/cn.mmdb"}}]}`},
		{"wrong target", `{"input":[{"name":"source","type":"maxmindMMDB","target":"cn","enabled":true,"args":{"path":"./private/ASN.mmdb"}}],"output":[{"target":"cn","args":{"path":"./output/cn.mmdb"}}]}`},
		{"missing text URI", `{"input":[{"name":"source","type":"text","target":"cn","enabled":true,"args":{"onlyIPType":"ipv4"}}],"output":[{"target":"cn","args":{"path":"./output/cn.mmdb"}}]}`},
		{"insecure text URI", `{"input":[{"name":"source","type":"text","target":"cn","enabled":true,"args":{"uri":"http://example.com/cn.txt","onlyIPType":"ipv4"}}],"output":[{"target":"cn","args":{"path":"./output/cn.mmdb"}}]}`},
		{"path traversal", `{"input":[{"name":"source","type":"maxmindMMDB","target":"asn","enabled":true,"args":{"path":"../../outside.mmdb"}}],"output":[{"target":"asn","args":{"path":"./output/asn.mmdb"}}]}`},
		{"unknown output target", `{"input":[{"name":"source","type":"private","target":"cn","enabled":true}],"output":[{"target":"other","args":{"path":"./output/other.mmdb"}}]}`},
		{"missing output path", `{"input":[{"name":"source","type":"private","target":"cn","enabled":true}],"output":[{"target":"cn"}]}`},
		{"duplicate output target", `{"input":[{"name":"source","type":"private","target":"cn","enabled":true}],"output":[{"target":"cn","args":{"path":"./output/one.mmdb"}},{"target":"cn","args":{"path":"./output/two.mmdb"}}]}`},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			config, err := parseConfig([]byte(item.data))
			if err == nil {
				err = validateConfig(config)
			}
			if err == nil {
				t.Fatal("invalid configuration was accepted")
			}
		})
	}
	config, err := parseConfig([]byte(valid))
	if err != nil {
		t.Fatalf("valid configuration failed to parse: %v", err)
	}
	if err := validateConfig(config); err != nil {
		t.Fatalf("valid configuration failed validation: %v", err)
	}
	if _, err := parseConfig(append([]byte(valid), 0xff)); err == nil {
		t.Fatal("invalid UTF-8 was accepted")
	}
	if _, err := parseConfig(make([]byte, (1<<20)+1)); err == nil {
		t.Fatal("oversized configuration was accepted")
	}
}

// 验证 ASN 与 CN 输出配置分别校验，互不干扰。
func TestValidateOutputConfigIsolatesDatabaseOutputs(t *testing.T) {
	config := geoIPConfig{Output: []geoIPOutput{
		{Target: "cn", Args: geoIPOutputArgs{Path: "./output/cn.mmdb"}},
		{Target: "asn", Args: geoIPOutputArgs{Path: "./wrong/wrong.mmdb"}},
	}}

	if _, err := validateOutputConfig(config, "cn"); err != nil {
		t.Fatalf("valid CN output was blocked by invalid ASN output: %v", err)
	}
	if _, err := validateOutputConfig(config, "asn"); err == nil {
		t.Fatal("invalid ASN output unexpectedly passed validation")
	}

	config.Output = []geoIPOutput{
		{Target: "cn", Args: geoIPOutputArgs{Path: "./wrong/wrong.mmdb"}},
		{Target: "asn", Args: geoIPOutputArgs{Path: "./output/asn.mmdb"}},
	}

	if _, err := validateOutputConfig(config, "asn"); err != nil {
		t.Fatalf("valid ASN output was blocked by invalid CN output: %v", err)
	}
	if _, err := validateOutputConfig(config, "cn"); err == nil {
		t.Fatal("invalid CN output unexpectedly passed validation")
	}
}

// 验证不提供 Country 模板时仍可构建中国数据库。
func TestBuildCNDatabaseWithoutCountryMMDB(t *testing.T) {
	builder := new(netipx.IPSetBuilder)
	builder.AddPrefix(netip.MustParsePrefix("1.0.0.0/24"))
	builder.AddPrefix(netip.MustParsePrefix("2400:1000::/32"))

	output := t.TempDir() + "/cn.mmdb"
	if err := buildCNDatabase("", output, builder, false); err != nil {
		t.Fatalf("buildCNDatabase without Country.mmdb: %v", err)
	}
	if err := validateCNDatabase(output, false, true); err != nil {
		t.Fatalf("validateCNDatabase without Country.mmdb: %v", err)
	}
}

// 验证启用交叉校验时必须提供有效的 Country 模板。
func TestCNBuildRequiresValidCountryMMDBForCrossCheck(t *testing.T) {
	invalidPath := t.TempDir() + "/Country.mmdb"
	if err := os.WriteFile(invalidPath, []byte("not an MMDB"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name, countryDB, wantErr string
	}{
		{"missing template", "", "MaxMind template Country.mmdb is required"},
		{"invalid template", invalidPath, "MaxMind template Country.mmdb validation failed"},
	} {
		t.Run(test.name, func(t *testing.T) {
			enabled := true
			inputs := []geoIPInput{
				{Target: "cn", Type: "text", Enabled: &enabled, Args: geoIPInputArgs{URI: "https://example.com/cn.txt", OnlyIPType: "ipv4"}},
			}
			if test.countryDB != "" {
				inputs = append([]geoIPInput{
					{Target: "cn", Type: "maxmindCountryMMDB", Enabled: &enabled, Args: geoIPInputArgs{Path: test.countryDB}},
				}, inputs...)
			}
			config := geoIPConfig{
				Input: inputs,
				Output: []geoIPOutput{
					{Target: "cn", Args: geoIPOutputArgs{Path: "./output/cn.mmdb"}},
				},
			}
			result := cnBuild(config)
			if result.Success || !strings.Contains(result.Error, test.wantErr) {
				t.Fatalf("cnBuild() = %+v, want error containing %q", result, test.wantErr)
			}
		})
	}
}

// 验证特殊用途地址在生成的中国数据库中不会被错误标记为 CN。
func TestCNDatabaseKeepsSpecialPurposeRangesPrivate(t *testing.T) {
	builder := new(netipx.IPSetBuilder)
	builder.AddPrefix(netip.MustParsePrefix("1.0.0.0/24"))
	builder.AddPrefix(netip.MustParsePrefix("2400:1000::/32"))
	path := t.TempDir() + "/cn.mmdb"
	if err := buildCNDatabase("", path, builder, true); err != nil {
		t.Fatal(err)
	}
	if err := validateCNDatabase(path, true, true); err != nil {
		t.Fatalf("strict CN database validation failed: %v", err)
	}
	if err := validateCNDatabase(path, false, false); err != nil {
		t.Fatalf("historical CN database validation failed: %v", err)
	}

	reader, err := maxminddb.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	tests := []struct {
		address string
		want    string
	}{
		{"10.1.2.3", "PRIVATE"},
		{"192.168.1.1", "PRIVATE"},
		{"127.0.0.1", "PRIVATE"},
		{"169.254.1.1", "PRIVATE"},
		{"fc00::1", "PRIVATE"},
		{"fe80::1", "PRIVATE"},
		{"2001:2::1", "PRIVATE"},
		{"3fff::1", "PRIVATE"},
		{"192.0.0.9", ""},
		{"192.0.0.10", ""},
		{"2001:1::1", ""},
		{"2001:1::2", ""},
		{"2001:1::3", ""},
		{"2001:3::1", ""},
		{"2001:4:112::1", ""},
		{"2001:20::1", ""},
		{"2001:30::1", ""},
		{"2001::1", ""},
		{"2002::1", ""},
	}
	codes := make(map[string]string, len(tests))
	for network := range reader.Networks() {
		var record struct {
			Country struct {
				ISOCode string `maxminddb:"iso_code"`
			} `maxminddb:"country"`
		}
		if err := network.Decode(&record); err != nil {
			t.Fatal(err)
		}
		for _, test := range tests {
			if network.Prefix().Contains(netip.MustParseAddr(test.address)) {
				codes[test.address] = record.Country.ISOCode
			}
		}
	}
	for _, test := range tests {
		if codes[test.address] != test.want {
			t.Errorf("%s country code = %q, want %q", test.address, codes[test.address], test.want)
		}
	}
	for _, address := range []string{"10.1.2.3", "192.168.1.1"} {
		var record struct {
			Country struct {
				ISOCode string `maxminddb:"iso_code"`
			} `maxminddb:"country"`
		}
		if err := reader.Lookup(netip.MustParseAddr(address)).Decode(&record); err != nil {
			t.Fatalf("lookup %s: %v", address, err)
		}
		if !strings.EqualFold(record.Country.ISOCode, "PRIVATE") {
			t.Errorf("lookup %s country code = %q, want PRIVATE", address, record.Country.ISOCode)
		}
	}
}

// 验证不含私有地址记录的历史数据库可通过兼容性校验。
func TestValidateHistoricalCNDatabaseAcceptsNoPrivateRecords(t *testing.T) {
	builder := new(netipx.IPSetBuilder)
	builder.AddPrefix(netip.MustParsePrefix("1.0.0.0/24"))
	builder.AddPrefix(netip.MustParsePrefix("2400:1000::/32"))
	path := t.TempDir() + "/cn.mmdb"
	if err := buildCNDatabase("", path, builder, false); err != nil {
		t.Fatal(err)
	}
	if err := validateCNDatabase(path, false, false); err != nil {
		t.Fatalf("historical CN database without PRIVATE records was rejected: %v", err)
	}
}

// 验证包含旧版私有地址记录的历史数据库仍可兼容读取。
func TestValidateHistoricalCNDatabaseAcceptsLegacyPrivateRecords(t *testing.T) {
	path := t.TempDir() + "/legacy-Country.mmdb"
	writer, err := mmdbwriter.New(mmdbwriter.Options{
		DatabaseType:            "GeoLite2-Country",
		Description:             map[string]string{"en": "Legacy test database"},
		Languages:               []string{"en"},
		BuildEpoch:              1700000000,
		RecordSize:              24,
		IncludeReservedNetworks: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	cnRecord := mmdbtype.Map{"country": mmdbtype.Map{"iso_code": mmdbtype.String("CN")}}
	privateRecord := mmdbtype.Map{"country": mmdbtype.Map{"iso_code": mmdbtype.String("PRIVATE")}}
	for _, item := range []struct {
		prefix string
		record mmdbtype.Map
	}{
		{"1.0.0.0/24", cnRecord},
		{"2400:1000::/32", cnRecord},
		{"10.0.0.0/8", privateRecord},
		{"fc00::/7", privateRecord},
	} {
		if err := writer.Insert(netipx.PrefixIPNet(netip.MustParsePrefix(item.prefix)), item.record); err != nil {
			t.Fatal(err)
		}
	}
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := writer.WriteTo(file); err != nil {
		file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	if err := validateCNDatabase(path, false, false); err != nil {
		t.Fatalf("legacy historical database was rejected: %v", err)
	}
	for _, name := range []string{"Country.mmdb"} {
		if err := validateDatabaseFile(name, path); err == nil {
			t.Errorf("legacy filename %q was accepted", name)
		}
	}
	if err := validateDatabaseFile("cn.mmdb", path); err != nil {
		t.Fatalf("new filename was rejected: %v", err)
	}
	if err := validateCNDatabase(path, false, true); err == nil {
		t.Fatal("strict validation accepted legacy PRIVATE records")
	}

	writer, err = mmdbwriter.New(mmdbwriter.Options{
		DatabaseType:            "GeoLite2-Country",
		Description:             map[string]string{"en": "One-sided legacy test database"},
		Languages:               []string{"en"},
		BuildEpoch:              1700000000,
		RecordSize:              24,
		IncludeReservedNetworks: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range []struct {
		prefix string
		record mmdbtype.Map
	}{
		{"1.0.0.0/24", cnRecord},
		{"2400:1000::/32", cnRecord},
		{"10.0.0.0/8", privateRecord},
	} {
		if err := writer.Insert(netipx.PrefixIPNet(netip.MustParsePrefix(item.prefix)), item.record); err != nil {
			t.Fatal(err)
		}
	}
	file, err = os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := writer.WriteTo(file); err != nil {
		file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	if err := validateCNDatabase(path, false, false); err == nil {
		t.Fatal("historical validation accepted PRIVATE records in only one address family")
	}
}

// 验证 IP 前缀解析及异常输入处理。
func TestParsePrefix(t *testing.T) {
	tests := []struct {
		input string
		want  string
		valid bool
	}{
		{"192.0.2.1", "192.0.2.1/32", true},
		{"192.0.2.129/24", "192.0.2.0/24", true},
		{"::ffff:192.0.2.1", "192.0.2.1/32", true},
		{"::ffff:192.0.2.0/120", "192.0.2.0/24", true},
		{"1.0.0.0/8", "1.0.0.0/8", true},
		{"2400::/16", "2400::/16", true},
		{"0.0.0.0/0", "", false},
		{"::/0", "", false},
		{"::ffff:0:0/96", "", false},
		{"::ffff:192.0.2.0/95", "", false},
		{"not-an-ip", "", false},
	}

	for _, test := range tests {
		got, err := parsePrefix(test.input)
		if test.valid {
			if err != nil {
				t.Errorf("parsePrefix(%q): %v", test.input, err)
				continue
			}
			if got.String() != test.want {
				t.Errorf("parsePrefix(%q) = %s, want %s", test.input, got, test.want)
			}
		} else if err == nil {
			t.Errorf("parsePrefix(%q) unexpectedly succeeded: %s", test.input, got)
		}
	}
}

// 验证文本 IP 地址范围的解析。
func TestParseTextIPRanges(t *testing.T) {
	builder := new(netipx.IPSetBuilder)
	data := []byte("\ufeff192.0.2.0/24\n# comment\n198.51.100.1\ninvalid\n")

	count, err := parseTextIPRanges(builder, data, "ipv4")
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("valid count = %d, want 2", count)
	}

	set, err := builder.IPSet()
	if err != nil {
		t.Fatal(err)
	}
	for _, address := range []string{"192.0.2.1", "198.51.100.1"} {
		if !set.Contains(netip.MustParseAddr(address)) {
			t.Errorf("result does not contain %s", address)
		}
	}

	empty := new(netipx.IPSetBuilder)
	if _, err := parseTextIPRanges(empty, []byte("2001:db8::/32\n"), "ipv4"); err == nil {
		t.Fatal("expected address-family mismatch to fail")
	}
	if _, err := parseTextIPRanges(empty, []byte("::/0\n"), "ipv6"); err == nil {
		t.Fatal("expected overly broad IPv6 prefix to fail")
	}
	emptySet, err := empty.IPSet()
	if err != nil {
		t.Fatal(err)
	}
	if len(emptySet.Prefixes()) != 0 {
		t.Fatal("failed source modified the destination set")
	}
}

// 验证中国前缀处理始终剔除保留地址。
func TestProcessCNPrefixesAlwaysExcludesReservedRanges(t *testing.T) {
	builder := new(netipx.IPSetBuilder)
	builder.AddPrefix(netip.MustParsePrefix("10.0.0.0/8"))
	builder.AddPrefix(netip.MustParsePrefix("2001::/32"))
	builder.AddPrefix(netip.MustParsePrefix("2002::/16"))
	builder.AddPrefix(netip.MustParsePrefix("1.1.1.0/24"))

	if err := processCNPrefixes(builder); err != nil {
		t.Fatal(err)
	}
	set, err := builder.IPSet()
	if err != nil {
		t.Fatal(err)
	}
	if set.Contains(netip.MustParseAddr("10.1.2.3")) {
		t.Error("reserved address remained in CN set")
	}
	if set.Contains(netip.MustParseAddr("2001::1")) {
		t.Error("Teredo alias range remained in CN set")
	}
	if set.Contains(netip.MustParseAddr("2002::1")) {
		t.Error("6to4 alias range remained in CN set")
	}
	if !set.Contains(netip.MustParseAddr("1.1.1.1")) {
		t.Error("public address was removed")
	}
}

// 验证损坏的历史数据库文件会被拒绝。
func TestValidateDatabaseFileRejectsCorruptHistory(t *testing.T) {
	path := t.TempDir() + "/corrupt.mmdb"
	if err := os.WriteFile(path, []byte("not an MMDB database"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"cn.mmdb", "Country.mmdb", "asn.mmdb"} {
		if err := validateDatabaseFile(name, path); err == nil {
			t.Errorf("validateDatabaseFile(%q) accepted corrupt data", name)
		}
	}
}

// 验证打开 MMDB 前会检查文件大小上限。
func TestOpenValidatedMMDBRejectsOversizedFile(t *testing.T) {
	file, err := os.CreateTemp(t.TempDir(), "oversized-*.mmdb")
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Truncate(maxDatabaseBytes + 1); err != nil {
		file.Close()
		t.Fatal(err)
	}
	path := file.Name()
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := openValidatedMMDB(path, "GeoLite2-Country"); err == nil {
		t.Fatal("expected oversized MMDB file to be rejected")
	}
}

// 验证特殊用途地址集合正确处理全球可达例外网段。
func TestSpecialPurposeIPSetExcludesGloballyReachableExceptions(t *testing.T) {
	sets, err := loadPrivateIPSets()
	if err != nil {
		t.Fatal(err)
	}
	set := sets.reserved
	for _, address := range []string{
		"192.0.0.9",
		"192.0.0.10",
		"192.31.196.1",
		"192.52.193.1",
		"64:ff9b::1",
		"2001:1::1",
		"2001:3::1",
		"2001:4:112::1",
		"2001:20::1",
		"2001:30::1",
		"2620:4f:8000::1",
	} {
		if set.Contains(netip.MustParseAddr(address)) {
			t.Errorf("globally reachable exception %s remained in the special-purpose set", address)
		}
	}
	for _, address := range []string{
		"10.0.0.1",
		"192.0.0.8",
		"2001::1",
		"2002::1",
		"2001:2::1",
		"2001:db8::1",
		"64:ff9b:1::1",
		"100:0:0:1::1",
		"3fff::1",
	} {
		if !set.Contains(netip.MustParseAddr(address)) {
			t.Errorf("special-purpose address %s is missing from the special-purpose set", address)
		}
	}
}

// 验证 PRIVATE 写入集合排除由 MMDB writer 自动处理的 IPv6 过渡别名网段。
func TestWriterIPSetExcludesIPv6TransitionAliasNetworks(t *testing.T) {
	builder := new(netipx.IPSetBuilder)
	builder.AddPrefix(netip.MustParsePrefix("1.0.0.0/24"))
	builder.AddPrefix(netip.MustParsePrefix("2400:1000::/32"))
	path := t.TempDir() + "/cn.mmdb"
	if err := buildCNDatabase("", path, builder, true); err != nil {
		t.Fatal(err)
	}
	reader, err := openValidatedMMDB(path, "GeoLite2-Country")
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	for _, address := range []string{"2001::1", "2002::1"} {
		var record struct {
			Country struct {
				ISOCode string `maxminddb:"iso_code"`
			} `maxminddb:"country"`
		}
		if err := reader.Lookup(netip.MustParseAddr(address)).Decode(&record); err != nil {
			t.Fatal(err)
		}
		if record.Country.ISOCode == "PRIVATE" {
			t.Errorf("IPv6 transition alias %s was explicitly inserted as PRIVATE", address)
		}
	}
	var record struct {
		Country struct {
			ISOCode string `maxminddb:"iso_code"`
		} `maxminddb:"country"`
	}
	if err := reader.Lookup(netip.MustParseAddr("2001:2::1")).Decode(&record); err != nil {
		t.Fatal(err)
	}
	if record.Country.ISOCode != "PRIVATE" {
		t.Fatal("non-aliased special-purpose range was not inserted as PRIVATE")
	}
}

// 验证快照存在性判断。
func TestHasSnapshot(t *testing.T) {
	tests := []struct {
		name     string
		snapshot map[string][]byte
		want     bool
	}{
		{"both databases", map[string][]byte{"cn.mmdb": {1}, "asn.mmdb": {1}}, true},
		{"CN only", map[string][]byte{"cn.mmdb": {1}}, true},
		{"ASN only", map[string][]byte{"asn.mmdb": {1}}, true},
		{"empty CN", map[string][]byte{"cn.mmdb": {}, "asn.mmdb": {1}}, true},
		{"empty snapshot", map[string][]byte{}, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := hasSnapshot(test.snapshot); got != test.want {
				t.Fatalf("hasSnapshot() = %t, want %t", got, test.want)
			}
		})
	}
}

// 验证不同数据库的发布准备相互独立。
func TestPrepareDatabasePublicationIsIndependent(t *testing.T) {
	dir := t.TempDir()
	cnPath, asnPath := dir+"/cn.mmdb", dir+"/asn.mmdb"
	cnData, asnData := []byte("cn database"), []byte("asn database")
	if err := os.WriteFile(cnPath, cnData, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(asnPath, asnData, 0600); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		result buildResult
		want   string
	}{
		{"CN only, ASN disabled", buildResult{CN: databaseResult{Success: true, Path: cnPath, SHA256: sha256Bytes(cnData)}, ASN: databaseResult{Disabled: true}}, "cn.mmdb"},
		{"CN only, ASN failed", buildResult{CN: databaseResult{Success: true, Path: cnPath, SHA256: sha256Bytes(cnData)}, ASN: databaseResult{Error: "ASN build failed"}}, "cn.mmdb"},
		{"ASN only, CN disabled", buildResult{CN: databaseResult{Disabled: true}, ASN: databaseResult{Success: true, Path: asnPath, SHA256: sha256Bytes(asnData)}}, "asn.mmdb"},
		{"ASN only, CN failed", buildResult{CN: databaseResult{Error: "CN build failed"}, ASN: databaseResult{Success: true, Path: asnPath, SHA256: sha256Bytes(asnData)}}, "asn.mmdb"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, successful, rebuilt, _ := prepareDatabasePublication(test.result, nil, nil)
			if len(successful) != 1 || len(successful[test.want]) == 0 || !rebuilt[test.want] {
				t.Fatalf("successful=%v rebuilt=%v, want only %s", successful, rebuilt, test.want)
			}
		})
	}
}

// 验证快照文件与 Release 资产分别生成。
func TestWritePublicationSnapshotSeparatesSnapshotAndRelease(t *testing.T) {
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(oldDir)

	envPath := dir + "/github-env"
	if err := os.WriteFile(envPath, nil, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GITHUB_ENV", envPath)
	snapshot := map[string][]byte{
		"cn.mmdb":  []byte("new CN"),
		"asn.mmdb": []byte("retained ASN"),
	}
	successful := map[string][]byte{"cn.mmdb": []byte("new CN")}
	if err := writePublicationSnapshot(snapshot, successful, map[string]bool{"cn.mmdb": true}); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile("publish/asn.mmdb"); err != nil || string(data) != "retained ASN" {
		t.Fatalf("retained ASN snapshot = %q, err=%v", data, err)
	}
	if data, err := os.ReadFile("release/cn.mmdb"); err != nil || string(data) != "new CN" {
		t.Fatalf("CN release asset = %q, err=%v", data, err)
	}
	if _, err := os.Stat("release/asn.mmdb"); !os.IsNotExist(err) {
		t.Fatalf("disabled ASN must not be a Release asset, err=%v", err)
	}
	env, err := os.ReadFile(envPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(env), "CN_REBUILT=true") || !strings.Contains(string(env), "ASN_REBUILT=false") {
		t.Fatalf("unexpected publication environment: %s", env)
	}
}

// 验证覆盖率下降阈值判断。
func TestCoverageDropped(t *testing.T) {
	tests := []struct {
		current  int64
		previous int64
		want     bool
	}{
		{100, 100, false},
		{80, 100, false},
		{79, 100, true},
		{0, 100, true},
		{0, 0, false},
	}
	for _, test := range tests {
		if got := coverageDropped(big.NewInt(test.current), big.NewInt(test.previous)); got != test.want {
			t.Errorf("coverageDropped(%d, %d) = %t, want %t", test.current, test.previous, got, test.want)
		}
	}
}

// 验证中国地址数量统计排除历史私有网段。
func TestCNAddressCountsExcludesLegacyPrivateRanges(t *testing.T) {
	path := t.TempDir() + "/legacy-Country.mmdb"
	writer, err := mmdbwriter.New(mmdbwriter.Options{
		DatabaseType:            "GeoLite2-Country",
		Description:             map[string]string{"en": "Legacy CN test database"},
		Languages:               []string{"en"},
		BuildEpoch:              1700000000,
		RecordSize:              24,
		IncludeReservedNetworks: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	record := mmdbtype.Map{"country": mmdbtype.Map{"iso_code": mmdbtype.String("CN")}}
	for _, prefix := range []string{"10.0.0.0/8", "1.0.0.0/24", "2400:1000::/32"} {
		if err := writer.Insert(netipx.PrefixIPNet(netip.MustParsePrefix(prefix)), record); err != nil {
			t.Fatal(err)
		}
	}
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := writer.WriteTo(file); err != nil {
		file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	ipv4, ipv6, err := cnAddressCounts(path)
	if err != nil {
		t.Fatal(err)
	}
	if ipv4.Cmp(big.NewInt(256)) != 0 {
		t.Errorf("IPv4 coverage = %s, want 256", ipv4)
	}
	wantIPv6 := new(big.Int).Lsh(big.NewInt(1), 96)
	if ipv6.Cmp(wantIPv6) != 0 {
		t.Errorf("IPv6 coverage = %s, want %s", ipv6, wantIPv6)
	}
}

// 验证无有效模板时间戳时使用稳定的回退 BuildEpoch。
func TestBuildCNDatabaseUsesStableFallbackEpoch(t *testing.T) {
	tests := []struct {
		name     string
		template bool
	}{
		{name: "without template"},
		{name: "without China template record", template: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			source := ""
			if test.template {
				source = t.TempDir() + "/template.mmdb"
				writer, err := mmdbwriter.New(mmdbwriter.Options{
					DatabaseType:            "GeoLite2-Country",
					Description:             map[string]string{"en": "Test Country database"},
					Languages:               []string{"en"},
					BuildEpoch:              1700000000,
					RecordSize:              24,
					IncludeReservedNetworks: true,
				})
				if err != nil {
					t.Fatal(err)
				}
				record := mmdbtype.Map{"country": mmdbtype.Map{"iso_code": mmdbtype.String("US")}}
				if err := writer.Insert(netipx.PrefixIPNet(netip.MustParsePrefix("1.0.0.0/24")), record); err != nil {
					t.Fatal(err)
				}
				file, err := os.Create(source)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := writer.WriteTo(file); err != nil {
					file.Close()
					t.Fatal(err)
				}
				if err := file.Close(); err != nil {
					t.Fatal(err)
				}
			}

			builder := new(netipx.IPSetBuilder)
			builder.AddPrefix(netip.MustParsePrefix("1.0.0.0/24"))
			builder.AddPrefix(netip.MustParsePrefix("2400:1000::/32"))
			output := t.TempDir() + "/cn.mmdb"
			if err := buildCNDatabase(source, output, builder, false); err != nil {
				t.Fatal(err)
			}
			reader, err := openValidatedMMDB(output, "GeoLite2-Country")
			if err != nil {
				t.Fatal(err)
			}
			defer reader.Close()
			if reader.Metadata.BuildEpoch != 1577836800 {
				t.Fatalf("fallback BuildEpoch = %d, want 1577836800", reader.Metadata.BuildEpoch)
			}
		})
	}
}

// 验证暂存文件存在、非空并通过指定校验器。
func TestValidateStagedFile(t *testing.T) {
	path := t.TempDir() + "/source.bin"
	if err := os.WriteFile(path, []byte("private source"), 0600); err != nil {
		t.Fatal(err)
	}
	called := false
	err := validateStagedFile(path, func(got string) error {
		called = got == path
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("staged file was not passed to validator")
	}
}

// 验证内存数据与文件计算出的 SHA-256 一致。
func TestSHA256Consistency(t *testing.T) {
	const want = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	if got := sha256Bytes([]byte("abc")); got != want {
		t.Fatalf("sha256Bytes() = %s, want %s", got, want)
	}

	path := t.TempDir() + "/data"
	if err := os.WriteFile(path, []byte("abc"), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := sha256File(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("sha256File() = %s, want %s", got, want)
	}
}

// 验证中国模板记录保留 registered_country 等字段。
func TestFindChinaRecordIncludesRegisteredCountry(t *testing.T) {
	template := t.TempDir() + "/template.mmdb"
	writer, err := mmdbwriter.New(mmdbwriter.Options{
		DatabaseType:            "GeoLite2-Country",
		Description:             map[string]string{"en": "Test Country database"},
		Languages:               []string{"en"},
		BuildEpoch:              1700000000,
		RecordSize:              24,
		IncludeReservedNetworks: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	record := mmdbtype.Map{
		"continent": mmdbtype.Map{
			"code": mmdbtype.String("AS"),
		},
		"country": mmdbtype.Map{
			"iso_code": mmdbtype.String("CN"),
		},
		"registered_country": mmdbtype.Map{
			"iso_code": mmdbtype.String("US"),
		},
	}
	if err := writer.Insert(netipx.PrefixIPNet(netip.MustParsePrefix("1.0.0.0/24")), record); err != nil {
		t.Fatal(err)
	}
	file, err := os.Create(template)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := writer.WriteTo(file); err != nil {
		file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	source, err := maxminddb.Open(template)
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()

	got, err := cnRecord(source)
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"continent", "country", "registered_country"} {
		if _, ok := got[mmdbtype.String(field)]; !ok {
			t.Errorf("CN record is missing %q", field)
		}
	}
	registeredCountry, ok := got[mmdbtype.String("registered_country")].(mmdbtype.Map)
	if !ok || registeredCountry[mmdbtype.String("iso_code")] != mmdbtype.String("US") {
		t.Fatalf("registered_country = %#v, want US", got[mmdbtype.String("registered_country")])
	}
	fallbackRecord, err := cnRecord(nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(fallbackRecord) != len(got) {
		t.Fatalf("template record has %d fields, fallback has %d", len(got), len(fallbackRecord))
	}
}

// 验证过滤非中国前缀且保留未被完整分类的地址。
func TestFilterNonChinaPrefixes(t *testing.T) {
	template := t.TempDir() + "/country.mmdb"
	writer, err := mmdbwriter.New(mmdbwriter.Options{
		DatabaseType:            "GeoLite2-Country",
		Description:             map[string]string{"en": "Test Country database"},
		Languages:               []string{"en"},
		BuildEpoch:              1700000000,
		RecordSize:              24,
		IncludeReservedNetworks: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range []struct {
		prefix  string
		country string
	}{
		{"1.0.0.0/24", "CN"},
		{"2.0.0.0/24", "US"},
	} {
		record := mmdbtype.Map{
			"country": mmdbtype.Map{
				"iso_code": mmdbtype.String(item.country),
			},
		}
		if err := writer.Insert(netipx.PrefixIPNet(netip.MustParsePrefix(item.prefix)), record); err != nil {
			t.Fatal(err)
		}
	}
	file, err := os.Create(template)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := writer.WriteTo(file); err != nil {
		file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	builder := new(netipx.IPSetBuilder)
	builder.AddPrefix(netip.MustParsePrefix("1.0.0.0/24"))
	builder.AddPrefix(netip.MustParsePrefix("2.0.0.0/23"))
	candidate, err := builder.IPSet()
	if err != nil {
		t.Fatal(err)
	}
	filtered, err := filterNonChinaPrefixes(candidate, template)
	if err != nil {
		t.Fatal(err)
	}
	if !filtered.Contains(netip.MustParseAddr("1.0.0.1")) {
		t.Fatal("CN range was removed")
	}
	if filtered.Contains(netip.MustParseAddr("2.0.0.1")) {
		t.Fatal("range classified as non-CN was retained")
	}
	if !filtered.Contains(netip.MustParseAddr("2.0.1.1")) {
		t.Fatal("unclassified part of a partially overlapping range was removed")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

// RoundTrip 将测试函数适配为可注入的 HTTP RoundTripper。
func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

// 验证历史快照读取、缺失资源及 HTTP 错误重试。
func TestReadPreviousSnapshot(t *testing.T) {
	tests := []struct {
		name         string
		branchExists bool
		status       int
		wantErr      bool
		wantCalls    int
	}{
		{"missing branch", false, 0, false, 0},
		{"missing current files", true, http.StatusNotFound, false, 2},
		{"historical source unavailable", true, http.StatusServiceUnavailable, true, maxHTTPAttempts},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			calls := 0
			previousClient := client
			client = &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
				calls++
				if test.branchExists && !strings.Contains(request.URL.Path, "/commit-sha/geoip/") {
					t.Fatalf("previous database URL does not use main/GeoIP: %s", request.URL)
				}
				header := make(http.Header)
				if test.status == http.StatusServiceUnavailable {
					header.Set("Retry-After", "0")
				}
				return &http.Response{
					StatusCode: test.status,
					Header:     header,
					Body:       io.NopCloser(strings.NewReader("")),
					Request:    request,
				}, nil
			})}
			defer func() { client = previousClient }()

			hashes, databases, err := readPreviousSnapshot("owner/repo", "commit-sha", test.branchExists)
			if (err != nil) != test.wantErr {
				t.Fatalf("readPreviousSnapshot() error = %v, wantErr %t", err, test.wantErr)
			}
			if calls != test.wantCalls {
				t.Fatalf("HTTP calls = %d, want %d", calls, test.wantCalls)
			}
			if err == nil && (len(hashes) != 0 || len(databases) != 0) {
				t.Fatalf("missing snapshot returned data: hashes=%v databases=%v", hashes, databases)
			}
		})
	}
}
