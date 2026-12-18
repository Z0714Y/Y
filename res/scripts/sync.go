// 同步外部资源，管理原始文件与格式化文件，并生成更新记录和报告。

package main

import (
	"bytes"
	"context"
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

// 单个远程资源允许的最大响应体积。
const maxResponseSize = 128 << 20

// 下载任务的最大并发数。
const downloadWorkers = 20

// JavaScript 格式化任务的最大并发数。
const formatWorkers = 5

// HTTP 客户端允许保留的最大空闲连接总数。
const maxIdleConns = 50

// HTTP 客户端对单个主机保留的最大空闲连接数。
const maxIdleConnsPerHost = 20

// HTTP 客户端对单个主机允许的最大连接数。
const maxConnsPerHost = 20

type source struct {
	Name    string                     `json:"name"`
	Type    string                     `json:"type"`
	Target  string                     `json:"target"`
	Enabled *bool                      `json:"enabled"`
	Key     string                     `json:"key"`
	UA      string                     `json:"ua"`
	Files   map[string]json.RawMessage `json:"files"`
}

type config struct {
	Input []source `json:"input"`
}

type result struct {
	Source    string `json:"source"`
	Target    string `json:"target"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	Status    string `json:"status"`
	HTTP      string `json:"http"`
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
	Changed []string `json:"changed"`
}

type manifest struct {
	Groups []group `json:"groups"`
}

type treeEntry struct {
	Path string `json:"path"`
	Type string `json:"type"`
}

type treeResponse struct {
	Truncated bool        `json:"truncated"`
	Tree      []treeEntry `json:"tree"`
}

type dynamicPrefix struct {
	Prefix string `json:"prefix"`
}

type syncer struct {
	client        *http.Client
	token         string
	repository    string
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
	success   bool
}

var (
	versionRE   = regexp.MustCompile(`^(.+)\.v([0-9]+(\.[0-9]+)*)\.js$`)
	sourceKeyRE = regexp.MustCompile(`^[a-z0-9]{2}$`)
)

// main 启动第三方资源同步流程。
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "::error::", err)
		os.Exit(1)
	}
}

// run 读取配置、构建任务、并发同步资源并生成报告。
func run() error {
	// 读取并校验统一配置，后续所有下载任务均由 input 配置生成。
	data, err := os.ReadFile("res/scripts/config.json")
	if err != nil {
		return err
	}
	var cfg config
	if err = json.Unmarshal(data, &cfg); err != nil {
		return fmt.Errorf("解析配置失败: %w", err)
	}
	if len(cfg.Input) == 0 {
		return errors.New("config.json 中没有 input")
	}
	enabled := false
	// 先验证来源名称、key、目标目录及 URL 唯一性；无效来源只记录错误，不影响其他来源。
	for _, src := range cfg.Input {
		if src.Enabled != nil && *src.Enabled {
			enabled = true
			break
		}
	}
	if !enabled {
		return errors.New("config.json 中没有启用的 input")
	}

	transport := &http.Transport{
		DialContext:           (&net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		MaxIdleConns:          maxIdleConns,
		MaxIdleConnsPerHost:   maxIdleConnsPerHost,
		MaxConnsPerHost:       maxConnsPerHost,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 20 * time.Second,
	}
	s := &syncer{
		client: &http.Client{
			Transport: transport,
			Timeout:   45 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if req.URL.Scheme != "https" || len(via) >= 5 {
					return errors.New("拒绝非 HTTPS 或过多重定向")
				}
				return nil
			},
		},
		token:         os.Getenv("TOKEN"),
		repository:    os.Getenv("GITHUB_REPOSITORY"),
		trees:         make(map[string][]string),
		releaseAssets: make(map[string]map[string]string),
		formatSem:     make(chan struct{}, formatWorkers),
	}

	m := manifest{}
	var tasks []syncTask
	seenTargets := make(map[string]string, len(cfg.Input))
	seenURLs := make(map[string]string)
	seenNames := make(map[string]bool, len(cfg.Input))
	seenKeys := make(map[string]bool, len(cfg.Input))
	for _, src := range cfg.Input {
		if err := validateSource(src); err != nil {
			recordConfigFailure(s, &m, src, err)
			continue
		}
		if seenNames[src.Name] || seenKeys[src.Key] {
			err := errors.New("来源名称或 key 重复")
			recordConfigFailure(s, &m, src, err)
			continue
		}
		conflict := ""
		for target, previous := range seenTargets {
			if src.Target == target || strings.HasPrefix(src.Target, target+"/") || strings.HasPrefix(target, src.Target+"/") {
				conflict = previous
				break
			}
		}
		if conflict != "" {
			err := fmt.Errorf("target 与来源 %s 冲突", conflict)
			recordConfigFailure(s, &m, src, err)
			continue
		}
		seenNames[src.Name] = true
		seenKeys[src.Key] = true
		seenTargets[src.Target] = src.Name
		if !*src.Enabled {
			continue
		}
		groupID := len(m.Groups)
		// 对配置中的 URL 排序，确保任务生成和最终提交顺序可重复。
		keys := make([]string, 0, len(src.Files))
		for rawURL := range src.Files {
			keys = append(keys, rawURL)
		}
		sort.Strings(keys)

		for _, rawURL := range keys {
			if previous, ok := seenURLs[rawURL]; ok {
				s.addFailure(src, rawURL, "其他", "URL 与来源 "+previous+" 重复，已跳过")
				continue
			}
			var fixed string
			if json.Unmarshal(src.Files[rawURL], &fixed) == nil && fixed != "" {
				seenURLs[rawURL] = src.Name
				tasks = append(tasks, syncTask{src: src, groupID: groupID, remoteURL: rawURL, name: fixed})
				continue
			}
			// 动态目录来源先读取前缀配置，再从上游文件列表中选择每个前缀的最新版本。
			prefixes, err := readPrefixes(src.Files[rawURL])
			if err != nil {
				s.addFailure(src, "-", "其他", "配置值必须是文件名、prefix 对象或 prefix 数组: "+err.Error())
				continue
			}
			seenURLs[rawURL] = src.Name
			paths, err := s.treeFiles(rawURL)
			if err != nil {
				for _, item := range prefixes {
					s.addFailure(src, item.Prefix, "脚本", "获取上游文件列表失败: "+err.Error())
				}
				continue
			}
			for _, item := range prefixes {
				remote := latestFile(paths, item.Prefix)
				if remote == "" {
					s.addFailure(src, item.Prefix, "脚本", "未找到匹配的版本文件")
					continue
				}
				remoteURL, err := rawTreeURL(rawURL, remote)
				if err != nil {
					s.addFailure(src, item.Prefix, "脚本", err.Error())
					continue
				}
				name := dynamicOutputPath(remote)
				tasks = append(tasks, syncTask{src: src, groupID: groupID, remoteURL: remoteURL, name: name, prefix: item.Prefix})
			}
		}
		m.Groups = append(m.Groups, group{Name: src.Name})
	}

	// 在启动并发下载前检查最终目标路径，避免不同来源写入同一文件。
	seenFiles := make(map[string]string, len(tasks))
	filteredTasks := tasks[:0]
	for _, task := range tasks {
		if task.name == "" || task.name == "." || task.name == ".." || path.IsAbs(task.name) || path.Clean(task.name) != task.name || strings.HasPrefix(task.name, "../") || strings.Contains(task.name, "\\") {
			s.addFailure(task.src, task.name, fileType(task.name), "无效输出路径")
			continue
		}
		target := filepath.ToSlash(filepath.Join(task.src.Target, filepath.FromSlash(task.name)))
		if previous, ok := seenFiles[target]; ok {
			s.addFailure(task.src, task.name, fileType(task.name), "目标路径重复，已由 "+previous+" 配置")
			continue
		}
		seenFiles[target] = task.remoteURL
		filteredTasks = append(filteredTasks, task)
	}
	tasks = filteredTasks

	// 使用固定数量 worker 并发处理任务；完成下载后再统一清理动态资源旧版本。
	if len(tasks) > 0 {
		jobs := make(chan int)
		var wg sync.WaitGroup
		for i := 0; i < downloadWorkers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for index := range jobs {
					task := tasks[index]
					tasks[index].success = s.syncFile(task.src, task.groupID, task.remoteURL, task.name)
				}
			}()
		}
		for i := range tasks {
			jobs <- i
		}
		close(jobs)
		wg.Wait()

		for _, task := range tasks {
			if task.success && task.prefix != "" {
				s.removeOldVersions(task.src, task.groupID, task.prefix, task.name)
			}
		}
	}

	// 按配置来源顺序和文件路径稳定排序结果，确保报告与提交清单可重复。
	sourceOrder := make(map[string]int, len(cfg.Input))
	for i, src := range cfg.Input {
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
	for _, r := range s.results {
		if r.RawDiff != "" {
			_ = os.Remove(r.RawDiff)
		}
	}
	printSummary(s.results)
	return nil
}

// recordConfigFailure 记录单个来源的配置错误，并保留对应的空分组。
func recordConfigFailure(s *syncer, m *manifest, src source, err error) {
	fmt.Printf("::error title=配置错误::%s: %v\n", src.Name, err)
	s.results = append(s.results, result{Source: src.Name, Target: src.Target, Name: "-", Type: "其他", Status: "下载失败", HTTP: "-", Error: err.Error(), Format: "不适用"})
	m.Groups = append(m.Groups, group{Name: src.Name})
}

// validateSource 检查资源来源配置是否合法。
func validateSource(src source) error {
	if strings.TrimSpace(src.Name) == "" ||
		(src.Type != "github" && src.Type != "http") || src.Enabled == nil ||
		!sourceKeyRE.MatchString(src.Key) {
		return errors.New("来源名称、类型、enabled 或两位 key 无效")
	}
	target := filepath.Clean(src.Target)
	if target != src.Target || !strings.HasPrefix(target, "res/source/") {
		return errors.New("target 必须位于 res/source/ 下")
	}
	if len(src.Files) == 0 {
		return errors.New("files 为空")
	}
	return nil
}

// parsedDirOf 将 res/source 下的目录映射到对应的 res/parsed 目录。
func parsedDirOf(sourceDir string) string {
	return strings.Replace(sourceDir, "res/source/", "res/parsed/", 1)
}

// dynamicOutputPath 将动态资源统一归类到 js/ 或 config/ 目录。
func dynamicOutputPath(remote string) string {
	dir := "config"
	if strings.EqualFold(path.Ext(remote), ".js") {
		dir = "js"
	}
	return path.Join(dir, path.Base(remote))
}

// readPrefixes 解析动态文件配置中的文件名前缀。
func readPrefixes(raw json.RawMessage) ([]dynamicPrefix, error) {
	var item dynamicPrefix
	if json.Unmarshal(raw, &item) == nil && item.Prefix != "" {
		return []dynamicPrefix{item}, nil
	}
	var items []dynamicPrefix
	if json.Unmarshal(raw, &items) == nil && len(items) > 0 {
		for _, item := range items {
			if item.Prefix == "" {
				return nil, errors.New("prefix 不能为空")
			}
		}
		return items, nil
	}
	return nil, errors.New("无法识别动态文件配置")
}

// request 通过 HTTPS 请求资源，并处理重试与访问限制。
func (s *syncer) request(rawURL, ua, accept string) ([]byte, int, error) {
	// 将 GitHub latest-prerelease 下载链接解析为最新预发布版本的实际资产地址。
	if strings.Contains(rawURL, "/releases/latest-prerelease/download/") {
		resolved, err := s.latestPrereleaseURL(rawURL)
		if err != nil {
			return nil, 0, err
		}
		rawURL = resolved
	}
	u, err := url.Parse(rawURL)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return nil, 0, errors.New("仅允许有效 HTTPS URL")
	}
	var lastErr error
	lastStatus := 0
	// 对网络错误、限流和服务端错误有限重试；普通客户端错误直接返回。
	for attempt := 0; attempt < 3; attempt++ {
		req, reqErr := http.NewRequest(http.MethodGet, rawURL, nil)
		if reqErr != nil {
			return nil, 0, reqErr
		}
		if ua == "" {
			ua = "Resource-Sync/1.0"
		}
		req.Header.Set("User-Agent", ua)
		if accept != "" {
			req.Header.Set("Accept", accept)
		}
		if u.Host == "api.github.com" && s.token != "" {
			req.Header.Set("Authorization", "Bearer "+s.token)
		}
		if u.Host == "api.github.com" && s.repository != "" && strings.HasPrefix(u.Path, "/repos/"+s.repository+"/contents/") {
			if s.token == "" {
				return nil, 0, errors.New("未配置 TOKEN，无法读取私有仓库文件")
			}
			req.Header.Set("Accept", "application/vnd.github.raw")
		}
		resp, doErr := s.client.Do(req)
		if doErr != nil {
			lastStatus = 0
			lastErr = doErr
			if attempt < 2 {
				time.Sleep(2 * time.Second)
				continue
			}
			break
		}
		lastStatus = resp.StatusCode
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxResponseSize+1))
		resp.Body.Close()
		if readErr != nil {
			lastErr = readErr
			if attempt < 2 {
				time.Sleep(2 * time.Second)
				continue
			}
			break
		}
		if int64(len(body)) > maxResponseSize {
			return nil, resp.StatusCode, fmt.Errorf("响应内容超过 %d MiB 上限", maxResponseSize>>20)
		}
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return body, resp.StatusCode, nil
		}
		lastErr = fmt.Errorf("HTTP %d", resp.StatusCode)
		if resp.StatusCode < 500 && resp.StatusCode != 429 {
			return nil, resp.StatusCode, lastErr
		}
		if attempt < 2 {
			time.Sleep(2 * time.Second)
		}
	}
	return nil, lastStatus, lastErr
}

// parseGitHubURL 解析 GitHub 网页链接，统一校验 HTTPS 协议和主机名。
func parseGitHubURL(rawURL string) ([]string, error) {
	u, err := url.Parse(rawURL)
	if err != nil || u.Scheme != "https" || u.Host != "github.com" {
		return nil, errors.New("GitHub URL 无效")
	}
	return strings.Split(strings.Trim(u.Path, "/"), "/"), nil
}

// latestPrereleaseURL 将动态预发布链接解析为最新预发布版本的资源地址。
func (s *syncer) latestPrereleaseURL(rawURL string) (string, error) {
	parts, err := parseGitHubURL(rawURL)
	if err != nil {
		return "", errors.New("动态预发布 URL 无效")
	}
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

	// Release 资产按版本发布时间倒序检查，缓存该仓库最新预发布版本的资产 URL。
	api := "https://api.github.com/repos/" + repo + "/releases?per_page=100"
	body, _, err := s.request(api, "", "application/vnd.github+json")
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
	parts, err := parseGitHubURL(rawURL)
	if err != nil {
		return nil, errors.New("动态目录 URL 必须是 HTTPS github.com/tree 链接")
	}
	if len(parts) < 4 || parts[2] != "tree" {
		return nil, errors.New("动态目录 URL 格式应为 /owner/repo/tree/branch/path")
	}
	owner, repo, branch := parts[0], parts[1], parts[3]
	dir := strings.Join(parts[4:], "/")
	cacheKey := owner + "/" + repo + "/" + branch
	all, ok := s.trees[cacheKey]
	if !ok {
		api := "https://api.github.com/repos/" + owner + "/" + repo + "/git/trees/" + url.PathEscape(branch) + "?recursive=1"
		body, _, err := s.request(api, "", "application/vnd.github+json")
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
	parts, err := parseGitHubURL(dirURL)
	if err != nil {
		return "", err
	}
	if len(parts) < 4 {
		return "", errors.New("动态目录 URL 无法解析")
	}
	return "https://raw.githubusercontent.com/" + parts[0] + "/" + parts[1] + "/" + parts[3] + "/" + strings.TrimPrefix(remotePath, "/"), nil
}

// syncFile 下载资源、格式化 JavaScript，并分别写入原始目录和处理目录。
func (s *syncer) syncFile(src source, groupID int, remoteURL, name string) bool {
	if name == "" || name == "." || name == ".." || path.IsAbs(name) || path.Clean(name) != name || strings.HasPrefix(name, "../") || strings.Contains(name, "\\") {
		s.addFailure(src, name, fileType(name), "本地相对路径无效")
		return false
	}
	// 先验证输出路径，再下载资源；下载失败只记录当前文件并返回失败状态。
	body, status, err := s.request(remoteURL, src.UA, "")
	if err != nil {
		httpCode := strconv.Itoa(status)
		if status == 0 {
			httpCode = "-"
		}
		s.mu.Lock()
		s.results = append(s.results, result{Source: src.Name, Target: src.Target, Name: name, Type: fileType(name), Status: "下载失败", HTTP: httpCode, Error: err.Error(), Format: "不适用"})
		s.mu.Unlock()
		fmt.Printf("::warning title=下载失败::%s/%s | %s | %v\n", src.Name, name, httpCode, err)
		return false
	}

	// JavaScript 空响应视为上游异常，不能用空文件覆盖现有资源。
	formatStatus := "不适用"
	if strings.HasSuffix(strings.ToLower(name), ".js") && len(bytes.TrimSpace(body)) == 0 {
		s.mu.Lock()
		s.results = append(s.results, result{Source: src.Name, Target: src.Target, Name: name, Type: fileType(name), Status: "上游空文件", HTTP: strconv.Itoa(status), Error: "上游返回空内容，保留本地文件", Format: "上游空文件"})
		s.mu.Unlock()
		fmt.Printf("::warning title=上游空文件::%s | 保留本地文件\n", name)
		return false
	}

	// 原始目录保存上游字节；处理目录仅对 JavaScript 应用格式化结果。
	parsedBody := body
	formatError := "-"
	if strings.HasSuffix(strings.ToLower(name), ".js") {
		s.formatSem <- struct{}{}
		formatted, err := formatJS(body)
		<-s.formatSem
		if err == nil && len(bytes.TrimSpace(formatted)) == 0 {
			err = errors.New("格式化结果为空")
		}
		if err != nil {
			// 仅跳过当前文件的格式化，仍同步原始内容，不影响后续任务。
			formatStatus = "失败"
			formatError = err.Error()
			fmt.Printf("::warning title=格式化失败::%s | %v | 保留原始下载内容\n", name, err)
		} else {
			parsedBody = formatted
			formatStatus = "成功"
		}
	}

	// 先写入未经格式化的原始内容，确保格式化失败时仍可保留上游原文。
	rawTarget := filepath.Join(src.Target, filepath.FromSlash(name))
	rawStatus, rawDiff, err := syncOne(rawTarget, body)
	if err != nil {
		s.mu.Lock()
		s.results = append(s.results, result{Source: src.Name, Target: src.Target, Name: name, Type: fileType(name), Status: "写入失败", RawStatus: "写入失败", HTTP: strconv.Itoa(status), Error: "保存原始文件失败: " + err.Error(), Format: "不适用"})
		s.mu.Unlock()
		fmt.Printf("::error title=写入失败::%s/%s 原始文件 | %v\n", src.Name, name, err)
		return false
	}
	if rawStatus != "无变化" {
		s.mu.Lock()
		s.changes = append(s.changes, change{Source: src.Name, Key: src.Key, Group: groupID, Name: name, Path: filepath.ToSlash(rawTarget), Status: rawStatus})
		s.mu.Unlock()
	}

	// 原始文件成功后再写处理目录；两个目录分别记录状态和差异。
	parsedDir := parsedDirOf(src.Target)
	parsedTarget := filepath.Join(parsedDir, filepath.FromSlash(name))
	parsedStatus, parsedDiff, err := syncOne(parsedTarget, parsedBody)
	if err != nil {
		s.mu.Lock()
		s.results = append(s.results, result{Source: src.Name, Target: src.Target, Name: name, Type: fileType(name), Status: "写入失败", RawStatus: rawStatus, RawDiff: rawDiff, HTTP: strconv.Itoa(status), Error: "保存处理文件失败: " + err.Error(), Format: formatStatus})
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
	s.results = append(s.results, result{Source: src.Name, Target: src.Target, Name: name, Type: fileType(name), Status: parsedStatus, RawStatus: rawStatus, RawDiff: rawDiff, Diff: parsedDiff, HTTP: strconv.Itoa(status), Error: formatError, Format: formatStatus})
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
	exists := err == nil
	if exists && bytes.Equal(old, body) {
		return "无变化", "", nil
	}
	status := "新增成功"
	if exists {
		status = "更新成功"
	}
	var diff string
	if exists {
		diff = makeDiff(old, body)
	}
	if err := atomicWrite(file, body); err != nil {
		return "写入失败", "", err
	}
	return status, diff, nil
}

// removeOldVersions 删除同一前缀下不再使用的旧版本文件。
func (s *syncer) removeOldVersions(src source, groupID int, prefix, current string) {
	parsedRoot := parsedDirOf(src.Target)
	dir := path.Dir(current)
	base := path.Base(current)
	rawDir := filepath.Join(src.Target, filepath.FromSlash(dir))
	parsedDir := filepath.Join(parsedRoot, filepath.FromSlash(dir))
	// 合并原始目录与处理目录中的文件名，确保旧版本在两个目录中都能被清理。
	names := map[string]bool{}
	for _, folder := range []string{rawDir, parsedDir} {
		entries, err := os.ReadDir(folder)
		if err != nil && !os.IsNotExist(err) {
			s.addWriteFailure(src, current, "脚本", "读取版本目录失败: "+err.Error())
			return
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				names[entry.Name()] = true
			}
		}
	}

	// 排序后逐个匹配版本前缀，保留当前版本并删除同前缀旧文件。
	ordered := make([]string, 0, len(names))
	for name := range names {
		ordered = append(ordered, name)
	}
	sort.Strings(ordered)

	// 只有匹配当前 prefix 的旧版本才会删除，其他文件保持不变。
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
			s.addWriteFailure(src, relativeName, "脚本", "删除原始旧版本失败: "+rawErr.Error())
		}
		if parsedErr != nil {
			s.addWriteFailure(src, relativeName, "脚本", "删除处理旧版本失败: "+parsedErr.Error())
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
			s.results = append(s.results, result{Source: src.Name, Target: src.Target, Name: relativeName, Type: "脚本", Status: parsedStatus, RawStatus: rawStatus, RawDiff: rawDiff, Diff: parsedDiff, HTTP: "-", Error: "-", Format: "不适用"})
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
	diff := makeDiff(old, nil)
	if err := os.Remove(file); err != nil {
		return false, "", err
	}
	return true, diff, nil
}

// addWriteFailure 记录文件写入失败结果并输出警告。
func (s *syncer) addWriteFailure(src source, name, kind, message string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.results = append(s.results, result{Source: src.Name, Target: src.Target, Name: name, Type: kind, Status: "写入失败", HTTP: "-", Error: message, Format: "不适用"})
	fmt.Printf("::error title=写入失败::%s/%s | %s\n", src.Name, name, message)
}

// addFailure 记录资源同步失败结果并输出警告。
func (s *syncer) addFailure(src source, name, kind, message string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.results = append(s.results, result{Source: src.Name, Target: src.Target, Name: name, Type: kind, Status: "下载失败", HTTP: "-", Error: message, Format: "不适用"})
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

// formatJS 使用 js-beautify 格式化 JavaScript。
func formatJS(body []byte) ([]byte, error) {
	beautifier, err := exec.LookPath("js-beautify")
	if err != nil {
		return nil, fmt.Errorf("找不到 js-beautify: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	// 使用无特权用户运行格式化器，限制第三方 JavaScript 在格式化阶段可获得的权限。
	cmd := exec.CommandContext(ctx, "sudo", "-u", "nobody", "--", "env", "PATH="+os.Getenv("PATH"), "HOME=/tmp", beautifier, "--file", "-", "--indent-size", "2", "--wrap-line-length", "80", "--end-with-newline")
	cmd.Dir = os.TempDir()
	cmd.Stdin = bytes.NewReader(body)
	var out, stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		message := strings.TrimSpace(stderr.String())
		if len(message) > 300 {
			message = message[:300]
		}
		return nil, fmt.Errorf("%v %s", err, message)
	}
	return out.Bytes(), nil
}

// atomicWrite 通过临时文件安全写入目标文件。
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
	return os.Rename(tmp.Name(), file)
}

// makeDiff 生成旧内容与新内容之间的差异文件。
func makeDiff(old, current []byte) string {
	oldFile, err := os.CreateTemp("", "sync-old-*.tmp")
	if err != nil {
		return ""
	}
	defer func() {
		oldFile.Close()
		os.Remove(oldFile.Name())
	}()
	if _, err := oldFile.Write(old); err != nil {
		return ""
	}
	if err := oldFile.Close(); err != nil {
		return ""
	}

	newFile, err := os.CreateTemp("", "sync-new-*.tmp")
	if err != nil {
		return ""
	}
	defer func() {
		newFile.Close()
		os.Remove(newFile.Name())
	}()
	if _, err := newFile.Write(current); err != nil {
		return ""
	}
	if err := newFile.Close(); err != nil {
		return ""
	}

	cmd := exec.Command("diff", "-U3", "--label", "旧版", "--label", "新版", oldFile.Name(), newFile.Name())
	out, err := cmd.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) || exitErr.ExitCode() != 1 {
			return ""
		}
	}
	if len(out) == 0 {
		return ""
	}

	diffFile, err := os.CreateTemp("", "sync-diff-*.patch")
	if err != nil {
		return ""
	}
	if _, err := diffFile.Write(out); err != nil {
		diffFile.Close()
		os.Remove(diffFile.Name())
		return ""
	}
	if err := diffFile.Close(); err != nil {
		os.Remove(diffFile.Name())
		return ""
	}
	return diffFile.Name()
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
		if !c.Parsed {
			continue
		}
		diff := c.Diff
		if diff == "" {
			diff = "-"
		}
		fields := []string{c.Key, c.Source, c.Status, c.Name, diff, c.Path}
		for _, field := range fields {
			if field == "" || strings.ContainsAny(field, "\t\r\n") {
				return fmt.Errorf("更新记录包含空字段或非法分隔符")
			}
		}
		fmt.Fprintf(&b, "%s\t%s\t%s\t%s\t%s\t%s\n", fields[0], fields[1], fields[2], fields[3], fields[4], fields[5])
	}
	return os.WriteFile(file, []byte(b.String()), 0600)
}

// writeReport 汇总同步结果并生成 Markdown 报告。
func writeReport(results []result) error {
	var b strings.Builder
	beijing := time.FixedZone("UTC+8", 8*60*60)
	fmt.Fprintf(&b, "生成时间：%s（北京时间 UTC+8）\n\n", time.Now().In(beijing).Format("2006-01-02 15:04:05"))
	total, plugins, scripts, other := 0, 0, 0, 0
	added, updated, deleted, unchanged, failed, writeFailed, formatFailed, empty := 0, 0, 0, 0, 0, 0, 0, 0
	dirs := make([]string, 0)
	seen := map[string]bool{}
	// 汇总资源类型、文件变更状态和异常类型，避免同一结果重复计数。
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
		switch classifyResult(r) {
		case "下载失败":
			failed++
		case "写入失败":
			writeFailed++
		case "删除成功":
			deleted++
		case "新增成功":
			added++
		case "更新成功":
			updated++
		case "无变化":
			unchanged++
		}
		switch r.Format {
		case "失败":
			formatFailed++
		case "上游空文件":
			empty++
		}
	}
	sort.Strings(dirs)

	fmt.Fprintf(&b, "## 统计\n\n目录 %d · 资源 %d · 插件 %d · 脚本 %d · 其他 %d\n", len(dirs), total, plugins, scripts, other)
	fmt.Fprintf(&b, "新增 %d · 更新 %d · 删除 %d · 无变化 %d\n", added, updated, deleted, unchanged)
	fmt.Fprintf(&b, "下载失败 %d · 写入失败 %d · 格式化失败 %d · 上游空文件 %d\n\n", failed, writeFailed, formatFailed, empty)

	b.WriteString("## 异常\n\n")
	// 仅在存在异常时展开异常明细；正常同步结果保持报告简洁。
	if failed+writeFailed+formatFailed+empty == 0 {
		b.WriteString("无\n")
	} else {
		if failed > 0 {
			b.WriteString("### 下载失败\n\n")
			for _, r := range results {
				if r.Status == "下载失败" {
					fmt.Fprintf(&b, "- %s/%s · HTTP %s · %s\n", r.Target, r.Name, r.HTTP, r.Error)
				}
			}
			b.WriteString("\n")
		}
		if writeFailed > 0 {
			b.WriteString("### 写入失败\n\n")
			for _, r := range results {
				if r.Status == "写入失败" {
					fmt.Fprintf(&b, "- %s/%s · %s\n", r.Target, r.Name, r.Error)
				}
			}
			b.WriteString("\n")
		}
		if empty > 0 {
			b.WriteString("### 上游空文件\n\n")
			for _, r := range results {
				if r.Format == "上游空文件" {
					fmt.Fprintf(&b, "- %s/%s · HTTP %s · 上游返回空内容\n", r.Target, r.Name, r.HTTP)
				}
			}
			b.WriteString("\n")
		}
		if formatFailed > 0 {
			b.WriteString("### 格式化失败\n\n")
			for _, r := range results {
				if r.Format == "失败" {
					fmt.Fprintf(&b, "- %s/%s · 处理目录保留原始下载内容 · %s\n", r.Target, r.Name, strings.ReplaceAll(r.Error, "\n", " "))
				}
			}
		}
	}

	b.WriteString("\n## 更新\n\n")
	// 分别列出原始文件与处理文件的新增、更新和删除记录。
	hasUpdate := false
	for _, dir := range dirs {
		parsedDir := parsedDirOf(dir)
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
	report := []byte(b.String())
	// 若报告正文未变，仅更新时间变化时复用旧正文，减少无意义的 diff。
	if old, err := os.ReadFile("res/scripts/report.md"); err == nil {
		oldParts := strings.SplitN(string(old), "\n\n", 2)
		newParts := strings.SplitN(string(report), "\n\n", 2)
		if len(oldParts) == 2 && len(newParts) == 2 && oldParts[1] == newParts[1] {
			report = []byte(oldParts[0] + "\n\n" + newParts[1])
		}
	}
	return atomicWrite("res/scripts/report.md", report)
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
	maxRun, currentRun := 0, 0
	for _, char := range diff {
		if char == '`' {
			currentRun++
			if currentRun > maxRun {
				maxRun = currentRun
			}
		} else {
			currentRun = 0
		}
	}
	fenceLength := maxRun + 1
	if fenceLength < 3 {
		fenceLength = 3
	}
	fence := strings.Repeat("`", fenceLength)
	b.WriteString("<details>\n<summary>展开差异</summary>\n\n" + fence + "diff\n")
	b.Write(diff)
	b.WriteString("\n" + fence + "\n</details>\n")
}
// classifyResult 统一识别单个资源的最终状态，供报告和终端统计共用。
func classifyResult(r result) string {
	switch {
	case r.Status == "下载失败":
		return "下载失败"
	case r.Status == "写入失败":
		return "写入失败"
	case r.RawStatus == "删除成功" || r.Status == "删除成功":
		return "删除成功"
	case r.RawStatus == "新增成功" || r.Status == "新增成功":
		return "新增成功"
	case r.RawStatus == "更新成功" || r.Status == "更新成功":
		return "更新成功"
	case r.Format == "上游空文件":
		return "上游空文件"
	default:
		return "无变化"
	}
}

// printSummary 在终端输出本次同步的统计结果。
func printSummary(results []result) {
	added, updated, deleted, unchanged, failed, writeFailed, empty := 0, 0, 0, 0, 0, 0, 0
	for _, r := range results {
		switch classifyResult(r) {
		case "下载失败":
			failed++
		case "写入失败":
			writeFailed++
		case "删除成功":
			deleted++
		case "新增成功":
			added++
		case "更新成功":
			updated++
		case "上游空文件":
			empty++
		case "无变化":
			unchanged++
		}
	}
	fmt.Println("========== Resource Sync ==========")
	fmt.Printf("资源：%d | 新增：%d | 更新：%d | 删除：%d | 无变化：%d | 下载失败：%d | 写入失败：%d | 上游空文件：%d\n",
		len(results), added, updated, deleted, unchanged, failed, writeFailed, empty)
	fmt.Println("报告：res/scripts/report.md")
	fmt.Println("=====================================")
}
