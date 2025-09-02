package fetcher

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// GitVersionFetcher Git版本抓取器
type GitVersionFetcher struct {
	client HTTPClient
}

// GitRelease GitHub release结构体
type GitRelease struct {
	TagName string `json:"tag_name"`
	Name    string `json:"name"`
	Draft   bool   `json:"draft"`
	Prerelease bool `json:"prerelease"`
}

// NewGitVersionFetcher 创建新的Git版本抓取器
func NewGitVersionFetcher(client HTTPClient) *GitVersionFetcher {
	return &GitVersionFetcher{
		client: client,
	}
}

// GetToolName 获取工具名称
func (g *GitVersionFetcher) GetToolName() string {
	return "git"
}

// FetchVersions 抓取Git版本列表
func (g *GitVersionFetcher) FetchVersions() ([]string, error) {
	url := "https://api.github.com/repos/git-for-windows/git/releases"
	
	resp, err := g.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch Git releases: %v", err)
	}
	defer resp.Body.Close()

	var releases []GitRelease
	if err := json.NewDecoder(resp.Body).Decode(&releases); err != nil {
		return nil, fmt.Errorf("failed to parse Git releases: %v", err)
	}

	return g.parseVersions(releases), nil
}

// SetHTTPClient 设置HTTP客户端
func (g *GitVersionFetcher) SetHTTPClient(client HTTPClient) {
	g.client = client
}

// parseVersions 解析版本信息
func (g *GitVersionFetcher) parseVersions(releases []GitRelease) []string {
	var versions []string
	versionRegex := regexp.MustCompile(`^v(\d+\.\d+\.\d+)\.windows\.\d+$`)
	
	for _, release := range releases {
		// 跳过草稿和预发布版本
		if release.Draft || release.Prerelease {
			continue
		}
		
		// 提取版本号
		matches := versionRegex.FindStringSubmatch(release.TagName)
		if len(matches) > 1 {
			versions = append(versions, matches[1])
		}
	}
	
	// 去重并排序
	versions = g.removeDuplicates(versions)
	sort.Slice(versions, func(i, j int) bool {
		return g.compareVersions(versions[i], versions[j]) > 0
	})
	
	return versions
}

// removeDuplicates 去除重复版本
func (g *GitVersionFetcher) removeDuplicates(versions []string) []string {
	keys := make(map[string]bool)
	var result []string
	
	for _, version := range versions {
		if !keys[version] {
			keys[version] = true
			result = append(result, version)
		}
	}
	
	return result
}

// compareVersions 比较版本号大小
func (g *GitVersionFetcher) compareVersions(v1, v2 string) int {
	parts1 := strings.Split(v1, ".")
	parts2 := strings.Split(v2, ".")
	
	maxLen := len(parts1)
	if len(parts2) > maxLen {
		maxLen = len(parts2)
	}
	
	for i := 0; i < maxLen; i++ {
		var p1, p2 int
		if i < len(parts1) {
			fmt.Sscanf(parts1[i], "%d", &p1)
		}
		if i < len(parts2) {
			fmt.Sscanf(parts2[i], "%d", &p2)
		}
		
		if p1 != p2 {
			return p1 - p2
		}
	}
	
	return 0
}

// init 初始化时注册Git版本抓取器
func init() {
	gitFetcher := NewGitVersionFetcher(NewDefaultHTTPClient())
	GlobalRegistry.Register("git", gitFetcher)
}