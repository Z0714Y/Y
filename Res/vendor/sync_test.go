package main

import (
	"encoding/json"
	"testing"
)

func TestLatestFile(t *testing.T) {
	paths := []string{"JD/JDPure.v2.9.js", "JD/JDPure.v2.10.js", "JD/JDPure.v2.8.js", "JD/Other.v9.js"}
	if got := latestFile(paths, "JDPure"); got != "JD/JDPure.v2.10.js" {
		t.Fatalf("latestFile() = %q", got)
	}
}

func TestReadPrefixes(t *testing.T) {
	tests := []struct {
		raw  string
		want []dynamicPrefix
	}{
		{raw: `{"prefix":"JDPure","path":"Surge/script"}`, want: []dynamicPrefix{{Prefix: "JDPure", Path: "Surge/script"}}},
		{raw: `[{"prefix":"Txvideoad.ipad","path":"QuantumultX/script"},{"prefix":"Txvideoad.surge","path":"Surge/script"}]`, want: []dynamicPrefix{{Prefix: "Txvideoad.ipad", Path: "QuantumultX/script"}, {Prefix: "Txvideoad.surge", Path: "Surge/script"}}},
		{raw: `["legacy-a","legacy-b"]`, want: []dynamicPrefix{{Prefix: "legacy-a"}, {Prefix: "legacy-b"}}},
	}
	for _, tt := range tests {
		got, err := readPrefixes(json.RawMessage(tt.raw))
		if err != nil || len(got) != len(tt.want) {
			t.Fatalf("readPrefixes(%s) = %v, %v", tt.raw, got, err)
		}
		for i := range got {
			if got[i] != tt.want[i] {
				t.Fatalf("readPrefixes(%s) = %v", tt.raw, got)
			}
		}
	}
}

func TestCompareVersion(t *testing.T) {
	if compareVersion("2.10", "2.9") <= 0 || compareVersion("1.2.0", "1.2") != 0 {
		t.Fatal("numeric version comparison failed")
	}
}

func TestFormatParser(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{name: "JSON document with js extension", body: `{"sdk":[],"addata":[]}`, want: "json"},
		{name: "JavaScript object", body: `const config = {"sdk":[]};`, want: "babel"},
		{name: "JSON string in JavaScript", body: `const data = '{"sdk":[]}';`, want: "babel"},
		{name: "Invalid JavaScript", body: `const 2 = {};`, want: "babel"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := formatParser([]byte(tt.body)); got != tt.want {
				t.Fatalf("formatParser() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestIsNonJavaScript(t *testing.T) {
	tests := []struct {
		name string
		body string
		want bool
	}{
		{name: "Surge rules", body: "DOMAIN-SUFFIX,example.com,REJECT\\nIP-CIDR,10.0.0.0/8,DIRECT", want: true},
		{name: "Surge rules with comments", body: "# rules\\nDOMAIN,example.com,REJECT", want: true},
		{name: "rewrite configuration", body: "[rewrite_local]\\n^https?:\\\\/\\\\/example.com url reject\\n[mitm]\\nhostname = example.com", want: true},
		{name: "task configuration", body: "[task_local]\\n0 8 */14 * * https://example.com/task.js, tag=task", want: true},
		{name: "JavaScript containing rule string", body: "const rule = \"DOMAIN,example.com\";\\nfunction main() { return rule; }", want: false},
		{name: "JavaScript with rule string in array", body: "const rules = [\\n  \"DOMAIN,example.com\",\\n];", want: false},
		{name: "JavaScript mixed with configuration-like line", body: "[rewrite_local]\\nconst value = 1;", want: false},
		{name: "invalid JavaScript is not configuration", body: "const rule = \"DOMAIN,example.com\";\\nfunction broken( {", want: false},
		{name: "configuration followed by unknown line", body: "DOMAIN,example.com,REJECT\\nnot-a-known-config-line", want: false},
		{name: "JSON remains eligible for formatting", body: "{\\\"name\\\":\\\"example\\\"}", want: false},
		{name: "empty", body: " \\n\\t", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isNonJavaScript([]byte(tt.body)); got != tt.want {
				t.Fatalf("isNonJavaScript() = %v, want %v", got, tt.want)
			}
		})
	}
}
