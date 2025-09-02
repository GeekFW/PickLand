package fetcher

import (
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// VersionFetcher 版本抓取器接口
type VersionFetcher interface {
	// FetchVersions 获取版本列表
	FetchVersions() ([]string, error)
	// GetToolName 获取工具名称
	GetToolName() string
	// SetHTTPClient 设置HTTP客户端
	SetHTTPClient(client HTTPClient)
}

// ProxyConfig 代理配置
type ProxyConfig struct {
	Enabled  bool   `json:"enabled"`  // 是否启用代理
	Host     string `json:"host"`     // 代理主机
	Port     string `json:"port"`     // 代理端口
	Username string `json:"username"` // 代理用户名
	Password string `json:"password"` // 代理密码
}

// HTTPClient HTTP客户端接口，便于测试
type HTTPClient interface {
	Get(url string) (*http.Response, error)
}

// DefaultHTTPClient 默认HTTP客户端实现
type DefaultHTTPClient struct {
	client *http.Client
}

// NewDefaultHTTPClient 创建默认HTTP客户端
func NewDefaultHTTPClient() *DefaultHTTPClient {
	return &DefaultHTTPClient{
		client: &http.Client{
			// 版本获取请求通常较快，保持20秒超时
			Timeout: 20 * time.Second,
		},
	}
}

// NewDefaultHTTPClientWithProxy 创建带代理的HTTP客户端
func NewDefaultHTTPClientWithProxy(proxyConfig *ProxyConfig) *DefaultHTTPClient {
	transport := &http.Transport{}
	
	if proxyConfig != nil && proxyConfig.Enabled && proxyConfig.Host != "" && proxyConfig.Port != "" {
		proxyURL := &url.URL{
			Scheme: "http",
			Host:   proxyConfig.Host + ":" + proxyConfig.Port,
		}
		
		if proxyConfig.Username != "" && proxyConfig.Password != "" {
			proxyURL.User = url.UserPassword(proxyConfig.Username, proxyConfig.Password)
		}
		
		transport.Proxy = http.ProxyURL(proxyURL)
	}
	
	return &DefaultHTTPClient{
		client: &http.Client{
			Transport: transport,
			// 版本获取请求通常较快，保持20秒超时
			Timeout:   20 * time.Second,
		},
	}
}

// Get 发送GET请求
func (c *DefaultHTTPClient) Get(url string) (*http.Response, error) {
	return c.client.Get(url)
}

// FetcherRegistry 抓取器注册表
type FetcherRegistry struct {
	fetchers map[string]VersionFetcher
}

// NewFetcherRegistry 创建新的抓取器注册表
func NewFetcherRegistry() *FetcherRegistry {
	return &FetcherRegistry{
		fetchers: make(map[string]VersionFetcher),
	}
}

// Register 注册版本抓取器
func (r *FetcherRegistry) Register(toolName string, fetcher VersionFetcher) {
	r.fetchers[toolName] = fetcher
}

// GetFetcher 获取指定工具的版本抓取器
func (r *FetcherRegistry) GetFetcher(toolName string) (VersionFetcher, error) {
	fetcher, exists := r.fetchers[toolName]
	if !exists {
		return nil, fmt.Errorf("未找到工具 %s 的版本抓取器", toolName)
	}
	return fetcher, nil
}

// GetAllToolNames 获取所有已注册工具名称
func (r *FetcherRegistry) GetAllToolNames() []string {
	names := make([]string, 0, len(r.fetchers))
	for name := range r.fetchers {
		names = append(names, name)
	}
	return names
}

// 全局抓取器注册表实例
var GlobalRegistry = NewFetcherRegistry()