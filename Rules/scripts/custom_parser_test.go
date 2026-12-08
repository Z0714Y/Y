package main

import (
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestParseRuleListAuto(t *testing.T) {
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
			got, err := ParseRuleListAuto(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseRuleListAuto() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("ParseRuleListAuto() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestParseCustomSource(t *testing.T) {
	source := sourceData{Config: inputConfig{Args: configArgs{URI: "https://example.test/rules"}}}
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


func TestParseRuleListAutoCleansInvisibleDomainCharacters(t *testing.T) {
  var cleanup string
  got, err := parseRuleListAuto("DOMAIN-SUFFIX,azure-apihub.net\u200c", func(record domainCleanup) {
    cleanup = record.Original + "|" + record.Domain + "|" + strings.Join(record.Characters, ",") + "|" + strconv.Itoa(record.Line)
  })
  if err != nil {
    t.Fatalf("parseRuleListAuto() error = %v", err)
  }
  if !reflect.DeepEqual(got, []string{"DOMAIN-SUFFIX,azure-apihub.net"}) {
    t.Fatalf("rules = %#v", got)
  }
  if !strings.Contains(cleanup, "U+200C ZERO WIDTH NON-JOINER") || !strings.Contains(cleanup, "azure-apihub.net") {
    t.Fatalf("cleanup record = %q", cleanup)
  }
}

func TestCleanCustomDomainInvisibleDoesNotRewriteUnicodeDomain(t *testing.T) {
  if cleaned, chars := cleanCustomDomainInvisible("例子\u200c.example"); cleaned != "" || chars != nil {
    t.Fatalf("unexpected cleanup: %q, %#v", cleaned, chars)
  }
}
