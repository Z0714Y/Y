package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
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



func TestSyncOne(t *testing.T) {
	file := filepath.Join(t.TempDir(), "test.js")
	body := []byte("const value = 1;\n")

	status, diff, err := syncOne(file, body)
	if err != nil || status != "新增成功" || diff == "" {
		t.Fatalf("新增: status=%q diff=%q err=%v", status, diff, err)
	}
	defer os.Remove(diff)
	data, err := os.ReadFile(diff)
	if err != nil || !strings.Contains(string(data), "+const value = 1;") {
		t.Fatalf("新增差异无效: %v", err)
	}

	status, diff, err = syncOne(file, []byte("const value = 2;\n"))
	if err != nil || status != "更新成功" || diff == "" {
		t.Fatalf("更新: status=%q diff=%q err=%v", status, diff, err)
	}
	defer os.Remove(diff)

	status, diff, err = syncOne(file, []byte("const value = 2;\n"))
	if err != nil || status != "无变化" || diff != "" {
		t.Fatalf("无变化: status=%q diff=%q err=%v", status, diff, err)
	}
}
