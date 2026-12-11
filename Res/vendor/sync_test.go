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
	if _, err := readPrefixes(json.RawMessage(`["legacy-a"]`)); err == nil {
		t.Fatal("不应接受旧版字符串数组配置")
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
	if err != nil || status != "新增成功" || diff != "" {
		t.Fatalf("新增: status=%q diff=%q err=%v", status, diff, err)
	}
	logFile := filepath.Join(t.TempDir(), "log.tsv")
	if err := writeChangelog(logFile, []change{{Key: "te", Source: "test", Name: "test.js", Path: "Res/vendor/parsed/test/test.js", Status: status, Parsed: true}}); err != nil {
		t.Fatal(err)
	}
	log, err := os.ReadFile(logFile)
	if err != nil || !strings.Contains(string(log), strings.Join([]string{"te", "test", "新增成功", "test.js", "-", "Res/vendor/parsed/test/test.js"}, "\t")) {
		t.Fatalf("新增文件未写入更新记录: %v", err)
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
