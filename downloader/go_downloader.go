package downloader

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// GoDownloader Go语言下载器
type GoDownloader struct {
	BaseDir string // 基础目录
}

// NewGoDownloader 创建新的Go下载器
func NewGoDownloader(baseDir string) *GoDownloader {
	return &GoDownloader{
		BaseDir: baseDir,
	}
}

// Supports 检查是否支持指定工具
func (gd *GoDownloader) Supports(tool string) bool {
	return strings.ToLower(tool) == "go"
}

// GetDownloadURL 获取Go版本的下载链接
func (gd *GoDownloader) GetDownloadURL(version, arch string) (string, error) {
	// 构建下载URL
	baseURL := "https://golang.org/dl/"
	filename := gd.buildFilename(version, arch)
	if filename == "" {
		return "", ErrUnsupportedArchitecture
	}
	
	return baseURL + filename, nil
}

// GetDownloadURLWithMirror 使用指定镜像获取Go版本的下载链接
func (gd *GoDownloader) GetDownloadURLWithMirror(version, arch, mirror string) (string, error) {
	filename := gd.buildFilename(version, arch)
	if filename == "" {
		return "", ErrUnsupportedArchitecture
	}
	
	// 如果镜像为空或为official，使用默认URL
	if mirror == "" || mirror == "official" {
		return gd.GetDownloadURL(version, arch)
	}
	
	// 确保镜像URL以/结尾
	if !strings.HasSuffix(mirror, "/") {
		mirror += "/"
	}
	
	return mirror + filename, nil
}

// buildFilename 构建Go版本的文件名
func (gd *GoDownloader) buildFilename(version, architecture string) string {
	// 确保版本号格式正确
	if !strings.HasPrefix(version, "go") {
		version = "go" + version
	}
	
	// 获取操作系统
	os := runtime.GOOS
	arch := gd.normalizeArchitecture(architecture)
	if arch == "" {
		return ""
	}
	
	// 根据操作系统选择文件扩展名
	var ext string
	switch os {
	case "windows":
		ext = ".zip"
	case "darwin", "linux":
		ext = ".tar.gz"
	default:
		return ""
	}
	
	return fmt.Sprintf("%s.%s-%s%s", version, os, arch, ext)
}

// normalizeArchitecture 标准化架构名称
func (gd *GoDownloader) normalizeArchitecture(arch string) string {
	switch strings.ToLower(arch) {
	case "amd64", "x64", "x86_64":
		return "amd64"
	case "386", "x86", "i386":
		return "386"
	case "arm64", "aarch64":
		return "arm64"
	case "arm":
		return "armv6l"
	default:
		return ""
	}
}

// Download 下载并安装Go版本
func (gd *GoDownloader) Download(version, arch string, callback ProgressCallback) error {
	return gd.DownloadWithClient(version, arch, callback, nil)
}

// DownloadWithClient 使用指定HTTP客户端下载并安装Go版本
func (gd *GoDownloader) DownloadWithClient(version, arch string, callback ProgressCallback, httpClient *http.Client) error {
	return gd.DownloadWithClientAndContext(context.Background(), version, arch, callback, httpClient)
}

// DownloadWithMirror 使用指定镜像下载Go版本
func (gd *GoDownloader) DownloadWithMirror(version, arch, mirror string, callback ProgressCallback) error {
	return gd.DownloadWithMirrorAndContext(context.Background(), version, arch, mirror, callback, nil)
}

// DownloadWithMirrorAndContext 使用指定镜像、HTTP客户端和context下载Go版本
func (gd *GoDownloader) DownloadWithMirrorAndContext(ctx context.Context, version, arch, mirror string, callback ProgressCallback, httpClient *http.Client) error {
	// 获取下载URL
	downloadURL, err := gd.GetDownloadURLWithMirror(version, arch, mirror)
	if err != nil {
		return fmt.Errorf("获取下载链接失败: %w", err)
	}

	return gd.downloadAndExtract(ctx, downloadURL, version, arch, callback, httpClient)
}

// DownloadWithClientAndContext 使用指定HTTP客户端和context下载并安装Go版本
func (gd *GoDownloader) DownloadWithClientAndContext(ctx context.Context, version, arch string, callback ProgressCallback, httpClient *http.Client) error {
	// 获取下载URL
	downloadURL, err := gd.GetDownloadURL(version, arch)
	if err != nil {
		return fmt.Errorf("获取下载链接失败: %w", err)
	}

	return gd.downloadAndExtract(ctx, downloadURL, version, arch, callback, httpClient)
}

// downloadAndExtract 下载并解压文件的通用方法
func (gd *GoDownloader) downloadAndExtract(ctx context.Context, downloadURL, version, arch string, callback ProgressCallback, httpClient *http.Client) error {
	// 确保目标目录存在
	targetDir := filepath.Join(gd.BaseDir, "go", version)
	if err := EnsureDir(targetDir); err != nil {
		return fmt.Errorf("创建目录失败: %w", err)
	}
	
	// 获取文件名
	filename := gd.buildFilename(version, gd.normalizeArchitecture(arch))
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

	// 解压文件（如果需要）
	if strings.HasSuffix(filename, ".zip") || strings.HasSuffix(filename, ".tar.gz") {
		err = gd.ExtractArchive(targetPath, targetDir)
		if err != nil {
			return fmt.Errorf("解压失败: %w", err)
		}
	}

	return nil
}

// ExtractArchive 解压Go安装包
func (gd *GoDownloader) ExtractArchive(archivePath, targetDir string) error {
	// 确保提取目录存在
	if err := EnsureDir(targetDir); err != nil {
		return fmt.Errorf("创建提取目录失败: %w", err)
	}
	
	// 根据文件扩展名选择解压方法
	if strings.HasSuffix(archivePath, ".zip") {
		return gd.extractZip(archivePath, targetDir)
	} else if strings.HasSuffix(archivePath, ".tar.gz") {
		return gd.extractTarGz(archivePath, targetDir)
	}
	
	return fmt.Errorf("不支持的压缩格式: %s", archivePath)
}

// extractZip 解压ZIP文件
func (gd *GoDownloader) extractZip(zipPath, destPath string) error {
	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		return fmt.Errorf("打开ZIP文件失败: %w", err)
	}
	defer reader.Close()
	
	processedFiles := 0
	
	for _, file := range reader.File {
		// 构建目标路径
		targetPath := filepath.Join(destPath, file.Name)
		
		// 确保目标目录存在
		if file.FileInfo().IsDir() {
			if err := EnsureDir(targetPath); err != nil {
				return fmt.Errorf("创建目录失败: %w", err)
			}
			continue
		}
		
		// 确保父目录存在
		if err := EnsureDir(filepath.Dir(targetPath)); err != nil {
			return fmt.Errorf("创建父目录失败: %w", err)
		}
		
		// 打开ZIP文件中的文件
		src, err := file.Open()
		if err != nil {
			return fmt.Errorf("打开ZIP内文件失败: %w", err)
		}
		
		// 创建目标文件
		dst, err := os.Create(targetPath)
		if err != nil {
			src.Close()
			return fmt.Errorf("创建目标文件失败: %w", err)
		}
		
		// 复制文件内容
		_, err = io.Copy(dst, src)
		src.Close()
		dst.Close()
		
		if err != nil {
			return fmt.Errorf("复制文件内容失败: %w", err)
		}
		
		// 设置文件权限
		if err := os.Chmod(targetPath, file.FileInfo().Mode()); err != nil {
			// 权限设置失败不是致命错误，记录但继续
			fmt.Printf("设置文件权限失败: %v\n", err)
		}
		
		processedFiles++
		
		// 进度更新已在外部处理
	}
	
	return nil
}

// extractTarGz 解压tar.gz文件 (Linux/macOS)
func (gd *GoDownloader) extractTarGz(tarGzPath, extractPath string) error {
	// 这里可以实现tar.gz解压逻辑
	// 由于当前主要针对Windows，暂时返回错误
	return fmt.Errorf("tar.gz解压暂未实现")
}