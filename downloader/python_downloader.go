package downloader

import (
	"context"
	"fmt"
	"net/http"
	"path/filepath"
	"runtime"
	"strings"
)

// PythonDownloader Python下载器
type PythonDownloader struct {
	BaseDir string // 基础安装目录
}

// NewPythonDownloader 创建新的Python下载器
func NewPythonDownloader(baseDir string) *PythonDownloader {
	return &PythonDownloader{
		BaseDir: baseDir,
	}
}

// Supports 检查是否支持指定工具
func (pd *PythonDownloader) Supports(tool string) bool {
	toolLower := strings.ToLower(tool)
	return toolLower == "python" || toolLower == "python3"
}

// GetDownloadURL 获取Python版本的下载链接
func (pd *PythonDownloader) GetDownloadURL(version, arch string) (string, error) {
	// 构建下载URL - 使用embed版本的压缩包
	baseURL := "https://www.python.org/ftp/python/"
	filename := pd.buildFilename(version, arch)
	if filename == "" {
		return "", ErrUnsupportedArchitecture
	}
	
	return fmt.Sprintf("%s%s/%s", baseURL, version, filename), nil
}

// GetDownloadURLWithMirror 使用指定镜像获取Python版本的下载链接
func (pd *PythonDownloader) GetDownloadURLWithMirror(version, arch, mirror string) (string, error) {
	filename := pd.buildFilename(version, arch)
	if filename == "" {
		return "", ErrUnsupportedArchitecture
	}
	
	// 如果镜像为空或为official，使用默认URL
	if mirror == "" || mirror == "official" {
		return pd.GetDownloadURL(version, arch)
	}
	
	// 确保镜像URL以/结尾
	if !strings.HasSuffix(mirror, "/") {
		mirror += "/"
	}
	
	return fmt.Sprintf("%s%s/%s", mirror, version, filename), nil
}

// buildFilename 构建Python版本的文件名
func (pd *PythonDownloader) buildFilename(version, architecture string) string {
	// 获取操作系统
	os := runtime.GOOS
	arch := pd.normalizeArchitecture(architecture)
	if arch == "" {
		return ""
	}
	
	// 根据操作系统构建文件名 - 使用embed版本的压缩包
	switch os {
	case "windows":
		if arch == "amd64" {
			return fmt.Sprintf("python-%s-embed-amd64.zip", version)
		} else if arch == "386" {
			return fmt.Sprintf("python-%s-embed-win32.zip", version)
		}
	case "darwin":
		// macOS使用tgz压缩包
		return fmt.Sprintf("Python-%s.tgz", version)
	case "linux":
		// Linux使用tgz压缩包
		return fmt.Sprintf("Python-%s.tgz", version)
	}
	
	return ""
}

// normalizeArchitecture 标准化架构名称
func (pd *PythonDownloader) normalizeArchitecture(arch string) string {
	switch strings.ToLower(arch) {
	case "amd64", "x64", "x86_64":
		return "amd64"
	case "386", "x86", "i386":
		return "386"
	case "arm64", "aarch64":
		return "arm64"
	case "arm":
		return "arm"
	default:
		return ""
	}
}

// Download 下载并安装Python版本
func (pd *PythonDownloader) Download(version, arch string, callback ProgressCallback) error {
	return pd.DownloadWithClient(version, arch, callback, nil)
}

// DownloadWithClient 使用指定HTTP客户端下载并安装Python版本
func (pd *PythonDownloader) DownloadWithClient(version, arch string, callback ProgressCallback, httpClient *http.Client) error {
	return pd.DownloadWithClientAndContext(context.Background(), version, arch, callback, httpClient)
}

// DownloadWithMirror 使用指定镜像下载Python版本
func (pd *PythonDownloader) DownloadWithMirror(version, arch, mirror string, callback ProgressCallback) error {
	return pd.DownloadWithMirrorAndContext(context.Background(), version, arch, mirror, callback, nil)
}

// DownloadWithMirrorAndContext 使用指定镜像、HTTP客户端和context下载Python版本
func (pd *PythonDownloader) DownloadWithMirrorAndContext(ctx context.Context, version, arch, mirror string, callback ProgressCallback, httpClient *http.Client) error {
	// 获取下载URL
	downloadURL, err := pd.GetDownloadURLWithMirror(version, arch, mirror)
	if err != nil {
		return fmt.Errorf("获取下载链接失败: %w", err)
	}

	return pd.downloadAndExtract(ctx, downloadURL, version, arch, callback, httpClient)
}

// DownloadWithClientAndContext 使用指定HTTP客户端和context下载并安装Python版本
func (pd *PythonDownloader) DownloadWithClientAndContext(ctx context.Context, version, arch string, callback ProgressCallback, httpClient *http.Client) error {
	// 获取下载URL
	downloadURL, err := pd.GetDownloadURL(version, arch)
	if err != nil {
		return fmt.Errorf("获取下载链接失败: %w", err)
	}

	return pd.downloadAndExtract(ctx, downloadURL, version, arch, callback, httpClient)
}

// downloadAndExtract 下载并解压文件的通用方法
func (pd *PythonDownloader) downloadAndExtract(ctx context.Context, downloadURL, version, arch string, callback ProgressCallback, httpClient *http.Client) error {

	// 确保目标目录存在
	targetDir := filepath.Join(pd.BaseDir, "python", version)
	if err := EnsureDir(targetDir); err != nil {
		return fmt.Errorf("创建目录失败: %w", err)
	}
	
	// 获取文件名
	filename := pd.buildFilename(version, pd.normalizeArchitecture(arch))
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
	err := DownloadFileWithProgressAndContext(ctx, downloadURL, targetPath, callback, httpClient)
	if err != nil {
		return fmt.Errorf("下载失败: %w", err)
	}

	// 解压压缩包到目标目录
	if strings.HasSuffix(filename, ".zip") || strings.HasSuffix(filename, ".tgz") || strings.HasSuffix(filename, ".tar.gz") {
		// 解压文件
		err = pd.ExtractArchive(targetPath, targetDir)
	} else {
		return fmt.Errorf("不支持的文件格式: %s", filename)
	}

	if err != nil {
		return fmt.Errorf("安装失败: %w", err)
	}

	return nil
}



// ExtractArchive 解压Python压缩包
func (pd *PythonDownloader) ExtractArchive(archivePath, targetDir string) error {
	// 确保提取目录存在
	if err := EnsureDir(targetDir); err != nil {
		return fmt.Errorf("创建提取目录失败: %w", err)
	}
	
	// 根据文件扩展名选择解压方法
	if strings.HasSuffix(archivePath, ".zip") {
		return pd.extractZip(archivePath, targetDir)
	} else if strings.HasSuffix(archivePath, ".tgz") || strings.HasSuffix(archivePath, ".tar.gz") {
		return pd.extractTar(archivePath, targetDir)
	}
	
	return ErrUnsupportedArchive
}

// extractZip 解压ZIP文件
func (pd *PythonDownloader) extractZip(zipPath, targetDir string) error {
	// 使用Go下载器的ZIP解压逻辑
	goDownloader := NewGoDownloader("")
	return goDownloader.extractZip(zipPath, targetDir)
}

// extractTar 解压tar文件
func (pd *PythonDownloader) extractTar(tarPath, targetDir string) error {
	// 使用Go下载器的tar.gz解压逻辑
	goDownloader := NewGoDownloader("")
	return goDownloader.extractTarGz(tarPath, targetDir)
}