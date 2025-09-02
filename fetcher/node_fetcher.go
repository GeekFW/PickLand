package fetcher

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/Masterminds/semver/v3"
)

// NodeVersionFetcher Node.js版本抓取器
type NodeVersionFetcher struct {
	httpClient HTTPClient
	baseURL    string
}

// NewNodeVersionFetcher 创建Node.js版本抓取器
func NewNodeVersionFetcher(httpClient HTTPClient) *NodeVersionFetcher {
	if httpClient == nil {
		httpClient = NewDefaultHTTPClient()
	}
	return &NodeVersionFetcher{
		httpClient: httpClient,
		baseURL:    "https://nodejs.org/dist/index.json",
	}
}

// GetToolName 获取工具名称
func (n *NodeVersionFetcher) GetToolName() string {
	return "node"
}

// NodeRelease Node.js发布信息
type NodeRelease struct {
	Version string      `json:"version"`
	Date    string      `json:"date"`
	Files   []string    `json:"files"`
	Npm     string      `json:"npm"`
	V8      string      `json:"v8"`
	Uv      string      `json:"uv"`
	Zlib    string      `json:"zlib"`
	Openssl string      `json:"openssl"`
	Modules string      `json:"modules"`
	Lts     interface{} `json:"lts"`
	Security bool       `json:"security"`
}

// FetchVersions 获取Node.js版本列表
func (n *NodeVersionFetcher) FetchVersions() ([]string, error) {
	resp, err := n.httpClient.Get(n.baseURL)
	if err != nil {
		return nil, fmt.Errorf("获取Node.js版本列表失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP请求失败，状态码: %d", resp.StatusCode)
	}

	var nodeReleases []NodeRelease
	if err := json.NewDecoder(resp.Body).Decode(&nodeReleases); err != nil {
		return nil, fmt.Errorf("解析Node.js版本数据失败: %w", err)
	}

	return n.parseVersions(nodeReleases), nil
}

// SetHTTPClient 设置HTTP客户端
func (n *NodeVersionFetcher) SetHTTPClient(client HTTPClient) {
	n.httpClient = client
}

// parseVersions 解析版本信息
func (n *NodeVersionFetcher) parseVersions(releases []NodeRelease) []string {
	var versions []string
	seenVersions := make(map[string]bool)

	for _, release := range releases {
		// 移除版本号前的 'v' 前缀
		versionStr := strings.TrimPrefix(release.Version, "v")
		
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

		// 过滤掉预发布版本
		if v.Prerelease() != "" {
			continue
		}

		versions = append(versions, versionStr)
	}

	// 按版本号排序（降序）
	sort.Slice(versions, func(i, j int) bool {
		v1, _ := semver.NewVersion(versions[i])
		v2, _ := semver.NewVersion(versions[j])
		return v1.GreaterThan(v2)
	})

	return versions
}

// init 初始化时注册Node.js版本抓取器
func init() {
	nodeFetcher := NewNodeVersionFetcher(nil)
	GlobalRegistry.Register("node", nodeFetcher)
}