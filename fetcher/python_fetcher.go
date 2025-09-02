package fetcher

import (
	"fmt"
	"regexp"
	"sort"

	"github.com/Masterminds/semver/v3"
)

// PythonVersionFetcher Python版本抓取器
type PythonVersionFetcher struct {
	httpClient HTTPClient
	baseURL    string
}

// NewPythonVersionFetcher 创建Python版本抓取器
func NewPythonVersionFetcher(httpClient HTTPClient) *PythonVersionFetcher {
	if httpClient == nil {
		httpClient = NewDefaultHTTPClient()
	}
	return &PythonVersionFetcher{
		httpClient: httpClient,
		baseURL:    "https://www.python.org/ftp/python/",
	}
}

// GetToolName 获取工具名称
func (p *PythonVersionFetcher) GetToolName() string {
	return "python"
}

// FetchVersions 获取Python版本列表
func (p *PythonVersionFetcher) FetchVersions() ([]string, error) {
	resp, err := p.httpClient.Get(p.baseURL)
	if err != nil {
		return nil, fmt.Errorf("获取Python版本列表失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP请求失败，状态码: %d", resp.StatusCode)
	}

	// 读取响应内容
	body := make([]byte, 0)
	buf := make([]byte, 1024)
	for {
		n, err := resp.Body.Read(buf)
		if n > 0 {
			body = append(body, buf[:n]...)
		}
		if err != nil {
			break
		}
	}

	return p.parseVersionsFromHTML(string(body)), nil
}

// SetHTTPClient 设置HTTP客户端
func (p *PythonVersionFetcher) SetHTTPClient(client HTTPClient) {
	p.httpClient = client
}

// parseVersionsFromHTML 从HTML页面解析版本信息
func (p *PythonVersionFetcher) parseVersionsFromHTML(html string) []string {
	// 匹配版本目录链接，格式如: <a href="3.12.1/">3.12.1/</a>
	versionRegex := regexp.MustCompile(`<a href="([0-9]+\.[0-9]+\.[0-9]+[^/]*)/">`)
	matches := versionRegex.FindAllStringSubmatch(html, -1)

	var versions []string
	seenVersions := make(map[string]bool)

	for _, match := range matches {
		if len(match) < 2 {
			continue
		}

		versionStr := match[1]
		
		// 跳过重复版本
		if seenVersions[versionStr] {
			continue
		}
		seenVersions[versionStr] = true

		// 解析语义化版本
		v, err := semver.NewVersion(versionStr)
		if err != nil {
			continue // 跳过无效版本
		}

		// 过滤掉预发布版本（包含rc、beta、alpha等）
		if v.Prerelease() != "" {
			continue
		}

		// 只保留3.x版本
		if v.Major() >= 3 {
			versions = append(versions, versionStr)
		}
	}

	// 按版本号排序（降序）
	sort.Slice(versions, func(i, j int) bool {
		v1, _ := semver.NewVersion(versions[i])
		v2, _ := semver.NewVersion(versions[j])
		return v1.GreaterThan(v2)
	})

	return versions
}

// init 初始化时注册Python版本抓取器
func init() {
	pythonFetcher := NewPythonVersionFetcher(nil)
	GlobalRegistry.Register("python", pythonFetcher)
}