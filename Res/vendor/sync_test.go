package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResourceTargetPath(t *testing.T) {
	tests := map[string]string{
		"Surge/script/JDPure.v18.js": "js/JDPure.v18.js",
		"modules/sample.conf":        "config/sample.conf",
		"modules/sample.sgmodule":    "config/sample.sgmodule",
		"nested/sample.json":         "config/sample.json",
	}
	for remote, want := range tests {
		if got := resourceTargetPath(remote); got != want {
			t.Errorf("resourceTargetPath(%q) = %q, want %q", remote, got, want)
		}
	}
}

func TestValidResourcePath(t *testing.T) {
	for _, name := range []string{"js/a.js", "config/a.conf", "config/a.json"} {
		if !validResourcePath(name) {
			t.Errorf("validResourcePath(%q) = false", name)
		}
	}
	for _, name := range []string{"a.js", "Loon/plugin/a.lpx", "js/nested/a.js", "../js/a.js", "other/a.conf", "js\\a.js"} {
		if validResourcePath(name) {
			t.Errorf("validResourcePath(%q) = true", name)
		}
	}
}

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

func TestSyncFileKeepsLocalFileWhenUpstreamJSIsEmpty(t *testing.T) {
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		os.Chdir(oldDir)
	})

	src := source{Name: "test", Key: "te", Target: "Res/vendor/source/test"}
	rawFile := filepath.Join(src.Target, "js", "empty.js")
	parsedFile := filepath.Join("Res/vendor/parsed/test", "js", "empty.js")
	for _, file := range []string{rawFile, parsedFile} {
		if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte("const keep = true;\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer server.Close()
	s := &syncer{client: server.Client(), formatSem: make(chan struct{}, 1)}

	if s.syncFile(src, 0, server.URL, "js/empty.js") {
		t.Fatal("空文件不应视为同步成功")
	}
	for _, file := range []string{rawFile, parsedFile} {
		got, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != "const keep = true;\n" {
			t.Fatalf("空文件覆盖了本地内容: %s", file)
		}
	}
	if len(s.results) != 1 || s.results[0].Format != "上游空文件" {
		t.Fatalf("空文件未正确记录: %+v", s.results)
	}
}
