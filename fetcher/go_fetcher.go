package fetcher

import (
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"
)

// GoVersionFetcher Go版本抓取器
type GoVersionFetcher struct {
	httpClient HTTPClient
}

// NewGoVersionFetcher 创建Go版本抓取器
func NewGoVersionFetcher(httpClient HTTPClient) *GoVersionFetcher {
	if httpClient == nil {
		httpClient = NewDefaultHTTPClient()
	}
	return &GoVersionFetcher{
		httpClient: httpClient,
	}
}

// SetHTTPClient 设置HTTP客户端
func (g *GoVersionFetcher) SetHTTPClient(httpClient HTTPClient) {
	g.httpClient = httpClient
}

// GetToolName 获取工具名称
func (g *GoVersionFetcher) GetToolName() string {
	return "go"
}

// FetchVersions 从go.dev/dl页面抓取Go版本列表
func (g *GoVersionFetcher) FetchVersions() ([]string, error) {
	// 请求go.dev/dl页面
	resp, err := g.httpClient.Get("https://go.dev/dl/")
	if err != nil {
		return nil, fmt.Errorf("请求go.dev/dl页面失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP请求失败，状态码: %d", resp.StatusCode)
	}

	// 读取页面内容
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取页面内容失败: %v", err)
	}

	// 解析HTML页面，提取版本信息
	versions, err := g.parseVersionsFromHTML(string(body))
	if err != nil {
		return nil, fmt.Errorf("解析版本信息失败: %v", err)
	}

	return versions, nil
}

// parseVersionsFromHTML 从HTML内容中解析版本信息
func (g *GoVersionFetcher) parseVersionsFromHTML(html string) ([]string, error) {
	// 使用正则表达式匹配版本号
	// 匹配类似 "go1.21.5" 或 "go1.20.12" 的版本号
	versionRegex := regexp.MustCompile(`go(\d+\.\d+(?:\.\d+)?)`)
	matches := versionRegex.FindAllStringSubmatch(html, -1)

	if len(matches) == 0 {
		return nil, fmt.Errorf("未找到任何版本信息")
	}

	// 提取版本号并去重
	versionSet := make(map[string]bool)
	for _, match := range matches {
		if len(match) > 1 {
			version := match[1] // 获取捕获组中的版本号
			// 过滤掉预发布版本（包含rc、beta等）
			if !strings.Contains(strings.ToLower(version), "rc") &&
				!strings.Contains(strings.ToLower(version), "beta") &&
				!strings.Contains(strings.ToLower(version), "alpha") {
				versionSet[version] = true
			}
		}
	}

	// 转换为切片
	versions := make([]string, 0, len(versionSet))
	for version := range versionSet {
		versions = append(versions, version)
	}

	// 按版本号排序（降序，最新版本在前）
	sort.Slice(versions, func(i, j int) bool {
		return g.compareVersions(versions[i], versions[j]) > 0
	})

	return versions, nil
}

// compareVersions 比较两个版本号的大小
// 返回值: 1表示v1>v2, -1表示v1<v2, 0表示v1==v2
func (g *GoVersionFetcher) compareVersions(v1, v2 string) int {
	// 分割版本号
	parts1 := strings.Split(v1, ".")
	parts2 := strings.Split(v2, ".")

	// 确保两个版本号有相同的段数
	maxLen := len(parts1)
	if len(parts2) > maxLen {
		maxLen = len(parts2)
	}

	// 补齐较短的版本号
	for len(parts1) < maxLen {
		parts1 = append(parts1, "0")
	}
	for len(parts2) < maxLen {
		parts2 = append(parts2, "0")
	}

	// 逐段比较
	for i := 0; i < maxLen; i++ {
		// 简单的字符串比较（对于数字版本号足够）
		if parts1[i] > parts2[i] {
			return 1
		} else if parts1[i] < parts2[i] {
			return -1
		}
	}

	return 0
}

// init 初始化时注册Go版本抓取器
func init() {
	GoFetcher := NewGoVersionFetcher(nil)
	GlobalRegistry.Register("go", GoFetcher)
}