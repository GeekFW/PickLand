package downloader

import (
	"context"
	"fmt"
	"net/http"
	"path/filepath"
	"runtime"
	"strings"
)

// GitDownloader Git下载适配器
type GitDownloader struct {
	BaseDir string // 基础目录
}

// NewGitDownloader 创建新的Git下载器
func NewGitDownloader(baseDir string) *GitDownloader {
	return &GitDownloader{
		BaseDir: baseDir,
	}
}

// Supports 检查是否支持指定工具
func (g *GitDownloader) Supports(tool string) bool {
	return strings.ToLower(tool) == "git"
}

// GetDownloadURL 获取下载链接，下载MinGit压缩包版本
func (g *GitDownloader) GetDownloadURL(version, architecture string) (string, error) {
	if runtime.GOOS != "windows" {
		return "", fmt.Errorf("Git downloader currently only supports Windows")
	}
	
	// 根据架构选择合适的MinGit下载URL格式
	var urlTemplate string
	switch architecture {
	case "amd64":
		urlTemplate = "https://github.com/git-for-windows/git/releases/download/v%s.windows.1/MinGit-%s-64-bit.zip"
	case "386":
		urlTemplate = "https://github.com/git-for-windows/git/releases/download/v%s.windows.1/MinGit-%s-32-bit.zip"
	default:
		return "", fmt.Errorf("unsupported architecture: %s", architecture)
	}
	
	return fmt.Sprintf(urlTemplate, version, version), nil
}

// GetDownloadURLWithMirror 使用指定镜像获取Git版本的下载链接
func (g *GitDownloader) GetDownloadURLWithMirror(version, architecture, mirror string) (string, error) {
	// Git下载器暂不支持镜像，直接使用默认URL
	return g.GetDownloadURL(version, architecture)
}

// Download 下载并安装Git版本
func (g *GitDownloader) Download(version, arch string, callback ProgressCallback) error {
	return g.DownloadWithClient(version, arch, callback, nil)
}

// DownloadWithClient 使用指定HTTP客户端下载并安装Git版本
func (g *GitDownloader) DownloadWithClient(version, arch string, callback ProgressCallback, httpClient *http.Client) error {
	return g.DownloadWithClientAndContext(context.Background(), version, arch, callback, httpClient)
}

// DownloadWithMirror 使用指定镜像下载Git版本
func (g *GitDownloader) DownloadWithMirror(version, arch, mirror string, callback ProgressCallback) error {
	return g.DownloadWithMirrorAndContext(context.Background(), version, arch, mirror, callback, nil)
}

// DownloadWithMirrorAndContext 使用指定镜像、HTTP客户端和context下载Git版本
func (g *GitDownloader) DownloadWithMirrorAndContext(ctx context.Context, version, arch, mirror string, callback ProgressCallback, httpClient *http.Client) error {
	// Git下载器暂不支持镜像，直接使用默认下载方法
	return g.DownloadWithClientAndContext(ctx, version, arch, callback, httpClient)
}

// DownloadWithClientAndContext 使用指定HTTP客户端和context下载并安装Git版本
func (g *GitDownloader) DownloadWithClientAndContext(ctx context.Context, version, arch string, callback ProgressCallback, httpClient *http.Client) error {
	// 获取下载URL
	downloadURL, err := g.GetDownloadURL(version, arch)
	if err != nil {
		return fmt.Errorf("获取下载链接失败: %w", err)
	}

	// 确保目标目录存在
	targetDir := filepath.Join(g.BaseDir, "git", version)
	if err := EnsureDir(targetDir); err != nil {
		return fmt.Errorf("创建目录失败: %w", err)
	}
	
	// 获取文件名
	filename := g.buildFilename(version, arch)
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
		return g.PostInstall(targetDir, targetPath)
	}

	// 下载文件
	err = DownloadFileWithProgressAndContext(ctx, downloadURL, targetPath, callback, httpClient)
	if err != nil {
		return fmt.Errorf("下载失败: %w", err)
	}

	// 解压MinGit压缩包
	return g.ExtractArchive(targetPath, targetDir)
}

// ExtractArchive 解压MinGit压缩包
func (g *GitDownloader) ExtractArchive(archivePath, extractPath string) error {
	// 使用Go下载器的ZIP解压逻辑
	goDownloader := NewGoDownloader("")
	return goDownloader.extractZip(archivePath, extractPath)
}

// buildFilename 构建MinGit压缩包文件名
func (g *GitDownloader) buildFilename(version, arch string) string {
	switch arch {
	case "amd64":
		return fmt.Sprintf("MinGit-%s-64-bit.zip", version)
	case "386":
		return fmt.Sprintf("MinGit-%s-32-bit.zip", version)
	default:
		return fmt.Sprintf("MinGit-%s-64-bit.zip", version) // 默认64位
	}
}

// PostInstall 安装后处理（MinGit解压后无需额外处理）
func (g *GitDownloader) PostInstall(installPath, downloadedFile string) error {
	// MinGit解压后即可使用，无需额外安装步骤
	return nil
}

// ValidateInstallation 验证安装
func (g *GitDownloader) ValidateInstallation(installPath string) error {
	// MinGit的可执行文件直接在根目录下
	executablePath := filepath.Join(installPath, "git.exe")
	if !FileExists(executablePath) {
		return fmt.Errorf("Git可执行文件不存在: %s", executablePath)
	}
	return nil
}