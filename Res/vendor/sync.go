// 同步第三方资源，管理原始文件与格式化文件，并生成更新记录和报告。

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// 下载任务的最大并发数。
const downloadWorkers = 10
// JavaScript 格式化任务的最大并发数。
const formatWorkers = 5
// HTTP 客户端允许保留的最大空闲连接总数。
const maxIdleConns = 20
// HTTP 客户端对单个主机保留的最大空闲连接数。
const maxIdleConnsPerHost = 20
// HTTP 客户端对单个主机允许的最大连接数。
const maxConnsPerHost = 20

type source struct {
	Name   string                     `json:"name"`
	Key    string                     `json:"key"`
	Target string                     `json:"target"`
	UA     string                     `json:"ua"`
	Files  map[string]json.RawMessage `json:"files"`
}

type config struct {
	Sources []source `json:"sources"`
}

type result struct {
	Source    string `json:"source"`
	Key       string `json:"key"`
	Target    string `json:"target"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	Status    string `json:"status"`
	HTTP      string `json:"http"`
	URL       string `json:"url"`
	Error     string `json:"error"`
	Format    string `json:"format"`
	RawStatus string `json:"raw_status"`
	RawDiff   string `json:"raw_diff"`
	Diff      string `json:"diff"`
}

type change struct {
	Source string `json:"source"`
	Key    string `json:"key"`
	Group  int    `json:"group"`
	Name   string `json:"name"`
	Path   string `json:"path"`
	Status string `json:"status"`
	Diff   string `json:"diff"`
	Parsed bool   `json:"parsed"`
}

type group struct {
	Name    string   `json:"name"`
	Target  string   `json:"target"`
	Key     string   `json:"key"`
	Changed []string `json:"changed"`
}

type manifest struct {
	Groups  []group  `json:"groups"`
	Changes []change `json:"changes"`
}

type treeEntry struct {
	Path string `json:"path"`
	Type string `json:"type"`
}

type treeResponse struct {
	Truncated bool        `json:"truncated"`
	Tree      []treeEntry `json:"tree"`
}

type dynamic struct {
	Prefix string `json:"prefix"`
	Path   string `json:"path"`
}

type dynamicPrefix struct {
	Prefix string `json:"prefix"`
	Path   string `json:"path"`
}

type syncer struct {
	client        *http.Client
	token         string
	results       []result
	changes       []change
	trees         map[string][]string
	releaseAssets map[string]map[string]string
	releaseMu     sync.Mutex
	mu            sync.Mutex
	formatSem     chan struct{}
}

type syncTask struct {
	src       source
	groupID   int
	remoteURL string
	name      string
	prefix    string
}

var versionRE = regexp.MustCompile(`^(.+)\.v([0-9]+(\.[0-9]+)*)\.js$`)

// main 启动第三方资源同步流程。
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "::error::", err)
		os.Exit(1)
	}
}

// run 读取配置、构建任务、并发同步资源并生成报告。
func run() error {
	data, err := os.ReadFile("Res/vendor/config.json")
	if err != nil {
		return err
	}
	var cfg config
	if err = json.Unmarshal(data, &cfg); err != nil {
		return fmt.Errorf("解析配置失败: %w", err)
	}
	if len(cfg.Sources) == 0 {
		return errors.New("config.json 中没有 sources")
	}

	transport := &http.Transport{
		DialContext: (&net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		MaxIdleConns:        maxIdleConns,
		MaxIdleConnsPerHost: maxIdleConnsPerHost,
		MaxConnsPerHost:     maxConnsPerHost,
		TLSHandshakeTimeout: 10 * time.Second,
		ResponseHeaderTimeout: 20 * time.Second,
	}
	s := &syncer{
		client: &http.Client{
			Transport: transport,
			Timeout: 45 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if req.URL.Scheme != "https" || len(via) >= 5 {
					return errors.New("拒绝非 HTTPS 或过多重定向")
				}
				return nil
			},
		},
		token: os.Getenv("TOKEN"),
		trees:         make(map[string][]string),
		releaseAssets: make(map[string]map[string]string),
		formatSem:     make(chan struct{}, formatWorkers),
	}

	m := manifest{}
	var tasks []syncTask
	seenTargets := make(map[string]string, len(cfg.Sources))
	for i, src := range cfg.Sources {
		if err := validateSource(src); err != nil {
			fmt.Printf("::error title=配置错误::%s: %v\n", src.Name, err)
			s.results = append(s.results, result{Source: src.Name, Key: src.Key, Target: src.Target, Name: "-", Type: "其他", Status: "下载失败", HTTP: "-", URL: "-", Error: err.Error(), Format: "不适用"})
			m.Groups = append(m.Groups, group{Name: src.Name, Target: src.Target, Key: src.Key})
			continue
		}
		if previous, ok := seenTargets[src.Target]; ok {
			err := fmt.Errorf("target 与来源 %s 冲突", previous)
			fmt.Printf("::error title=配置错误::%s: %v\n", src.Name, err)
			s.results = append(s.results, result{Source: src.Name, Key: src.Key, Target: src.Target, Name: "-", Type: "其他", Status: "下载失败", HTTP: "-", URL: "-", Error: err.Error(), Format: "不适用"})
			m.Groups = append(m.Groups, group{Name: src.Name, Target: src.Target, Key: src.Key})
			continue
		}
		seenTargets[src.Target] = src.Name
		g := group{Name: src.Name, Target: src.Target, Key: src.Key}
		keys := make([]string, 0, len(src.Files))
		for rawURL := range src.Files {
			keys = append(keys, rawURL)
		}
		sort.Strings(keys)

		for _, rawURL := range keys {
			var fixed string
			if json.Unmarshal(src.Files[rawURL], &fixed) == nil && fixed != "" {
				tasks = append(tasks, syncTask{src: src, groupID: i, remoteURL: rawURL, name: fixed})
				continue
			}
			prefixes, err := readPrefixes(src.Files[rawURL])
			if err != nil {
				s.addFailure(src, "-", "其他", rawURL, "配置值必须是文件名、prefix 对象或 prefix 数组: "+err.Error())
				continue
			}
			paths, err := s.treeFiles(rawURL)
			if err != nil {
				for _, item := range prefixes {
					s.addFailure(src, item.Prefix, "脚本", rawURL, "获取上游文件列表失败: "+err.Error())
				}
				continue
			}
			for _, item := range prefixes {
				remote := latestFile(paths, item.Prefix)
				if remote == "" {
					s.addFailure(src, item.Prefix, "脚本", rawURL, "未找到匹配的版本文件")
					continue
				}
				remoteURL, err := rawTreeURL(rawURL, remote)
				if err != nil {
					s.addFailure(src, item.Prefix, "脚本", rawURL, err.Error())
					continue
				}
				name := path.Join(item.Path, path.Base(remote))
				tasks = append(tasks, syncTask{src: src, groupID: i, remoteURL: remoteURL, name: name, prefix: item.Prefix})
			}
		}
		m.Groups = append(m.Groups, g)
	}

	if len(tasks) > 0 {
		jobs := make(chan int)
		var wg sync.WaitGroup
		for i := 0; i < downloadWorkers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for index := range jobs {
					task := tasks[index]
					if !s.syncFile(task.src, task.groupID, task.remoteURL, task.name) {
						tasks[index].prefix = ""
					}
				}
			}()
		}
		for i := range tasks {
			jobs <- i
		}
		close(jobs)
		wg.Wait()

		for _, task := range tasks {
			if task.prefix != "" {
				s.removeOldVersions(task.src, task.groupID, task.prefix, task.name, task.remoteURL)
			}
		}
	}

	sourceOrder := make(map[string]int, len(cfg.Sources))
	for i, src := range cfg.Sources {
		sourceOrder[src.Name] = i
	}
	sort.SliceStable(s.results, func(i, j int) bool {
		a, b := s.results[i], s.results[j]
		if sourceOrder[a.Source] != sourceOrder[b.Source] {
			return sourceOrder[a.Source] < sourceOrder[b.Source]
		}
		return a.Name < b.Name
	})
	sort.SliceStable(s.changes, func(i, j int) bool {
		a, b := s.changes[i], s.changes[j]
		if a.Group != b.Group {
			return a.Group < b.Group
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		return !a.Parsed && b.Parsed
	})

	m.Changes = s.changes
	for i := range m.Groups {
		for _, c := range s.changes {
			if c.Group == i {
				m.Groups[i].Changed = append(m.Groups[i].Changed, c.Path)
			}
		}
	}
	if err := writeJSON(os.Getenv("SYNC_MANIFEST"), m); err != nil {
		return fmt.Errorf("写入同步清单失败: %w", err)
	}
	if err := writeChangelog(os.Getenv("CHANGELOG_FILE"), s.changes); err != nil {
		return fmt.Errorf("写入更新记录失败: %w", err)
	}
	if err := writeReport(s.results); err != nil {
		return fmt.Errorf("生成同步报告失败: %w", err)
	}
	printSummary(s.results)
	return nil
}

// validateSource 检查资源来源配置是否合法。
func validateSource(src source) error {
	if strings.TrimSpace(src.Name) == "" || !regexp.MustCompile(`^[a-z0-9]{2}$`).MatchString(src.Key) {
		return errors.New("来源名称或两位 key 无效")
	}
	target := filepath.Clean(src.Target)
	if target != src.Target || !strings.HasPrefix(target, "Res/vendor/source/") {
		return errors.New("target 必须位于 Res/vendor/source/ 下")
	}
	if len(src.Files) == 0 {
		return errors.New("files 为空")
	}
	return nil
}

// readPrefixes 解析动态文件配置中的文件名前缀。
func readPrefixes(raw json.RawMessage) ([]dynamicPrefix, error) {
	var obj dynamic
	if json.Unmarshal(raw, &obj) == nil && obj.Prefix != "" {
		return []dynamicPrefix{{Prefix: obj.Prefix, Path: obj.Path}}, nil
	}
	var arr []dynamicPrefix
	if json.Unmarshal(raw, &arr) == nil && len(arr) > 0 {
		for _, item := range arr {
			if item.Prefix == "" {
				return nil, errors.New("prefix 不能为空")
			}
		}
		return arr, nil
	}
	var legacy []string
	if json.Unmarshal(raw, &legacy) == nil && len(legacy) > 0 {
		items := make([]dynamicPrefix, 0, len(legacy))
		for _, prefix := range legacy {
			if prefix == "" {
				return nil, errors.New("prefix 不能为空")
			}
			items = append(items, dynamicPrefix{Prefix: prefix})
		}
		return items, nil
	}
	return nil, errors.New("无法识别动态文件配置")
}

// request 通过 HTTPS 请求资源，并处理重试、响应大小和访问限制。
func (s *syncer) request(rawURL, ua, accept string) ([]byte, int, string, error) {
	if strings.Contains(rawURL, "/releases/latest-prerelease/download/") {
		resolved, err := s.latestPrereleaseURL(rawURL)
		if err != nil {
			return nil, 0, "", err
		}
		rawURL = resolved
	}
	u, err := url.Parse(rawURL)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return nil, 0, "", errors.New("仅允许有效 HTTPS URL")
	}
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		req, reqErr := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
		if reqErr != nil {
			cancel()
			return nil, 0, "", reqErr
		}
		req.Header.Set("User-Agent", ua)
		if req.Header.Get("User-Agent") == "" {
			req.Header.Set("User-Agent", "ThirdParty-Sync/1.0")
		}
		if accept != "" {
			req.Header.Set("Accept", accept)
		}
		if u.Host == "api.github.com" && s.token != "" {
			req.Header.Set("Authorization", "Bearer "+s.token)
		}
		if strings.HasPrefix(rawURL, "https://api.github.com/repos/Z0714Y/Y/contents/") {
			if s.token == "" {
				cancel()
				return nil, 0, "", errors.New("未配置 TOKEN，无法读取私有仓库文件")
			}
			req.Header.Set("Accept", "application/vnd.github.raw")
		}
		resp, doErr := s.client.Do(req)
		if doErr != nil {
			cancel()
			lastErr = doErr
			if attempt < 2 {
				time.Sleep(2 * time.Second)
				continue
			}
			break
		}
		body, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		cancel()
		if readErr != nil {
			lastErr = readErr
			if attempt < 2 {
				time.Sleep(2 * time.Second)
				continue
			}
			break
		}
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return body, resp.StatusCode, resp.Request.URL.String(), nil
		}
		lastErr = fmt.Errorf("HTTP %d", resp.StatusCode)
		if resp.StatusCode < 500 && resp.StatusCode != 429 {
			return nil, resp.StatusCode, resp.Request.URL.String(), lastErr
		}
		if attempt < 2 {
			time.Sleep(2 * time.Second)
		}
	}
	return nil, 0, "", lastErr
}

// latestPrereleaseURL 将动态预发布链接解析为最新预发布版本的资源地址。
func (s *syncer) latestPrereleaseURL(rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil || u.Host != "github.com" {
		return "", errors.New("动态预发布 URL 无效")
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) != 6 || parts[2] != "releases" || parts[3] != "latest-prerelease" || parts[4] != "download" {
		return "", errors.New("动态预发布 URL 格式应为 /owner/repo/releases/latest-prerelease/download/asset")
	}
	repo := parts[0] + "/" + parts[1]
	asset := parts[5]

	s.releaseMu.Lock()
	defer s.releaseMu.Unlock()
	if downloadURL := s.releaseAssets[repo][asset]; downloadURL != "" {
		return downloadURL, nil
	}

	api := "https://api.github.com/repos/" + repo + "/releases?per_page=100"
	body, _, _, err := s.request(api, "", "application/vnd.github+json")
	if err != nil {
		return "", fmt.Errorf("获取 %s 预发布版本失败: %w", repo, err)
	}
	var releases []struct {
		Draft      bool `json:"draft"`
		Prerelease bool `json:"prerelease"`
		Assets     []struct {
			Name               string `json:"name"`
			BrowserDownloadURL string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(body, &releases); err != nil {
		return "", fmt.Errorf("解析 %s Release 列表失败: %w", repo, err)
	}
	for _, release := range releases {
		if release.Draft || !release.Prerelease {
			continue
		}
		assets := make(map[string]string, len(release.Assets))
		for _, item := range release.Assets {
			assets[item.Name] = item.BrowserDownloadURL
		}
		s.releaseAssets[repo] = assets
		if downloadURL := assets[asset]; downloadURL != "" {
			return downloadURL, nil
		}
		return "", fmt.Errorf("%s 最新预发布版本中不存在资源 %s", repo, asset)
	}
	return "", fmt.Errorf("%s 没有可用的预发布版本", repo)
}

// treeFiles 获取并缓存 GitHub 目录中的文件列表。
func (s *syncer) treeFiles(rawURL string) ([]string, error) {
	u, err := url.Parse(rawURL)
	if err != nil || u.Host != "github.com" {
		return nil, errors.New("动态目录 URL 必须是 github.com/tree 链接")
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) < 4 || parts[2] != "tree" {
		return nil, errors.New("动态目录 URL 格式应为 /owner/repo/tree/branch/path")
	}
	owner, repo, branch := parts[0], parts[1], parts[3]
	dir := strings.Join(parts[4:], "/")
	cacheKey := owner + "/" + repo + "/" + branch
	all, ok := s.trees[cacheKey]
	if !ok {
		api := "https://api.github.com/repos/" + owner + "/" + repo + "/git/trees/" + url.PathEscape(branch) + "?recursive=1"
		body, _, _, err := s.request(api, "", "application/vnd.github+json")
		if err != nil {
			return nil, err
		}
		var tree treeResponse
		if err := json.Unmarshal(body, &tree); err != nil {
			return nil, err
		}
		if tree.Truncated {
			return nil, errors.New("GitHub Tree API 返回截断结果")
		}
		for _, item := range tree.Tree {
			if item.Type == "blob" {
				all = append(all, item.Path)
			}
		}
		s.trees[cacheKey] = all
	}
	var matched []string
	for _, p := range all {
		if strings.HasPrefix(p, dir+"/") || dir == "" {
			matched = append(matched, p)
		}
	}
	return matched, nil
}

// latestFile 根据前缀选择版本号最高的文件。
func latestFile(paths []string, prefix string) string {
	var found []string
	for _, p := range paths {
		name := path.Base(p)
		m := versionRE.FindStringSubmatch(name)
		if m != nil && m[1] == prefix {
			found = append(found, p)
		}
	}
	sort.Slice(found, func(i, j int) bool {
		a := versionRE.FindStringSubmatch(path.Base(found[i]))[2]
		b := versionRE.FindStringSubmatch(path.Base(found[j]))[2]
		cmp := compareVersion(a, b)
		if cmp == 0 {
			return found[i] < found[j]
		}
		return cmp < 0
	})
	if len(found) == 0 {
		return ""
	}
	return found[len(found)-1]
}

// compareVersion 按数字段比较两个版本号。
func compareVersion(a, b string) int {
	aa, bb := strings.Split(a, "."), strings.Split(b, ".")
	n := len(aa)
	if len(bb) > n {
		n = len(bb)
	}
	for i := 0; i < n; i++ {
		x, y := 0, 0
		if i < len(aa) {
			x, _ = strconv.Atoi(aa[i])
		}
		if i < len(bb) {
			y, _ = strconv.Atoi(bb[i])
		}
		if x < y {
			return -1
		}
		if x > y {
			return 1
		}
	}
	return 0
}

// rawTreeURL 将 GitHub 目录链接转换为文件原始内容链接。
func rawTreeURL(dirURL, remotePath string) (string, error) {
	u, err := url.Parse(dirURL)
	if err != nil {
		return "", err
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) < 4 {
		return "", errors.New("动态目录 URL 无法解析")
	}
	return "https://raw.githubusercontent.com/" + parts[0] + "/" + parts[1] + "/" + parts[3] + "/" + strings.TrimPrefix(remotePath, "/"), nil
}

// syncFile 下载资源、格式化 JavaScript，并分别写入原始目录和处理目录。
func (s *syncer) syncFile(src source, groupID int, remoteURL, name string) bool {
	if name == "" || name == "." || name == ".." || path.IsAbs(name) || path.Clean(name) != name || strings.HasPrefix(name, "../") || strings.Contains(name, "\\") {
		s.addFailure(src, name, fileType(name), remoteURL, "本地相对路径无效")
		return false
	}
	body, status, _, err := s.request(remoteURL, src.UA, "")
	if err != nil {
		httpCode := strconv.Itoa(status)
		if status == 0 {
			httpCode = "-"
		}
		s.mu.Lock()
		s.results = append(s.results, result{Source: src.Name, Key: src.Key, Target: src.Target, Name: name, Type: fileType(name), Status: "下载失败", HTTP: httpCode, URL: remoteURL, Error: err.Error(), Format: "不适用"})
		s.mu.Unlock()
		fmt.Printf("::warning title=下载失败::%s/%s | %s | %v\n", src.Name, name, httpCode, err)
		return false
	}

	parsedBody := body
	formatStatus := "不适用"
	if strings.HasSuffix(strings.ToLower(name), ".js") {
		switch {
		case len(bytes.TrimSpace(body)) == 0:
			formatStatus = "上游空文件"
		case isNonJavaScript(body):
			formatStatus = "非 JavaScript，已跳过"
		default:
			s.formatSem <- struct{}{}
			defer func() { <-s.formatSem }()
			if formatted, ok := formatJS(body); ok {
				parsedBody = formatted
				formatStatus = "成功"
			} else {
				formatStatus = "失败"
				fmt.Printf("::warning title=格式化失败::%s | 保留原始下载内容\n", name)
			}
		}
	}

	rawTarget := filepath.Join(src.Target, filepath.FromSlash(name))
	rawStatus, rawDiff, err := syncOne(rawTarget, body)
	if err != nil {
		s.mu.Lock()
		s.results = append(s.results, result{Source: src.Name, Key: src.Key, Target: src.Target, Name: name, Type: fileType(name), Status: "写入失败", RawStatus: "写入失败", HTTP: strconv.Itoa(status), URL: remoteURL, Error: "保存原始文件失败: " + err.Error(), Format: "不适用"})
		s.mu.Unlock()
		fmt.Printf("::error title=写入失败::%s/%s 原始文件 | %v\n", src.Name, name, err)
		return false
	}
	if rawStatus != "无变化" {
		s.mu.Lock()
		s.changes = append(s.changes, change{Source: src.Name, Key: src.Key, Group: groupID, Name: name, Path: filepath.ToSlash(rawTarget), Status: rawStatus})
		s.mu.Unlock()
	}

	parsedDir := strings.Replace(src.Target, "Res/vendor/source/", "Res/vendor/parsed/", 1)
	parsedTarget := filepath.Join(parsedDir, filepath.FromSlash(name))
	parsedStatus, parsedDiff, err := syncOne(parsedTarget, parsedBody)
	if err != nil {
		s.mu.Lock()
		s.results = append(s.results, result{Source: src.Name, Key: src.Key, Target: src.Target, Name: name, Type: fileType(name), Status: "写入失败", RawStatus: rawStatus, RawDiff: rawDiff, HTTP: strconv.Itoa(status), URL: remoteURL, Error: "保存处理文件失败: " + err.Error(), Format: formatStatus})
		s.mu.Unlock()
		fmt.Printf("::error title=写入失败::%s/%s 处理文件 | %v\n", src.Name, name, err)
		return false
	}
	if parsedStatus != "无变化" {
		s.mu.Lock()
		s.changes = append(s.changes, change{Source: src.Name, Key: src.Key, Group: groupID, Name: name, Path: filepath.ToSlash(parsedTarget), Status: parsedStatus, Diff: parsedDiff, Parsed: true})
		s.mu.Unlock()
	}
	s.mu.Lock()
	s.results = append(s.results, result{Source: src.Name, Key: src.Key, Target: src.Target, Name: name, Type: fileType(name), Status: parsedStatus, RawStatus: rawStatus, RawDiff: rawDiff, Diff: parsedDiff, HTTP: strconv.Itoa(status), URL: remoteURL, Error: "-", Format: formatStatus})
	s.mu.Unlock()
	if rawStatus != "无变化" || parsedStatus != "无变化" {
		fmt.Printf("%s %s/%s\n", parsedStatus, src.Name, name)
	}
	return true
}

// syncOne 比较并写入单个文件，返回变更状态和差异文件。
func syncOne(file string, body []byte) (string, string, error) {
	old, err := os.ReadFile(file)
	if err != nil && !os.IsNotExist(err) {
		return "写入失败", "", err
	}
	if err == nil && bytes.Equal(old, body) {
		return "无变化", "", nil
	}
	status := "新增成功"
	if err == nil {
		status = "更新成功"
	}
	var diff string
	if err == nil {
		diff = makeDiff(old, body, false)
	}
	if err := atomicWrite(file, body); err != nil {
		return "写入失败", "", err
	}
	return status, diff, nil
}

// removeOldVersions 删除同一前缀下不再使用的旧版本文件。
func (s *syncer) removeOldVersions(src source, groupID int, prefix, current, rawURL string) {
	parsedRoot := strings.Replace(src.Target, "Res/vendor/source/", "Res/vendor/parsed/", 1)
	dir := path.Dir(current)
	base := path.Base(current)
	rawDir := filepath.Join(src.Target, filepath.FromSlash(dir))
	parsedDir := filepath.Join(parsedRoot, filepath.FromSlash(dir))
	names := map[string]bool{}
	for _, folder := range []string{rawDir, parsedDir} {
		entries, err := os.ReadDir(folder)
		if err != nil && !os.IsNotExist(err) {
			s.addWriteFailure(src, current, "脚本", rawURL, "读取版本目录失败: "+err.Error())
			continue
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				names[entry.Name()] = true
			}
		}
	}

	ordered := make([]string, 0, len(names))
	for name := range names {
		ordered = append(ordered, name)
	}
	sort.Strings(ordered)

	for _, name := range ordered {
		if name == base {
			continue
		}
		m := versionRE.FindStringSubmatch(name)
		if m == nil || m[1] != prefix {
			continue
		}

		relativeName := name
		if dir != "." {
			relativeName = path.Join(dir, name)
		}
		rawTarget := filepath.Join(rawDir, name)
		parsedTarget := filepath.Join(parsedDir, name)
		rawRemoved, rawDiff, rawErr := removeOne(rawTarget)
		parsedRemoved, parsedDiff, parsedErr := removeOne(parsedTarget)
		if rawErr != nil {
			s.addWriteFailure(src, relativeName, "脚本", rawURL, "删除原始旧版本失败: "+rawErr.Error())
		}
		if parsedErr != nil {
			s.addWriteFailure(src, relativeName, "脚本", rawURL, "删除处理旧版本失败: "+parsedErr.Error())
		}
		if rawRemoved {
			s.changes = append(s.changes, change{Source: src.Name, Key: src.Key, Group: groupID, Name: relativeName, Path: filepath.ToSlash(rawTarget), Status: "删除成功"})
		}
		if parsedRemoved {
			s.changes = append(s.changes, change{Source: src.Name, Key: src.Key, Group: groupID, Name: relativeName, Path: filepath.ToSlash(parsedTarget), Status: "删除成功", Diff: parsedDiff, Parsed: true})
		}
		if rawRemoved || parsedRemoved {
			rawStatus, parsedStatus := "无变化", "无变化"
			if rawRemoved {
				rawStatus = "删除成功"
			}
			if parsedRemoved {
				parsedStatus = "删除成功"
			}
			s.results = append(s.results, result{Source: src.Name, Key: src.Key, Target: src.Target, Name: relativeName, Type: "脚本", Status: parsedStatus, RawStatus: rawStatus, RawDiff: rawDiff, Diff: parsedDiff, HTTP: "-", URL: rawURL, Error: "-", Format: "不适用"})
		}
	}
}

// removeOne 删除单个文件并生成删除差异。
func removeOne(file string) (bool, string, error) {
	old, err := os.ReadFile(file)
	if os.IsNotExist(err) {
		return false, "", nil
	}
	if err != nil {
		return false, "", err
	}
	diff := makeDiff(old, nil, false)
	if err := os.Remove(file); err != nil {
		return false, "", err
	}
	return true, diff, nil
}

// addWriteFailure 记录文件写入失败结果并输出警告。
func (s *syncer) addWriteFailure(src source, name, kind, rawURL, message string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.results = append(s.results, result{Source: src.Name, Key: src.Key, Target: src.Target, Name: name, Type: kind, Status: "写入失败", HTTP: "-", URL: rawURL, Error: message, Format: "不适用"})
	fmt.Printf("::error title=写入失败::%s/%s | %s\n", src.Name, name, message)
}

// addFailure 记录资源同步失败结果并输出警告。
func (s *syncer) addFailure(src source, name, kind, rawURL, message string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.results = append(s.results, result{Source: src.Name, Key: src.Key, Target: src.Target, Name: name, Type: kind, Status: "下载失败", HTTP: "-", URL: rawURL, Error: message, Format: "不适用"})
	fmt.Printf("::warning title=同步失败::%s/%s | %s\n", src.Name, name, message)
}

// fileType 根据文件扩展名识别资源类型。
func fileType(name string) string {
	lower := strings.ToLower(name)
	if strings.HasSuffix(lower, ".plugin") || strings.HasSuffix(lower, ".lpx") || strings.HasSuffix(lower, ".sgmodule") {
		return "插件"
	}
	if strings.HasSuffix(lower, ".js") {
		return "脚本"
	}
	return "其他"
}

// isNonJavaScript 识别规则和任务配置，避免将其交给 JavaScript 格式化器。
func isNonJavaScript(body []byte) bool {
	text := strings.TrimSpace(strings.TrimPrefix(string(body), "\uFEFF"))
	if text == "" || json.Valid([]byte(text)) {
		return false
	}

	ruleRE := regexp.MustCompile(`^(DOMAIN(?:-SUFFIX|-KEYWORD|-WILDCARD)?|IP-CIDR6?|IP-ASN|GEOIP|PROCESS-NAME|USER-AGENT|URL-REGEX|RULE-SET|DOMAIN-SET|AND|OR|NOT|DEST-PORT|SRC-IP|IN-PORT|IN-TYPE|IN-USER|IN-PROTOCOL|DEVICE-NAME|WIFI-SSID|FINAL|MATCH),`)
	taskRE := regexp.MustCompile(`^(cron|interval|event|script-path|timeout|tag|wake-system|enabled)\s*=`)
	found := false
	inBlock := false

	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "//") || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") || regexp.MustCompile(`^\\[[A-Za-z][A-Za-z ]*\\]// 同步第三方资源，管理原始文件与格式化文件，并生成更新记录和报告。

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// 下载任务的最大并发数。
const downloadWorkers = 10
// JavaScript 格式化任务的最大并发数。
const formatWorkers = 5
// HTTP 客户端允许保留的最大空闲连接总数。
const maxIdleConns = 20
// HTTP 客户端对单个主机保留的最大空闲连接数。
const maxIdleConnsPerHost = 20
// HTTP 客户端对单个主机允许的最大连接数。
const maxConnsPerHost = 20

type source struct {
	Name   string                     `json:"name"`
	Key    string                     `json:"key"`
	Target string                     `json:"target"`
	UA     string                     `json:"ua"`
	Files  map[string]json.RawMessage `json:"files"`
}

type config struct {
	Sources []source `json:"sources"`
}

type result struct {
	Source    string `json:"source"`
	Key       string `json:"key"`
	Target    string `json:"target"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	Status    string `json:"status"`
	HTTP      string `json:"http"`
	URL       string `json:"url"`
	Error     string `json:"error"`
	Format    string `json:"format"`
	RawStatus string `json:"raw_status"`
	RawDiff   string `json:"raw_diff"`
	Diff      string `json:"diff"`
}

type change struct {
	Source string `json:"source"`
	Key    string `json:"key"`
	Group  int    `json:"group"`
	Name   string `json:"name"`
	Path   string `json:"path"`
	Status string `json:"status"`
	Diff   string `json:"diff"`
	Parsed bool   `json:"parsed"`
}

type group struct {
	Name    string   `json:"name"`
	Target  string   `json:"target"`
	Key     string   `json:"key"`
	Changed []string `json:"changed"`
}

type manifest struct {
	Groups  []group  `json:"groups"`
	Changes []change `json:"changes"`
}

type treeEntry struct {
	Path string `json:"path"`
	Type string `json:"type"`
}

type treeResponse struct {
	Truncated bool        `json:"truncated"`
	Tree      []treeEntry `json:"tree"`
}

type dynamic struct {
	Prefix string `json:"prefix"`
	Path   string `json:"path"`
}

type dynamicPrefix struct {
	Prefix string `json:"prefix"`
	Path   string `json:"path"`
}

type syncer struct {
	client        *http.Client
	token         string
	results       []result
	changes       []change
	trees         map[string][]string
	releaseAssets map[string]map[string]string
	releaseMu     sync.Mutex
	mu            sync.Mutex
	formatSem     chan struct{}
}

type syncTask struct {
	src       source
	groupID   int
	remoteURL string
	name      string
	prefix    string
}

var versionRE = regexp.MustCompile(`^(.+)\.v([0-9]+(\.[0-9]+)*)\.js$`)

// main 启动第三方资源同步流程。
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "::error::", err)
		os.Exit(1)
	}
}

// run 读取配置、构建任务、并发同步资源并生成报告。
func run() error {
	data, err := os.ReadFile("Res/vendor/config.json")
	if err != nil {
		return err
	}
	var cfg config
	if err = json.Unmarshal(data, &cfg); err != nil {
		return fmt.Errorf("解析配置失败: %w", err)
	}
	if len(cfg.Sources) == 0 {
		return errors.New("config.json 中没有 sources")
	}

	transport := &http.Transport{
		DialContext: (&net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		MaxIdleConns:        maxIdleConns,
		MaxIdleConnsPerHost: maxIdleConnsPerHost,
		MaxConnsPerHost:     maxConnsPerHost,
		TLSHandshakeTimeout: 10 * time.Second,
		ResponseHeaderTimeout: 20 * time.Second,
	}
	s := &syncer{
		client: &http.Client{
			Transport: transport,
			Timeout: 45 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if req.URL.Scheme != "https" || len(via) >= 5 {
					return errors.New("拒绝非 HTTPS 或过多重定向")
				}
				return nil
			},
		},
		token: os.Getenv("TOKEN"),
		trees:         make(map[string][]string),
		releaseAssets: make(map[string]map[string]string),
		formatSem:     make(chan struct{}, formatWorkers),
	}

	m := manifest{}
	var tasks []syncTask
	seenTargets := make(map[string]string, len(cfg.Sources))
	for i, src := range cfg.Sources {
		if err := validateSource(src); err != nil {
			fmt.Printf("::error title=配置错误::%s: %v\n", src.Name, err)
			s.results = append(s.results, result{Source: src.Name, Key: src.Key, Target: src.Target, Name: "-", Type: "其他", Status: "下载失败", HTTP: "-", URL: "-", Error: err.Error(), Format: "不适用"})
			m.Groups = append(m.Groups, group{Name: src.Name, Target: src.Target, Key: src.Key})
			continue
		}
		if previous, ok := seenTargets[src.Target]; ok {
			err := fmt.Errorf("target 与来源 %s 冲突", previous)
			fmt.Printf("::error title=配置错误::%s: %v\n", src.Name, err)
			s.results = append(s.results, result{Source: src.Name, Key: src.Key, Target: src.Target, Name: "-", Type: "其他", Status: "下载失败", HTTP: "-", URL: "-", Error: err.Error(), Format: "不适用"})
			m.Groups = append(m.Groups, group{Name: src.Name, Target: src.Target, Key: src.Key})
			continue
		}
		seenTargets[src.Target] = src.Name
		g := group{Name: src.Name, Target: src.Target, Key: src.Key}
		keys := make([]string, 0, len(src.Files))
		for rawURL := range src.Files {
			keys = append(keys, rawURL)
		}
		sort.Strings(keys)

		for _, rawURL := range keys {
			var fixed string
			if json.Unmarshal(src.Files[rawURL], &fixed) == nil && fixed != "" {
				tasks = append(tasks, syncTask{src: src, groupID: i, remoteURL: rawURL, name: fixed})
				continue
			}
			prefixes, err := readPrefixes(src.Files[rawURL])
			if err != nil {
				s.addFailure(src, "-", "其他", rawURL, "配置值必须是文件名、prefix 对象或 prefix 数组: "+err.Error())
				continue
			}
			paths, err := s.treeFiles(rawURL)
			if err != nil {
				for _, item := range prefixes {
					s.addFailure(src, item.Prefix, "脚本", rawURL, "获取上游文件列表失败: "+err.Error())
				}
				continue
			}
			for _, item := range prefixes {
				remote := latestFile(paths, item.Prefix)
				if remote == "" {
					s.addFailure(src, item.Prefix, "脚本", rawURL, "未找到匹配的版本文件")
					continue
				}
				remoteURL, err := rawTreeURL(rawURL, remote)
				if err != nil {
					s.addFailure(src, item.Prefix, "脚本", rawURL, err.Error())
					continue
				}
				name := path.Join(item.Path, path.Base(remote))
				tasks = append(tasks, syncTask{src: src, groupID: i, remoteURL: remoteURL, name: name, prefix: item.Prefix})
			}
		}
		m.Groups = append(m.Groups, g)
	}

	if len(tasks) > 0 {
		jobs := make(chan int)
		var wg sync.WaitGroup
		for i := 0; i < downloadWorkers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for index := range jobs {
					task := tasks[index]
					if !s.syncFile(task.src, task.groupID, task.remoteURL, task.name) {
						tasks[index].prefix = ""
					}
				}
			}()
		}
		for i := range tasks {
			jobs <- i
		}
		close(jobs)
		wg.Wait()

		for _, task := range tasks {
			if task.prefix != "" {
				s.removeOldVersions(task.src, task.groupID, task.prefix, task.name, task.remoteURL)
			}
		}
	}

	sourceOrder := make(map[string]int, len(cfg.Sources))
	for i, src := range cfg.Sources {
		sourceOrder[src.Name] = i
	}
	sort.SliceStable(s.results, func(i, j int) bool {
		a, b := s.results[i], s.results[j]
		if sourceOrder[a.Source] != sourceOrder[b.Source] {
			return sourceOrder[a.Source] < sourceOrder[b.Source]
		}
		return a.Name < b.Name
	})
	sort.SliceStable(s.changes, func(i, j int) bool {
		a, b := s.changes[i], s.changes[j]
		if a.Group != b.Group {
			return a.Group < b.Group
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		return !a.Parsed && b.Parsed
	})

	m.Changes = s.changes
	for i := range m.Groups {
		for _, c := range s.changes {
			if c.Group == i {
				m.Groups[i].Changed = append(m.Groups[i].Changed, c.Path)
			}
		}
	}
	if err := writeJSON(os.Getenv("SYNC_MANIFEST"), m); err != nil {
		return fmt.Errorf("写入同步清单失败: %w", err)
	}
	if err := writeChangelog(os.Getenv("CHANGELOG_FILE"), s.changes); err != nil {
		return fmt.Errorf("写入更新记录失败: %w", err)
	}
	if err := writeReport(s.results); err != nil {
		return fmt.Errorf("生成同步报告失败: %w", err)
	}
	printSummary(s.results)
	return nil
}

// validateSource 检查资源来源配置是否合法。
func validateSource(src source) error {
	if strings.TrimSpace(src.Name) == "" || !regexp.MustCompile(`^[a-z0-9]{2}$`).MatchString(src.Key) {
		return errors.New("来源名称或两位 key 无效")
	}
	target := filepath.Clean(src.Target)
	if target != src.Target || !strings.HasPrefix(target, "Res/vendor/source/") {
		return errors.New("target 必须位于 Res/vendor/source/ 下")
	}
	if len(src.Files) == 0 {
		return errors.New("files 为空")
	}
	return nil
}

// readPrefixes 解析动态文件配置中的文件名前缀。
func readPrefixes(raw json.RawMessage) ([]dynamicPrefix, error) {
	var obj dynamic
	if json.Unmarshal(raw, &obj) == nil && obj.Prefix != "" {
		return []dynamicPrefix{{Prefix: obj.Prefix, Path: obj.Path}}, nil
	}
	var arr []dynamicPrefix
	if json.Unmarshal(raw, &arr) == nil && len(arr) > 0 {
		for _, item := range arr {
			if item.Prefix == "" {
				return nil, errors.New("prefix 不能为空")
			}
		}
		return arr, nil
	}
	var legacy []string
	if json.Unmarshal(raw, &legacy) == nil && len(legacy) > 0 {
		items := make([]dynamicPrefix, 0, len(legacy))
		for _, prefix := range legacy {
			if prefix == "" {
				return nil, errors.New("prefix 不能为空")
			}
			items = append(items, dynamicPrefix{Prefix: prefix})
		}
		return items, nil
	}
	return nil, errors.New("无法识别动态文件配置")
}

// request 通过 HTTPS 请求资源，并处理重试、响应大小和访问限制。
func (s *syncer) request(rawURL, ua, accept string) ([]byte, int, string, error) {
	if strings.Contains(rawURL, "/releases/latest-prerelease/download/") {
		resolved, err := s.latestPrereleaseURL(rawURL)
		if err != nil {
			return nil, 0, "", err
		}
		rawURL = resolved
	}
	u, err := url.Parse(rawURL)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return nil, 0, "", errors.New("仅允许有效 HTTPS URL")
	}
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		req, reqErr := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
		if reqErr != nil {
			cancel()
			return nil, 0, "", reqErr
		}
		req.Header.Set("User-Agent", ua)
		if req.Header.Get("User-Agent") == "" {
			req.Header.Set("User-Agent", "ThirdParty-Sync/1.0")
		}
		if accept != "" {
			req.Header.Set("Accept", accept)
		}
		if u.Host == "api.github.com" && s.token != "" {
			req.Header.Set("Authorization", "Bearer "+s.token)
		}
		if strings.HasPrefix(rawURL, "https://api.github.com/repos/Z0714Y/Y/contents/") {
			if s.token == "" {
				cancel()
				return nil, 0, "", errors.New("未配置 TOKEN，无法读取私有仓库文件")
			}
			req.Header.Set("Accept", "application/vnd.github.raw")
		}
		resp, doErr := s.client.Do(req)
		if doErr != nil {
			cancel()
			lastErr = doErr
			if attempt < 2 {
				time.Sleep(2 * time.Second)
				continue
			}
			break
		}
		body, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		cancel()
		if readErr != nil {
			lastErr = readErr
			if attempt < 2 {
				time.Sleep(2 * time.Second)
				continue
			}
			break
		}
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return body, resp.StatusCode, resp.Request.URL.String(), nil
		}
		lastErr = fmt.Errorf("HTTP %d", resp.StatusCode)
		if resp.StatusCode < 500 && resp.StatusCode != 429 {
			return nil, resp.StatusCode, resp.Request.URL.String(), lastErr
		}
		if attempt < 2 {
			time.Sleep(2 * time.Second)
		}
	}
	return nil, 0, "", lastErr
}

// latestPrereleaseURL 将动态预发布链接解析为最新预发布版本的资源地址。
func (s *syncer) latestPrereleaseURL(rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil || u.Host != "github.com" {
		return "", errors.New("动态预发布 URL 无效")
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) != 6 || parts[2] != "releases" || parts[3] != "latest-prerelease" || parts[4] != "download" {
		return "", errors.New("动态预发布 URL 格式应为 /owner/repo/releases/latest-prerelease/download/asset")
	}
	repo := parts[0] + "/" + parts[1]
	asset := parts[5]

	s.releaseMu.Lock()
	defer s.releaseMu.Unlock()
	if downloadURL := s.releaseAssets[repo][asset]; downloadURL != "" {
		return downloadURL, nil
	}

	api := "https://api.github.com/repos/" + repo + "/releases?per_page=100"
	body, _, _, err := s.request(api, "", "application/vnd.github+json")
	if err != nil {
		return "", fmt.Errorf("获取 %s 预发布版本失败: %w", repo, err)
	}
	var releases []struct {
		Draft      bool `json:"draft"`
		Prerelease bool `json:"prerelease"`
		Assets     []struct {
			Name               string `json:"name"`
			BrowserDownloadURL string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(body, &releases); err != nil {
		return "", fmt.Errorf("解析 %s Release 列表失败: %w", repo, err)
	}
	for _, release := range releases {
		if release.Draft || !release.Prerelease {
			continue
		}
		assets := make(map[string]string, len(release.Assets))
		for _, item := range release.Assets {
			assets[item.Name] = item.BrowserDownloadURL
		}
		s.releaseAssets[repo] = assets
		if downloadURL := assets[asset]; downloadURL != "" {
			return downloadURL, nil
		}
		return "", fmt.Errorf("%s 最新预发布版本中不存在资源 %s", repo, asset)
	}
	return "", fmt.Errorf("%s 没有可用的预发布版本", repo)
}

// treeFiles 获取并缓存 GitHub 目录中的文件列表。
func (s *syncer) treeFiles(rawURL string) ([]string, error) {
	u, err := url.Parse(rawURL)
	if err != nil || u.Host != "github.com" {
		return nil, errors.New("动态目录 URL 必须是 github.com/tree 链接")
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) < 4 || parts[2] != "tree" {
		return nil, errors.New("动态目录 URL 格式应为 /owner/repo/tree/branch/path")
	}
	owner, repo, branch := parts[0], parts[1], parts[3]
	dir := strings.Join(parts[4:], "/")
	cacheKey := owner + "/" + repo + "/" + branch
	all, ok := s.trees[cacheKey]
	if !ok {
		api := "https://api.github.com/repos/" + owner + "/" + repo + "/git/trees/" + url.PathEscape(branch) + "?recursive=1"
		body, _, _, err := s.request(api, "", "application/vnd.github+json")
		if err != nil {
			return nil, err
		}
		var tree treeResponse
		if err := json.Unmarshal(body, &tree); err != nil {
			return nil, err
		}
		if tree.Truncated {
			return nil, errors.New("GitHub Tree API 返回截断结果")
		}
		for _, item := range tree.Tree {
			if item.Type == "blob" {
				all = append(all, item.Path)
			}
		}
		s.trees[cacheKey] = all
	}
	var matched []string
	for _, p := range all {
		if strings.HasPrefix(p, dir+"/") || dir == "" {
			matched = append(matched, p)
		}
	}
	return matched, nil
}

// latestFile 根据前缀选择版本号最高的文件。
func latestFile(paths []string, prefix string) string {
	var found []string
	for _, p := range paths {
		name := path.Base(p)
		m := versionRE.FindStringSubmatch(name)
		if m != nil && m[1] == prefix {
			found = append(found, p)
		}
	}
	sort.Slice(found, func(i, j int) bool {
		a := versionRE.FindStringSubmatch(path.Base(found[i]))[2]
		b := versionRE.FindStringSubmatch(path.Base(found[j]))[2]
		cmp := compareVersion(a, b)
		if cmp == 0 {
			return found[i] < found[j]
		}
		return cmp < 0
	})
	if len(found) == 0 {
		return ""
	}
	return found[len(found)-1]
}

// compareVersion 按数字段比较两个版本号。
func compareVersion(a, b string) int {
	aa, bb := strings.Split(a, "."), strings.Split(b, ".")
	n := len(aa)
	if len(bb) > n {
		n = len(bb)
	}
	for i := 0; i < n; i++ {
		x, y := 0, 0
		if i < len(aa) {
			x, _ = strconv.Atoi(aa[i])
		}
		if i < len(bb) {
			y, _ = strconv.Atoi(bb[i])
		}
		if x < y {
			return -1
		}
		if x > y {
			return 1
		}
	}
	return 0
}

// rawTreeURL 将 GitHub 目录链接转换为文件原始内容链接。
func rawTreeURL(dirURL, remotePath string) (string, error) {
	u, err := url.Parse(dirURL)
	if err != nil {
		return "", err
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) < 4 {
		return "", errors.New("动态目录 URL 无法解析")
	}
	return "https://raw.githubusercontent.com/" + parts[0] + "/" + parts[1] + "/" + parts[3] + "/" + strings.TrimPrefix(remotePath, "/"), nil
}

// syncFile 下载资源、格式化 JavaScript，并分别写入原始目录和处理目录。
func (s *syncer) syncFile(src source, groupID int, remoteURL, name string) bool {
	if name == "" || name == "." || name == ".." || path.IsAbs(name) || path.Clean(name) != name || strings.HasPrefix(name, "../") || strings.Contains(name, "\\") {
		s.addFailure(src, name, fileType(name), remoteURL, "本地相对路径无效")
		return false
	}
	body, status, _, err := s.request(remoteURL, src.UA, "")
	if err != nil {
		httpCode := strconv.Itoa(status)
		if status == 0 {
			httpCode = "-"
		}
		s.mu.Lock()
		s.results = append(s.results, result{Source: src.Name, Key: src.Key, Target: src.Target, Name: name, Type: fileType(name), Status: "下载失败", HTTP: httpCode, URL: remoteURL, Error: err.Error(), Format: "不适用"})
		s.mu.Unlock()
		fmt.Printf("::warning title=下载失败::%s/%s | %s | %v\n", src.Name, name, httpCode, err)
		return false
	}

	parsedBody := body
	formatStatus := "不适用"
	if strings.HasSuffix(strings.ToLower(name), ".js") {
		switch {
		case len(bytes.TrimSpace(body)) == 0:
			formatStatus = "上游空文件"
		case isNonJavaScript(body):
			formatStatus = "非 JavaScript，已跳过"
		default:
			s.formatSem <- struct{}{}
			defer func() { <-s.formatSem }()
			if formatted, ok := formatJS(body); ok {
				parsedBody = formatted
				formatStatus = "成功"
			} else {
				formatStatus = "失败"
				fmt.Printf("::warning title=格式化失败::%s | 保留原始下载内容\n", name)
			}
		}
	}

	rawTarget := filepath.Join(src.Target, filepath.FromSlash(name))
	rawStatus, rawDiff, err := syncOne(rawTarget, body)
	if err != nil {
		s.mu.Lock()
		s.results = append(s.results, result{Source: src.Name, Key: src.Key, Target: src.Target, Name: name, Type: fileType(name), Status: "写入失败", RawStatus: "写入失败", HTTP: strconv.Itoa(status), URL: remoteURL, Error: "保存原始文件失败: " + err.Error(), Format: "不适用"})
		s.mu.Unlock()
		fmt.Printf("::error title=写入失败::%s/%s 原始文件 | %v\n", src.Name, name, err)
		return false
	}
	if rawStatus != "无变化" {
		s.mu.Lock()
		s.changes = append(s.changes, change{Source: src.Name, Key: src.Key, Group: groupID, Name: name, Path: filepath.ToSlash(rawTarget), Status: rawStatus})
		s.mu.Unlock()
	}

	parsedDir := strings.Replace(src.Target, "Res/vendor/source/", "Res/vendor/parsed/", 1)
	parsedTarget := filepath.Join(parsedDir, filepath.FromSlash(name))
	parsedStatus, parsedDiff, err := syncOne(parsedTarget, parsedBody)
	if err != nil {
		s.mu.Lock()
		s.results = append(s.results, result{Source: src.Name, Key: src.Key, Target: src.Target, Name: name, Type: fileType(name), Status: "写入失败", RawStatus: rawStatus, RawDiff: rawDiff, HTTP: strconv.Itoa(status), URL: remoteURL, Error: "保存处理文件失败: " + err.Error(), Format: formatStatus})
		s.mu.Unlock()
		fmt.Printf("::error title=写入失败::%s/%s 处理文件 | %v\n", src.Name, name, err)
		return false
	}
	if parsedStatus != "无变化" {
		s.mu.Lock()
		s.changes = append(s.changes, change{Source: src.Name, Key: src.Key, Group: groupID, Name: name, Path: filepath.ToSlash(parsedTarget), Status: parsedStatus, Diff: parsedDiff, Parsed: true})
		s.mu.Unlock()
	}
	s.mu.Lock()
	s.results = append(s.results, result{Source: src.Name, Key: src.Key, Target: src.Target, Name: name, Type: fileType(name), Status: parsedStatus, RawStatus: rawStatus, RawDiff: rawDiff, Diff: parsedDiff, HTTP: strconv.Itoa(status), URL: remoteURL, Error: "-", Format: formatStatus})
	s.mu.Unlock()
	if rawStatus != "无变化" || parsedStatus != "无变化" {
		fmt.Printf("%s %s/%s\n", parsedStatus, src.Name, name)
	}
	return true
}

// syncOne 比较并写入单个文件，返回变更状态和差异文件。
func syncOne(file string, body []byte) (string, string, error) {
	old, err := os.ReadFile(file)
	if err != nil && !os.IsNotExist(err) {
		return "写入失败", "", err
	}
	if err == nil && bytes.Equal(old, body) {
		return "无变化", "", nil
	}
	status := "新增成功"
	if err == nil {
		status = "更新成功"
	}
	var diff string
	if err == nil {
		diff = makeDiff(old, body, false)
	}
	if err := atomicWrite(file, body); err != nil {
		return "写入失败", "", err
	}
	return status, diff, nil
}

// removeOldVersions 删除同一前缀下不再使用的旧版本文件。
func (s *syncer) removeOldVersions(src source, groupID int, prefix, current, rawURL string) {
	parsedRoot := strings.Replace(src.Target, "Res/vendor/source/", "Res/vendor/parsed/", 1)
	dir := path.Dir(current)
	base := path.Base(current)
	rawDir := filepath.Join(src.Target, filepath.FromSlash(dir))
	parsedDir := filepath.Join(parsedRoot, filepath.FromSlash(dir))
	names := map[string]bool{}
	for _, folder := range []string{rawDir, parsedDir} {
		entries, err := os.ReadDir(folder)
		if err != nil && !os.IsNotExist(err) {
			s.addWriteFailure(src, current, "脚本", rawURL, "读取版本目录失败: "+err.Error())
			continue
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				names[entry.Name()] = true
			}
		}
	}

	ordered := make([]string, 0, len(names))
	for name := range names {
		ordered = append(ordered, name)
	}
	sort.Strings(ordered)

	for _, name := range ordered {
		if name == base {
			continue
		}
		m := versionRE.FindStringSubmatch(name)
		if m == nil || m[1] != prefix {
			continue
		}

		relativeName := name
		if dir != "." {
			relativeName = path.Join(dir, name)
		}
		rawTarget := filepath.Join(rawDir, name)
		parsedTarget := filepath.Join(parsedDir, name)
		rawRemoved, rawDiff, rawErr := removeOne(rawTarget)
		parsedRemoved, parsedDiff, parsedErr := removeOne(parsedTarget)
		if rawErr != nil {
			s.addWriteFailure(src, relativeName, "脚本", rawURL, "删除原始旧版本失败: "+rawErr.Error())
		}
		if parsedErr != nil {
			s.addWriteFailure(src, relativeName, "脚本", rawURL, "删除处理旧版本失败: "+parsedErr.Error())
		}
		if rawRemoved {
			s.changes = append(s.changes, change{Source: src.Name, Key: src.Key, Group: groupID, Name: relativeName, Path: filepath.ToSlash(rawTarget), Status: "删除成功"})
		}
		if parsedRemoved {
			s.changes = append(s.changes, change{Source: src.Name, Key: src.Key, Group: groupID, Name: relativeName, Path: filepath.ToSlash(parsedTarget), Status: "删除成功", Diff: parsedDiff, Parsed: true})
		}
		if rawRemoved || parsedRemoved {
			rawStatus, parsedStatus := "无变化", "无变化"
			if rawRemoved {
				rawStatus = "删除成功"
			}
			if parsedRemoved {
				parsedStatus = "删除成功"
			}
			s.results = append(s.results, result{Source: src.Name, Key: src.Key, Target: src.Target, Name: relativeName, Type: "脚本", Status: parsedStatus, RawStatus: rawStatus, RawDiff: rawDiff, Diff: parsedDiff, HTTP: "-", URL: rawURL, Error: "-", Format: "不适用"})
		}
	}
}

// removeOne 删除单个文件并生成删除差异。
func removeOne(file string) (bool, string, error) {
	old, err := os.ReadFile(file)
	if os.IsNotExist(err) {
		return false, "", nil
	}
	if err != nil {
		return false, "", err
	}
	diff := makeDiff(old, nil, false)
	if err := os.Remove(file); err != nil {
		return false, "", err
	}
	return true, diff, nil
}

// addWriteFailure 记录文件写入失败结果并输出警告。
func (s *syncer) addWriteFailure(src source, name, kind, rawURL, message string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.results = append(s.results, result{Source: src.Name, Key: src.Key, Target: src.Target, Name: name, Type: kind, Status: "写入失败", HTTP: "-", URL: rawURL, Error: message, Format: "不适用"})
	fmt.Printf("::error title=写入失败::%s/%s | %s\n", src.Name, name, message)
}

// addFailure 记录资源同步失败结果并输出警告。
func (s *syncer) addFailure(src source, name, kind, rawURL, message string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.results = append(s.results, result{Source: src.Name, Key: src.Key, Target: src.Target, Name: name, Type: kind, Status: "下载失败", HTTP: "-", URL: rawURL, Error: message, Format: "不适用"})
	fmt.Printf("::warning title=同步失败::%s/%s | %s\n", src.Name, name, message)
}

// fileType 根据文件扩展名识别资源类型。
func fileType(name string) string {
	lower := strings.ToLower(name)
	if strings.HasSuffix(lower, ".plugin") || strings.HasSuffix(lower, ".lpx") || strings.HasSuffix(lower, ".sgmodule") {
		return "插件"
	}
	if strings.HasSuffix(lower, ".js") {
		return "脚本"
	}
	return "其他"
}

// isNonJavaScript 识别规则和任务配置，避免将其交给 JavaScript 格式化器。
func isNonJavaScript(body []byte) bool {
	text := strings.TrimSpace(strings.TrimPrefix(string(body), "\uFEFF"))
	if text == "" || json.Valid([]byte(text)) {
		return false
	}

	ruleRE := regexp.MustCompile(`^(DOMAIN(?:-SUFFIX|-KEYWORD|-WILDCARD)?|IP-CIDR6?|IP-ASN|GEOIP|PROCESS-NAME|USER-AGENT|URL-REGEX|RULE-SET|DOMAIN-SET|AND|OR|NOT|DEST-PORT|SRC-IP|IN-PORT|IN-TYPE|IN-USER|IN-PROTOCOL|DEVICE-NAME|WIFI-SSID|FINAL|MATCH),`)
	taskRE := regexp.MustCompile(`^(cron|interval|event|script-path|timeout|tag|wake-system|enabled)\s*=`)
	found := false
	inBlock := false

	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
).MatchString(line) {
			continue
		}
		if inBlock {
			if end := strings.Index(line, "*/"); end >= 0 {
				inBlock = false
				line = strings.TrimSpace(line[end+2:])
				if line == "" {
					continue
				}
			} else {
				continue
			}
		}
		if strings.HasPrefix(line, "/*") {
			if end := strings.Index(line, "*/"); end >= 0 {
				line = strings.TrimSpace(line[end+2:])
				if line == "" {
					continue
				}
			} else {
				inBlock = true
				continue
			}
		}
		if ruleRE.MatchString(line) || taskRE.MatchString(line) {
			found = true
			continue
		}
		return false
	}
	return found
}

// formatParser 根据文件内容选择 Prettier 解析器。
func formatParser(body []byte) string {
	if json.Valid(body) {
		return "json"
	}
	return "babel"
}

// formatJS 使用 Prettier 格式化 JavaScript，失败时返回原始内容。
func formatJS(body []byte) ([]byte, bool) {
	prettier, err := exec.LookPath("prettier")
	if err != nil {
		return body, false
	}
	in, err := os.CreateTemp("", "prettier-input-*.js")
	if err != nil {
		return body, false
	}
	defer os.Remove(in.Name())
	if _, err = in.Write(body); err != nil {
		in.Close()
		return body, false
	}
	if err = in.Chmod(0644); err != nil {
		in.Close()
		return body, false
	}
	if err = in.Close(); err != nil {
		return body, false
	}
	cmd := exec.Command("sudo", "-u", "nobody", "--", "env", "PATH="+os.Getenv("PATH"), "HOME=/tmp", prettier, "--no-config", "--no-editorconfig", "--ignore-path", "/dev/null", "--parser", formatParser(body), "--print-width", "80", "--tab-width", "2", "--trailing-comma", "none", "--end-of-line", "lf", in.Name())
	cmd.Dir = os.TempDir()
	var out, stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil || out.Len() == 0 {
		message := strings.TrimSpace(stderr.String())
		if len(message) > 300 {
			message = message[:300]
		}
		fmt.Printf("::warning title=Prettier 执行失败::%v %s\\n", err, message)
		return body, false
	}
	return out.Bytes(), true
}

// atomicWrite 通过临时文件和校验安全写入目标文件。
func atomicWrite(file string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(file), ".sync-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err = tmp.Chmod(0644); err == nil {
		_, err = tmp.Write(data)
	}
	if err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	want := sha256.Sum256(data)
	gotData, err := os.ReadFile(tmp.Name())
	if err != nil {
		return err
	}
	got := sha256.Sum256(gotData)
	if hex.EncodeToString(want[:]) != hex.EncodeToString(got[:]) {
		return errors.New("临时文件 SHA-256 校验失败")
	}
	return os.Rename(tmp.Name(), file)
}

// makeDiff 生成旧内容与新内容之间的差异文件。
func makeDiff(old, current []byte, added bool) string {
	oldFile, err := os.CreateTemp("", "sync-old-*.tmp")
	if err != nil {
		return ""
	}
	defer os.Remove(oldFile.Name())
	newFile, err := os.CreateTemp("", "sync-new-*.tmp")
	if err != nil {
		oldFile.Close()
		return ""
	}
	defer os.Remove(newFile.Name())
	if !added {
		oldFile.Write(old)
	}
	newFile.Write(current)
	oldFile.Close()
	newFile.Close()
	diffFile, err := os.CreateTemp("", "sync-diff-*.patch")
	if err != nil {
		return ""
	}
	diffPath := diffFile.Name()
	diffFile.Close()
	cmd := exec.Command("diff", "-U3", "--label", "旧版", "--label", "新版", oldFile.Name(), newFile.Name())
	out, _ := cmd.Output()
	if len(out) == 0 {
		os.Remove(diffPath)
		return ""
	}
	if err := os.WriteFile(diffPath, out, 0600); err != nil {
		os.Remove(diffPath)
		return ""
	}
	return diffPath
}

// writeJSON 将数据序列化为 JSON 并写入文件。
func writeJSON(file string, value any) error {
	if file == "" {
		file = filepath.Join(os.TempDir(), "vendor-sync.json")
	}
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(file, append(data, '\n'), 0600)
}

// writeChangelog 将所有来源的处理文件变更写入更新记录。
func writeChangelog(file string, changes []change) error {
	if file == "" {
		file = filepath.Join(os.TempDir(), "source-changelog.tsv")
	}
	var b strings.Builder
	for _, c := range changes {
		if !c.Parsed || c.Diff == "" {
			continue
		}
		fmt.Fprintf(&b, "%s\t%s\t%s\t%s\t%s\t%s\n", c.Key, c.Source, c.Status, c.Name, c.Diff, c.Path)
	}
	return os.WriteFile(file, []byte(b.String()), 0600)
}

// writeReport 汇总同步结果并生成 Markdown 报告。
func writeReport(results []result) error {
	var b strings.Builder
	beijing := time.FixedZone("UTC+8", 8*60*60)
	fmt.Fprintf(&b, "生成时间：%s（北京时间 UTC+8）\n\n", time.Now().In(beijing).Format("2006-01-02 15:04:05"))
	total, plugins, scripts, other := 0, 0, 0, 0
	added, updated, deleted, unchanged, failed, writeFailed, formatFailed, skipped, empty := 0, 0, 0, 0, 0, 0, 0, 0, 0
	dirs := make([]string, 0)
	seen := map[string]bool{}
	for _, r := range results {
		total++
		switch r.Type {
		case "插件":
			plugins++
		case "脚本":
			scripts++
		default:
			other++
		}
		if !seen[r.Target] {
			seen[r.Target] = true
			dirs = append(dirs, r.Target)
		}
		switch {
		case r.Status == "下载失败":
			failed++
		case r.Status == "写入失败":
			writeFailed++
		case r.RawStatus == "删除成功" || r.Status == "删除成功":
			deleted++
		case r.RawStatus == "新增成功" || r.Status == "新增成功":
			added++
		case r.RawStatus == "更新成功" || r.Status == "更新成功":
			updated++
		default:
			unchanged++
		}
		switch r.Format {
		case "失败":
			formatFailed++
		case "非 JavaScript，已跳过":
			skipped++
		case "上游空文件":
			empty++
		}
	}
	sort.Strings(dirs)

	b.WriteString("## 更新\n\n")
	hasUpdate := false
	for _, dir := range dirs {
		parsedDir := strings.Replace(dir, "Res/vendor/source/", "Res/vendor/parsed/", 1)
		for _, r := range results {
			if r.Target != dir {
				continue
			}
			if r.RawStatus == "新增成功" || r.RawStatus == "更新成功" || r.RawStatus == "删除成功" {
				hasUpdate = true
				fmt.Fprintf(&b, "- 原始 %s/%s · %s\n", dir, r.Name, r.RawStatus)
				writeDiff(&b, r.RawDiff)
			}
			if r.Status == "新增成功" || r.Status == "更新成功" || r.Status == "删除成功" {
				hasUpdate = true
				fmt.Fprintf(&b, "- 处理 %s/%s · %s\n", parsedDir, r.Name, r.Status)
				writeDiff(&b, r.Diff)
			}
		}
	}
	if !hasUpdate {
		b.WriteString("无\n")
	}

	b.WriteString("\n## 失败\n\n")
	if failed+writeFailed+formatFailed == 0 {
		b.WriteString("无\n")
	} else {
		for _, r := range results {
			switch {
			case r.Status == "下载失败":
				fmt.Fprintf(&b, "- %s/%s · HTTP %s · %s\n", r.Target, r.Name, r.HTTP, r.Error)
			case r.Status == "写入失败":
				fmt.Fprintf(&b, "- %s/%s · %s\n", r.Target, r.Name, r.Error)
			case r.Format == "失败":
				fmt.Fprintf(&b, "- %s/%s · 格式化失败，处理目录保留原始下载内容\n", r.Target, r.Name)
			}
		}
	}
	b.WriteString("\n## 跳过\n\n")
	if skipped+empty == 0 {
		b.WriteString("无\n")
	} else {
		for _, r := range results {
			if r.Format == "非 JavaScript，已跳过" || r.Format == "上游空文件" {
				fmt.Fprintf(&b, "- %s/%s · %s\n", r.Target, r.Name, r.Format)
			}
		}
	}

	fmt.Fprintf(&b, "\n## 统计\n\n目录 %d · 资源 %d · 插件 %d · 脚本 %d · 其他 %d\n", len(dirs), total, plugins, scripts, other)
	fmt.Fprintf(&b, "新增 %d · 更新 %d · 删除 %d · 无变化 %d\n", added, updated, deleted, unchanged)
	fmt.Fprintf(&b, "下载失败 %d · 写入失败 %d · 格式化失败 %d · 非 JavaScript 跳过 %d · 上游空文件 %d\n", failed, writeFailed, formatFailed, skipped, empty)
	return atomicWrite("Res/vendor/report.md", []byte(b.String()))
}

// writeDiff 将差异文件嵌入 Markdown 报告。
func writeDiff(b *strings.Builder, file string) {
	if file == "" {
		return
	}
	diff, err := os.ReadFile(file)
	if err != nil || len(diff) == 0 {
		return
	}
	b.WriteString("  <details>\n  <summary>展开差异</summary>\n\n  " + strings.Repeat("`", 3) + "diff\n")
	b.Write(diff)
	b.WriteString("\n  " + strings.Repeat("`", 3) + "\n  </details>\n")
}

// printSummary 在终端输出本次同步的统计结果。
func printSummary(results []result) {
	added, updated, deleted, unchanged, failed, writeFailed := 0, 0, 0, 0, 0, 0
	for _, r := range results {
		switch {
		case r.Status == "下载失败":
			failed++
		case r.Status == "写入失败":
			writeFailed++
		case r.RawStatus == "删除成功" || r.Status == "删除成功":
			deleted++
		case r.RawStatus == "新增成功" || r.Status == "新增成功":
			added++
		case r.RawStatus == "更新成功" || r.Status == "更新成功":
			updated++
		default:
			unchanged++
		}
	}
	fmt.Println("========== ThirdParty Sync ==========")
	fmt.Printf("资源：%d | 新增：%d | 更新：%d | 删除：%d | 无变化：%d | 下载失败：%d | 写入失败：%d\n",
		len(results), added, updated, deleted, unchanged, failed, writeFailed)
	fmt.Println("报告：Res/vendor/report.md")
	fmt.Println("=====================================")
}
