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

// testBool 返回布尔值指针，用于构造可选启用状态。
func testBool(value bool) *bool {
	return &value
}

// 验证资源来源配置的字段及路径约束。
func TestValidateSource(t *testing.T) {
	src := source{
		Name: "test", Type: "github", Target: "res/source/test",
		Enabled: testBool(true), Key: "te",
		Files: map[string]json.RawMessage{"https://example.com/test.js": json.RawMessage("\"test.js\"")},
	}
	if err := validateSource(src); err != nil {
		t.Fatalf("valid source rejected: %v", err)
	}
	src.Type = "invalid"
	if err := validateSource(src); err == nil {
		t.Fatal("invalid source type accepted")
	}
	src.Type = "github"
	src.Enabled = nil
	if err := validateSource(src); err == nil {
		t.Fatal("missing enabled field accepted")
	}
}

// 验证同一资源多个版本中的最新文件选择。
func TestLatestFile(t *testing.T) {
	paths := []string{"JD/JDPure.v2.9.js", "JD/JDPure.v2.10.js", "JD/JDPure.v2.8.js", "JD/Other.v9.js"}
	if got := latestFile(paths, "JDPure"); got != "JD/JDPure.v2.10.js" {
		t.Fatalf("latestFile() = %q", got)
	}
}

// 验证版本前缀列表读取。
func TestReadPrefixes(t *testing.T) {
	tests := []struct {
		raw  string
		want []dynamicPrefix
	}{
		{raw: `{"prefix":"JDPure"}`, want: []dynamicPrefix{{Prefix: "JDPure"}}},
		{raw: `[{"prefix":"Txvideoad.ipad"},{"prefix":"Txvideoad.surge"}]`, want: []dynamicPrefix{{Prefix: "Txvideoad.ipad"}, {Prefix: "Txvideoad.surge"}}},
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

// 验证版本号比较。
func TestCompareVersion(t *testing.T) {
	if compareVersion("2.10", "2.9") <= 0 || compareVersion("1.2.0", "1.2") != 0 {
		t.Fatal("numeric version comparison failed")
	}
}

// 验证单文件新增、更新和无变化判断。
func TestSyncOne(t *testing.T) {
	file := filepath.Join(t.TempDir(), "test.js")
	body := []byte("const value = 1;\n")

	status, diff, err := syncOne(file, body)
	if err != nil || status != "新增成功" || diff != "" {
		t.Fatalf("新增: status=%q diff=%q err=%v", status, diff, err)
	}
	logFile := filepath.Join(t.TempDir(), "log.tsv")
	if err := writeChangelog(logFile, []change{{Key: "te", Source: "test", Name: "test.js", Path: "res/parsed/test/test.js", Status: status, Parsed: true}}); err != nil {
		t.Fatal(err)
	}
	log, err := os.ReadFile(logFile)
	if err != nil || !strings.Contains(string(log), strings.Join([]string{"te", "test", "新增成功", "test.js", "-", "res/parsed/test/test.js"}, "\t")) {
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

// 验证差异内容包含反引号时使用安全的 Markdown 围栏。
func TestWriteDiffUsesSafeFence(t *testing.T) {
	tests := []struct {
		name  string
		diff  string
		fence string
	}{
		{name: "no backticks", diff: "@@\n+plain text\n", fence: "```"},
		{name: "three backticks", diff: "@@\n+const value = ```;\n", fence: "````"},
		{name: "four backticks", diff: "@@\n+const value = ````;\n", fence: "`````"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "diff.patch")
			if err := os.WriteFile(file, []byte(tt.diff), 0600); err != nil {
				t.Fatal(err)
			}
			var b strings.Builder
			writeDiff(&b, file)
			got := b.String()
			if !strings.Contains(got, "\n"+tt.fence+"diff\n") ||
				!strings.Contains(got, "\n"+tt.fence+"\n</details>") {
				t.Fatalf("writeDiff() did not use matching safe fence %q: %s", tt.fence, got)
			}
		})
	}
}

// 验证上游 JavaScript 为空时保留本地文件。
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

	src := source{Name: "test", Type: "http", Target: "res/source/test", Enabled: testBool(true), Key: "te"}
	rawFile := filepath.Join(src.Target, "js", "empty.js")
	parsedFile := filepath.Join("res/parsed/test", "js", "empty.js")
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

// 验证动态资源的输出路径生成。
func TestDynamicOutputPath(t *testing.T) {
	tests := []struct {
		remote string
		want   string
	}{
		{remote: "Surge/script/JDPure.v2.10.js", want: "js/JDPure.v2.10.js"},
		{remote: "QuantumultX/script/Module.conf", want: "config/Module.conf"},
		{remote: "nested/path/Settings.yaml", want: "config/Settings.yaml"},
	}
	for _, tt := range tests {
		if got := dynamicOutputPath(tt.remote); got != tt.want {
			t.Errorf("dynamicOutputPath(%q) = %q, want %q", tt.remote, got, tt.want)
		}
	}
}

// 验证同步新版本后清理旧版动态脚本。
func TestRemoveOldDynamicVersionsFromJSDirectory(t *testing.T) {
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(oldDir); err != nil {
			t.Error(err)
		}
	})

	src := source{Name: "test", Type: "http", Target: "res/source/test", Enabled: testBool(true), Key: "te"}
	parsedRoot := "res/parsed/test"
	for _, file := range []string{
		filepath.Join(src.Target, "js", "JDPure.v2.9.js"),
		filepath.Join(src.Target, "js", "JDPure.v2.10.js"),
		filepath.Join(parsedRoot, "js", "JDPure.v2.9.js"),
		filepath.Join(parsedRoot, "js", "JDPure.v2.10.js"),
	} {
		if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte("const version = true;\n"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	s := &syncer{}
	s.removeOldVersions(src, 0, "JDPure", "js/JDPure.v2.10.js")

	for _, file := range []string{
		filepath.Join(src.Target, "js", "JDPure.v2.9.js"),
		filepath.Join(parsedRoot, "js", "JDPure.v2.9.js"),
	} {
		if _, err := os.Stat(file); !os.IsNotExist(err) {
			t.Errorf("旧版本未删除或检查失败 %s: %v", file, err)
		}
	}
	for _, file := range []string{
		filepath.Join(src.Target, "js", "JDPure.v2.10.js"),
		filepath.Join(parsedRoot, "js", "JDPure.v2.10.js"),
	} {
		if _, err := os.Stat(file); err != nil {
			t.Errorf("当前版本不应被删除 %s: %v", file, err)
		}
	}
}

// 验证格式化失败不阻断原始文件同步。
func TestSyncFileContinuesAfterFormatFailure(t *testing.T) {
	root := t.TempDir()
	binDir := filepath.Join(root, "bin")
	if err := os.MkdirAll(binDir, 0755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"js-beautify", "sudo"} {
		file := filepath.Join(binDir, name)
		if err := os.WriteFile(file, []byte("#!/bin/sh\nexit 1\n"), 0755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", binDir)

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("const value=1;\n"))
	}))
	defer server.Close()

	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(oldDir); err != nil {
			t.Error(err)
		}
	})

	src := source{Name: "test", Type: "http", Target: "res/source/test", Enabled: testBool(true), Key: "te"}
	s := &syncer{client: server.Client(), formatSem: make(chan struct{}, 1)}
	for _, name := range []string{"first.js", "second.js"} {
		if !s.syncFile(src, 0, server.URL, name) {
			t.Fatalf("格式化失败不应阻止同步：%s", name)
		}
		for _, file := range []string{
			filepath.Join(src.Target, name),
			filepath.Join("res/parsed/test", name),
		} {
			got, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != "const value=1;\n" {
				t.Fatalf("格式化失败后应保留原始内容：%s", file)
			}
		}
	}

	if len(s.results) != 2 {
		t.Fatalf("应继续处理两个文件，实际结果：%d", len(s.results))
	}
	for _, r := range s.results {
		if r.Format != "失败" || !strings.Contains(r.Error, "exit status 1") {
			t.Errorf("格式化失败未正确记录：%+v", r)
		}
	}
}

// 验证 GitHub 链接解析只接受 HTTPS 和 github.com。
func TestParseGitHubURL(t *testing.T) {
	tests := []struct {
		raw  string
		want []string
		ok   bool
	}{
		{raw: "https://github.com/owner/repo/tree/main/path", want: []string{"owner", "repo", "tree", "main", "path"}, ok: true},
		{raw: "http://github.com/owner/repo", ok: false},
		{raw: "https://example.com/owner/repo", ok: false},
	}
	for _, tt := range tests {
		got, err := parseGitHubURL(tt.raw)
		if (err == nil) != tt.ok {
			t.Errorf("parseGitHubURL(%q) error = %v", tt.raw, err)
			continue
		}
		if tt.ok && strings.Join(got, "/") != strings.Join(tt.want, "/") {
			t.Errorf("parseGitHubURL(%q) = %v, want %v", tt.raw, got, tt.want)
		}
	}
}

// 验证报告和终端统计共用同一状态分类。
func TestClassifyResult(t *testing.T) {
	tests := []struct {
		result result
		want   string
	}{
		{result: result{Status: "下载失败"}, want: "下载失败"},
		{result: result{Status: "写入失败"}, want: "写入失败"},
		{result: result{RawStatus: "删除成功"}, want: "删除成功"},
		{result: result{Status: "新增成功"}, want: "新增成功"},
		{result: result{RawStatus: "更新成功"}, want: "更新成功"},
		{result: result{Format: "上游空文件"}, want: "上游空文件"},
		{result: result{Status: "无变化"}, want: "无变化"},
	}
	for _, tt := range tests {
		if got := classifyResult(tt.result); got != tt.want {
			t.Errorf("classifyResult(%+v) = %q, want %q", tt.result, got, tt.want)
		}
	}
}

// 验证 TSV 更新记录拒绝空字段，避免 Bash 按制表符读取时发生列错位。
func TestWriteChangelogRejectsEmptyFields(t *testing.T) {
	file := filepath.Join(t.TempDir(), "log.tsv")
	item := change{Key: "te", Source: "test", Status: "新增成功", Name: "test.js", Path: "res/parsed/test/test.js", Parsed: true}
	if err := writeChangelog(file, []change{item}); err != nil {
		t.Fatalf("有效更新记录被拒绝: %v", err)
	}
	item.Name = ""
	if err := writeChangelog(file, []change{item}); err == nil {
		t.Fatal("不应接受空字段")
	}
	item.Name = "test.js"
	item.Path = "res/parsed/test/test.js\tother"
	if err := writeChangelog(file, []change{item}); err == nil {
		t.Fatal("不应接受包含制表符的字段")
	}
}

// 验证相对路径校验拒绝绝对路径、路径回退和非规范分隔符。
func TestValidRelativePath(t *testing.T) {
	for _, value := range []string{"file.js", "js/file.js", "config/settings.yaml"} {
		if !validRelativePath(value) {
			t.Errorf("validRelativePath(%q) = false", value)
		}
	}
	for _, value := range []string{"", ".", "..", "../file.js", "js/../file.js", "/tmp/file.js", "js\\\\file.js"} {
		if validRelativePath(value) {
			t.Errorf("validRelativePath(%q) = true", value)
		}
	}
}
