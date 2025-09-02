package downloader

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

// 错误定义
var (
	ErrUnsupportedTool         = errors.New("不支持的工具")
	ErrUnsupportedArchitecture = errors.New("不支持的架构")
	ErrUnsupportedArchive      = errors.New("不支持的压缩格式")
)

// DownloadProgress 下载进度信息
type DownloadProgress struct {
	Downloaded int64   `json:"downloaded"` // 已下载字节数
	Total      int64   `json:"total"`      // 总字节数
	Percent    float64 `json:"percent"`    // 下载百分比
	Speed      string  `json:"speed"`      // 下载速度
	Filename   string  `json:"filename"`   // 文件名
}

// ProgressCallback 进度回调函数类型
type ProgressCallback func(progress DownloadProgress)

// ProxyConfig 代理配置
type ProxyConfig struct {
	Enabled  bool   `json:"enabled"`  // 是否启用代理
	Host     string `json:"host"`     // 代理主机
	Port     string `json:"port"`     // 代理端口
	Username string `json:"username"` // 代理用户名
	Password string `json:"password"` // 代理密码
}

// Downloader 下载器接口
type Downloader interface {
	// Supports 检查是否支持指定的工具
	Supports(tool string) bool
	
	// GetDownloadURL 获取下载URL
	GetDownloadURL(version, arch string) (string, error)
	
	// GetDownloadURLWithMirror 使用指定镜像获取下载URL
	GetDownloadURLWithMirror(version, arch, mirror string) (string, error)
	
	// Download 下载指定版本的工具
	Download(version, arch string, callback ProgressCallback) error
	
	// DownloadWithMirror 使用指定镜像下载
	DownloadWithMirror(version, arch, mirror string, callback ProgressCallback) error
	
	// DownloadWithClient 使用指定的HTTP客户端下载
	DownloadWithClient(version, arch string, callback ProgressCallback, httpClient *http.Client) error
	
	// DownloadWithClientAndContext 使用指定的HTTP客户端和context下载
	DownloadWithClientAndContext(ctx context.Context, version, arch string, callback ProgressCallback, httpClient *http.Client) error
	
	// DownloadWithMirrorAndContext 使用指定镜像、HTTP客户端和context下载
	DownloadWithMirrorAndContext(ctx context.Context, version, arch, mirror string, callback ProgressCallback, httpClient *http.Client) error
	
	// ExtractArchive 解压缩文件
	ExtractArchive(archivePath, targetDir string) error
}

// DownloaderManager 下载器管理器
type DownloaderManager struct {
	downloaders []Downloader
	proxyConfig *ProxyConfig
	httpClient  *http.Client
}

// NewDownloaderManager 创建新的下载器管理器
func NewDownloaderManager() *DownloaderManager {
	return &DownloaderManager{
		downloaders: make([]Downloader, 0),
		proxyConfig: &ProxyConfig{},
		httpClient:  createHTTPClient(nil),
	}
}

// createHTTPClient 创建HTTP客户端
func createHTTPClient(proxyConfig *ProxyConfig) *http.Client {
	// 创建自定义Dialer，设置连接超时
	dialer := &net.Dialer{
		Timeout: 30 * time.Second, // 连接超时
	}
	
	transport := &http.Transport{
		// 只设置连接和握手超时，不设置整体请求超时
		DialContext:           dialer.DialContext,
		TLSHandshakeTimeout:   10 * time.Second, // TLS握手超时
		ResponseHeaderTimeout: 30 * time.Second, // 响应头超时
		// 不设置IdleConnTimeout，允许长时间下载
	}
	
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
	
	return &http.Client{
		Transport: transport,
		// 不设置全局Timeout，避免下载大文件时超时
	}
}

// SetProxyConfig 设置代理配置
func (dm *DownloaderManager) SetProxyConfig(config *ProxyConfig) {
	dm.proxyConfig = config
	dm.httpClient = createHTTPClient(config)
}

// GetHTTPClient 获取HTTP客户端
func (dm *DownloaderManager) GetHTTPClient() *http.Client {
	return dm.httpClient
}

// RegisterDownloader 注册下载器
func (dm *DownloaderManager) RegisterDownloader(downloader Downloader) {
	dm.downloaders = append(dm.downloaders, downloader)
}

// GetDownloader 获取指定工具的下载器
func (dm *DownloaderManager) GetDownloader(toolName string) Downloader {
	for _, downloader := range dm.downloaders {
		if downloader.Supports(toolName) {
			return downloader
		}
	}
	return nil
}

// Download 使用适当的下载器下载工具
func (dm *DownloaderManager) Download(toolName, version, arch string, progressCallback ProgressCallback) error {
	downloader := dm.GetDownloader(toolName)
	if downloader == nil {
		return ErrUnsupportedTool
	}
	return downloader.DownloadWithClient(version, arch, progressCallback, dm.httpClient)
}

// DownloadWithContext 使用适当的下载器下载工具，支持context取消
func (dm *DownloaderManager) DownloadWithContext(ctx context.Context, toolName, version, arch string, progressCallback ProgressCallback) error {
	downloader := dm.GetDownloader(toolName)
	if downloader == nil {
		return ErrUnsupportedTool
	}
	return downloader.DownloadWithClientAndContext(ctx, version, arch, progressCallback, dm.httpClient)
}

// DownloadWithMirrorAndContext 使用指定镜像下载工具，支持context取消
func (dm *DownloaderManager) DownloadWithMirrorAndContext(ctx context.Context, toolName, version, arch, mirror string, progressCallback ProgressCallback) error {
	downloader := dm.GetDownloader(toolName)
	if downloader == nil {
		return ErrUnsupportedTool
	}
	return downloader.DownloadWithMirrorAndContext(ctx, version, arch, mirror, progressCallback, dm.httpClient)
}

// EnsureDir 确保目录存在
func EnsureDir(dir string) error {
	return os.MkdirAll(dir, 0755)
}

// FileExists 检查文件是否存在
func FileExists(filename string) bool {
	_, err := os.Stat(filename)
	return !os.IsNotExist(err)
}

// DownloadFileWithProgress 带进度的文件下载通用函数
func DownloadFileWithProgress(url, filePath string, progressCallback ProgressCallback, httpClient *http.Client) error {
	return DownloadFileWithProgressAndContext(context.Background(), url, filePath, progressCallback, httpClient)
}

// DownloadFileWithProgressAndContext 带进度和context的文件下载通用函数
func DownloadFileWithProgressAndContext(ctx context.Context, url, filePath string, progressCallback ProgressCallback, httpClient *http.Client) error {
	if httpClient == nil {
		// 使用相同的超时策略：只在连接阶段设置超时
		httpClient = createHTTPClient(nil)
	}
	
	// 创建带context的HTTP请求
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return fmt.Errorf("创建HTTP请求失败: %w", err)
	}
	
	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("HTTP请求失败: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP状态错误: %d", resp.StatusCode)
	}
	
	// 创建目标文件
	out, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("创建文件失败: %w", err)
	}
	defer out.Close()
	
	// 定义清理函数，在发生错误时删除临时文件
	cleanupOnError := func() {
		out.Close()
		os.Remove(filePath)
	}
	
	// 获取文件大小
	totalSize := resp.ContentLength
	var downloaded int64
	
	// 创建进度读取器
	buffer := make([]byte, 32*1024) // 32KB缓冲区
	start := time.Now()
	
	for {
		// 检查context是否已取消
		select {
		case <-ctx.Done():
			cleanupOnError()
			return ctx.Err()
		default:
		}
		
		n, err := resp.Body.Read(buffer)
		if n > 0 {
			_, writeErr := out.Write(buffer[:n])
			if writeErr != nil {
				cleanupOnError()
				return fmt.Errorf("写入文件失败: %w", writeErr)
			}
			
			downloaded += int64(n)
			
			// 计算进度和速度
			if progressCallback != nil && totalSize > 0 {
				percent := float64(downloaded) / float64(totalSize) * 100
				elapsed := time.Since(start).Seconds()
				speed := "0 B/s"
				if elapsed > 0 {
					bytesPerSec := float64(downloaded) / elapsed
					speed = formatBytes(bytesPerSec) + "/s"
				}
				
				progressCallback(DownloadProgress{
					Downloaded: downloaded,
					Total:      totalSize,
					Percent:    percent,
					Speed:      speed,
					Filename:   filepath.Base(filePath),
				})
			}
		}
		
		if err == io.EOF {
			break
		}
		if err != nil {
			cleanupOnError()
			return fmt.Errorf("读取响应失败: %w", err)
		}
	}
	
	return nil
}

// formatBytes 格式化字节数为可读字符串
func formatBytes(bytes float64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%.1f B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", bytes/float64(div), "KMGTPE"[exp])
}