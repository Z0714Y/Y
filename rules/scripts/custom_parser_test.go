package main

import (
	"reflect"
	"strings"
	"testing"
)

// 验证自动识别并解析不同规则列表格式。
func TestParseRuleListAutoRules(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    []string
		wantErr bool
	}{
		{
			name:  "domain and Quantumult X aliases",
			input: "example.COM\nHOST-SUFFIX,Example.ORG\nHOST-KEYWORD,Google\nIP6-CIDR,2001:db8::1/64",
			want: []string{
				"DOMAIN,example.com",
				"DOMAIN-SUFFIX,example.org",
				"DOMAIN-KEYWORD,google",
				"IP-CIDR6,2001:db8::/64",
			},
		},
		{
			name:  "IPv4 network and ASN",
			input: "192.0.2.7/24\nIP-ASN,AS00123",
			want:  []string{"IP-CIDR,192.0.2.0/24", "IP-ASN,123"},
		},
		{
			name:  "domain wildcard and GeoIP",
			input: "DOMAIN-WILDCARD,*.Example.COM\nGEOIP,cn",
			want:  []string{"DOMAIN-WILDCARD,*.example.com", "GEOIP,CN"},
		},
		{
			name:  "private GeoIP",
			input: "GEOIP,PRIVATE",
			want:  []string{"GEOIP,PRIVATE"},
		},
		{
			name:  "case-insensitive GeoIP type and arbitrary value",
			input: "gEoIp,custom-region_123",
			want:  []string{"GEOIP,CUSTOM-REGION_123"},
		},
		{
			name:  "quoted user agent",
			input: `USER-AGENT,"Mozilla/5.0"`,
			want:  []string{"USER-AGENT,Mozilla/5.0"},
		},
		{
			name:  "deduplicate normalized domains",
			input: "Example.com\nexample.COM.",
			want:  []string{"DOMAIN,example.com"},
		},
		{
			name:    "user agent with quoted trailing field",
			input:   `USER-AGENT,"A,B",policy`,
			wantErr: true,
		},
		{
			name:    "user agent with unquoted trailing field",
			input:   "USER-AGENT,A,B",
			wantErr: true,
		},
		{
			name:    "unclosed quoted field",
			input:   `USER-AGENT,"Mozilla/5.0`,
			wantErr: true,
		},
		{
			name:    "invalid domain",
			input:   "DOMAIN,example..com",
			wantErr: true,
		},
		{
			name:    "empty source",
			input:   " # comment\n// comment",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseRuleListAutoRules(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseRuleListAutoRules() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("parseRuleListAutoRules() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

// 验证自定义规则来源解析。
func TestParseCustomSource(t *testing.T) {
	source := sourceData{Config: inputConfig{Args: inputConfigArgs{URI: "https://example.test/rules"}}}
	fetch := func(uri string) (string, error) {
		if uri != source.Config.Args.URI {
			t.Fatalf("unexpected source URI: %s", uri)
		}
		return "example.com\ninvalid..domain\nHOST-SUFFIX,example.org\nDOMAIN-SUFFIX,azure-apihub.net\u200c\n", nil
	}

	got, err := parseCustomSource(source, fetch)
	if err != nil {
		t.Fatalf("parseCustomSource() error = %v", err)
	}
	want := []string{"DOMAIN,example.com", "DOMAIN-SUFFIX,example.org", "DOMAIN-SUFFIX,azure-apihub.net"}
	if !reflect.DeepEqual(got.Rules, want) {
		t.Fatalf("rules = %#v, want %#v", got.Rules, want)
	}
	if len(got.Warnings) != 1 || len(got.Cleanups) != 1 || !strings.Contains(strings.Join(got.Cleanups[0].Characters, ","), "U+200C ZERO WIDTH NON-JOINER") {
		t.Fatalf("warnings = %#v, cleanups = %#v", got.Warnings, got.Cleanups)
	}
}

// 验证解析时清理域名中的不可见字符。
func TestParseRuleListAutoRulesCleansInvisibleDomainCharacters(t *testing.T) {
	got, err := parseRuleListAuto("DOMAIN-SUFFIX,azure-apihub.net\u200c")
	if err != nil {
		t.Fatalf("parseRuleListAuto() error = %v", err)
	}
	if !reflect.DeepEqual(got.Rules, []string{"DOMAIN-SUFFIX,azure-apihub.net"}) {
		t.Fatalf("rules = %#v", got.Rules)
	}
	if len(got.Cleanups) != 1 ||
		!strings.Contains(strings.Join(got.Cleanups[0].Characters, ","), "U+200C ZERO WIDTH NON-JOINER") ||
		got.Cleanups[0].Domain != "azure-apihub.net" {
		t.Fatalf("cleanup records = %#v", got.Cleanups)
	}
}

// 验证清理过程不会改写合法 Unicode 域名。
func TestCleanCustomDomainInvisibleDoesNotRewriteUnicodeDomain(t *testing.T) {
	if cleaned, chars := cleanCustomDomainInvisible("例子\u200c.example"); cleaned != "" || chars != nil {
		t.Fatalf("unexpected cleanup: %q, %#v", cleaned, chars)
	}
}
