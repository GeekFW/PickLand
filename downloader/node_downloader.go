package downloader

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
)

// NodeDownloader Node.js下载器
type NodeDownloader struct {
	BaseDir string // 基础安装目录
}

// NewNodeDownloader 创建新的Node.js下载器
func NewNodeDownloader(baseDir string) *NodeDownloader {
	return &NodeDownloader{
		BaseDir: baseDir,
	}
}

// Supports 检查是否支持指定工具
func (nd *NodeDownloader) Supports(tool string) bool {
	toolLower := strings.ToLower(tool)
	return toolLower == "node" || toolLower == "nodejs" || toolLower == "node.js"
}

// GetDownloadURL 获取Node.js版本的下载链接
func (nd *NodeDownloader) GetDownloadURL(version, arch string) (string, error) {
	// 构建下载URL
	baseURL := "https://nodejs.org/dist/"
	filename := nd.buildFilename(version, arch)
	if filename == "" {
		return "", ErrUnsupportedArchitecture
	}
	
	// 确保版本号格式正确
	if !strings.HasPrefix(version, "v") {
		version = "v" + version
	}
	
	return fmt.Sprintf("%s%s/%s", baseURL, version, filename), nil
}

// buildFilename 构建Node.js版本的文件名
func (nd *NodeDownloader) buildFilename(version, architecture string) string {
	// 确保版本号格式正确
	if !strings.HasPrefix(version, "v") {
		version = "v" + version
	}
	
	// 获取操作系统
	os := runtime.GOOS
	arch := nd.normalizeArchitecture(architecture)
	if arch == "" {
		return ""
	}
	
	// 根据操作系统构建文件名
	switch os {
	case "windows":
		return fmt.Sprintf("node-%s-win-%s.zip", version, arch)
	case "darwin":
		return fmt.Sprintf("node-%s-darwin-%s.tar.gz", version, arch)
	case "linux":
		return fmt.Sprintf("node-%s-linux-%s.tar.xz", version, arch)
	default:
		return ""
	}
}

// normalizeArchitecture 标准化架构名称
func (nd *NodeDownloader) normalizeArchitecture(arch string) string {
	switch strings.ToLower(arch) {
	case "amd64", "x64", "x86_64":
		return "x64"
	case "386", "x86", "i386":
		return "x86"
	case "arm64", "aarch64":
		return "arm64"
	case "arm":
		return "armv7l"
	default:
		return ""
	}
}

// Download 下载并安装Node.js版本
func (nd *NodeDownloader) Download(version, arch string, callback ProgressCallback) error {
	// 获取下载URL
	downloadURL, err := nd.GetDownloadURL(version, arch)
	if err != nil {
		return fmt.Errorf("获取下载链接失败: %w", err)
	}

	// 确保目标目录存在
	targetDir := filepath.Join(nd.BaseDir, "node", version)
	if err := EnsureDir(targetDir); err != nil {
		return fmt.Errorf("创建目录失败: %w", err)
	}
	
	// 获取文件名
	filename := nd.buildFilename(version, nd.normalizeArchitecture(arch))
	targetPath := filepath.Join(targetDir, filename)

	// 检查文件是否已存在
	if FileExists(targetPath) {
		if callback != nil {
			callback(DownloadProgress{
				Downloaded: 100,
				Total:      100,
				Percent:    100,
				Speed:      "0 B/s",
				Filename:   filename,
			})
		}
		return nil
	}

	// 下载文件
	err = DownloadFileWithProgress(downloadURL, targetPath, callback)
	if err != nil {
		return fmt.Errorf("下载失败: %w", err)
	}

	// 解压文件（如果需要）
	if strings.HasSuffix(filename, ".zip") || strings.HasSuffix(filename, ".tar.gz") || strings.HasSuffix(filename, ".tar.xz") {
		err = nd.ExtractArchive(targetPath, targetDir)
		if err != nil {
			return fmt.Errorf("解压失败: %w", err)
		}
	}

	return nil
}

// ExtractArchive 解压Node.js安装包
func (nd *NodeDownloader) ExtractArchive(archivePath, targetDir string) error {
	// 确保提取目录存在
	if err := EnsureDir(targetDir); err != nil {
		return fmt.Errorf("创建提取目录失败: %w", err)
	}
	
	// 根据文件扩展名选择解压方法
	if strings.HasSuffix(archivePath, ".zip") {
		return nd.extractZip(archivePath, targetDir)
	} else if strings.HasSuffix(archivePath, ".tar.gz") || strings.HasSuffix(archivePath, ".tar.xz") {
		return nd.extractTar(archivePath, targetDir)
	}
	
	return ErrUnsupportedArchive
}

// extractZip 解压ZIP文件 (Windows)
func (nd *NodeDownloader) extractZip(zipPath, targetDir string) error {
	// 使用Go下载器的ZIP解压逻辑
	goDownloader := NewGoDownloader("")
	return goDownloader.extractZip(zipPath, targetDir)
}

// extractTar 解压tar文件 (Linux/macOS)
func (nd *NodeDownloader) extractTar(tarPath, targetDir string) error {
	// 这里可以实现tar解压逻辑
	// 由于当前主要针对Windows，暂时返回错误
	return fmt.Errorf("tar解压暂未实现")
}