package downloader

import (
	"errors"
	"os"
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

// Downloader 下载器接口
type Downloader interface {
	// Supports 检查是否支持指定工具
	Supports(tool string) bool
	
	// GetDownloadURL 获取下载链接
	GetDownloadURL(version, arch string) (string, error)
	
	// Download 下载指定版本的工具
	Download(version, arch string, callback ProgressCallback) error
	
	// ExtractArchive 解压下载的文件
	ExtractArchive(archivePath, targetDir string) error
}

// DownloaderManager 下载器管理器
type DownloaderManager struct {
	downloaders []Downloader
}

// NewDownloaderManager 创建新的下载器管理器
func NewDownloaderManager() *DownloaderManager {
	return &DownloaderManager{
		downloaders: make([]Downloader, 0),
	}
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
	return downloader.Download(version, arch, progressCallback)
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
func DownloadFileWithProgress(url, filePath string, progressCallback ProgressCallback) error {
	// 这里实现通用的文件下载逻辑
	// 包括进度跟踪、断点续传等功能
	// 具体实现将在后续添加
	return nil
}