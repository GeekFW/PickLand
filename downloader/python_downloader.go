package downloader

import (
	"fmt"
	"os"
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
	// 构建下载URL
	baseURL := "https://www.python.org/ftp/python/"
	filename := pd.buildFilename(version, arch)
	if filename == "" {
		return "", ErrUnsupportedArchitecture
	}
	
	return fmt.Sprintf("%s%s/%s", baseURL, version, filename), nil
}

// buildFilename 构建Python版本的文件名
func (pd *PythonDownloader) buildFilename(version, architecture string) string {
	// 获取操作系统
	os := runtime.GOOS
	arch := pd.normalizeArchitecture(architecture)
	if arch == "" {
		return ""
	}
	
	// 根据操作系统构建文件名
	switch os {
	case "windows":
		if arch == "amd64" {
			return fmt.Sprintf("python-%s-amd64.exe", version)
		} else if arch == "386" {
			return fmt.Sprintf("python-%s.exe", version)
		}
	case "darwin":
		return fmt.Sprintf("python-%s-macos11.pkg", version)
	case "linux":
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
	// 获取下载URL
	downloadURL, err := pd.GetDownloadURL(version, arch)
	if err != nil {
		return fmt.Errorf("获取下载链接失败: %w", err)
	}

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
	err = DownloadFileWithProgress(downloadURL, targetPath, callback)
	if err != nil {
		return fmt.Errorf("下载失败: %w", err)
	}

	// 根据文件类型处理安装
	if strings.HasSuffix(filename, ".exe") {
		// Windows安装程序
		err = pd.installWindowsExecutable(targetPath, targetDir)
	} else if strings.HasSuffix(filename, ".zip") || strings.HasSuffix(filename, ".tgz") || strings.HasSuffix(filename, ".tar.gz") || strings.HasSuffix(filename, ".pkg") {
		// 解压文件
		err = pd.ExtractArchive(targetPath, targetDir)
	}

	if err != nil {
		return fmt.Errorf("安装失败: %w", err)
	}

	return nil
}

// installWindowsExecutable 安装Windows可执行文件
func (pd *PythonDownloader) installWindowsExecutable(exePath, installPath string) error {
	// 对于Windows的.exe安装程序，我们需要以静默模式运行
	// 这里暂时只是复制文件到目标目录
	// 实际使用中可能需要运行安装程序
	
	// 确保安装目录存在
	if err := EnsureDir(installPath); err != nil {
		return fmt.Errorf("创建安装目录失败: %w", err)
	}
	
	// 复制安装程序到目标目录
	targetPath := filepath.Join(installPath, filepath.Base(exePath))
	
	// 这里应该运行安装程序，但为了简化，我们只是复制文件
	src, err := os.Open(exePath)
	if err != nil {
		return fmt.Errorf("打开源文件失败: %w", err)
	}
	defer src.Close()
	
	dst, err := os.Create(targetPath)
	if err != nil {
		return fmt.Errorf("创建目标文件失败: %w", err)
	}
	defer dst.Close()
	
	_, err = dst.ReadFrom(src)
	if err != nil {
		return fmt.Errorf("复制文件失败: %w", err)
	}
	
	return nil
}

// ExtractArchive 解压Python安装包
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
	} else if strings.HasSuffix(archivePath, ".pkg") {
		return pd.extractPkg(archivePath, targetDir)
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
	// 这里可以实现tar解压逻辑
	// 由于当前主要针对Windows，暂时返回错误
	return fmt.Errorf("tar解压暂未实现")
}

// extractPkg 处理macOS的pkg文件
func (pd *PythonDownloader) extractPkg(pkgPath, targetDir string) error {
	// 这里可以实现pkg文件处理逻辑
	// 由于当前主要针对Windows，暂时返回错误
	return fmt.Errorf("pkg文件处理暂未实现")
}