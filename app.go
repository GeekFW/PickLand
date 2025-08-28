package main

import (
	"archive/zip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"pickland/downloader"
	"pickland/fetcher"
)

// Tool 工具配置结构体
type Tool struct {
	Name                string   `json:"name"`                // 工具唯一标识符
	DisplayName         string   `json:"displayName"`         // 显示名称
	DownloadUrlTemplate string   `json:"downloadUrlTemplate"` // 下载地址模板
	MirrorUrlTemplate   string   `json:"mirrorUrlTemplate"`   // 镜像地址模板
	Website             string   `json:"website"`             // 官网地址
	Binaries            []string `json:"binaries"`            // 可执行文件列表
}

// ToolState 工具状态结构体
type ToolState struct {
	Installed []string `json:"installed"` // 已安装版本列表
	Current   *string  `json:"current"`   // 当前激活版本
}

// AppState 应用状态结构体
type AppState struct {
	Tools    map[string]*ToolState `json:"tools"`    // 工具状态映射
	Settings *Settings             `json:"settings"` // 应用设置
}

// Settings 应用设置结构体
type Settings struct {
	ToolsPath string `json:"toolsPath"` // 工具安装路径
	Proxy     string `json:"proxy"`     // 代理设置
}

// DownloadProgress 下载进度信息
type DownloadProgress struct {
	Total      int64   `json:"total"`      // 总字节数
	Downloaded int64   `json:"downloaded"` // 已下载字节数
	Percent    float64 `json:"percent"`    // 下载百分比
	Speed      string  `json:"speed"`      // 下载速度
	Status     string  `json:"status"`     // 状态信息
}

// App struct
type App struct {
	ctx               context.Context
	tools             []Tool
	state             *AppState
	basePath          string
	binPath           string
	toolsPath         string
	statePath         string
	fileMutex         sync.RWMutex
	downloadProgress  map[string]*DownloadProgress  // 下载进度跟踪
	progressMutex     sync.RWMutex                  // 进度访问锁
	downloaderManager *downloader.DownloaderManager // 下载管理器
}

// NewApp 创建新的App应用结构体
func NewApp() *App {
	return &App{
		downloadProgress: make(map[string]*DownloadProgress),
	}
}

// startup 应用启动时调用
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	// 初始化下载进度映射
	a.downloadProgress = make(map[string]*DownloadProgress)
	// 初始化应用路径
	a.initializePaths()
	// 确保目录存在
	a.ensureDirectories()
	// 初始化下载管理器
	a.initializeDownloaderManager()
	// 加载默认工具配置
	a.loadDefaultTools()
	// 加载应用状态
	a.loadState()
	// 检查环境变量
	a.checkPathEnvironment()
}

// domReady DOM准备就绪时调用
func (a *App) domReady(ctx context.Context) {
	// DOM准备就绪后的操作
}

// beforeClose 应用关闭前调用
func (a *App) beforeClose(ctx context.Context) (prevent bool) {
	// 保存应用状态
	if err := a.saveState(); err != nil {
		log.Printf("保存应用状态失败: %v", err)
	}
	return false
}

// shutdown 应用关闭时调用
func (a *App) shutdown(ctx context.Context) {
	// 清理资源
}

// initializePaths 初始化路径
func (a *App) initializePaths() {
	homeDir, _ := os.UserHomeDir()
	a.basePath = filepath.Join(homeDir, "AppData", "Roaming", ".pickland")
	a.binPath = filepath.Join(a.basePath, ".bin")
	a.toolsPath = filepath.Join(a.basePath, "tools")
	a.statePath = filepath.Join(a.basePath, "metadata", "state.json")
}

// ensureDirectories 确保必要目录存在
func (a *App) ensureDirectories() {
	os.MkdirAll(a.binPath, 0755)
	os.MkdirAll(a.toolsPath, 0755)
	os.MkdirAll(filepath.Dir(a.statePath), 0755)
}

// initializeDownloaderManager 初始化下载管理器
func (a *App) initializeDownloaderManager() {
	a.downloaderManager = downloader.NewDownloaderManager()

	// 注册各种工具的下载器
	a.downloaderManager.RegisterDownloader(downloader.NewGoDownloader(a.toolsPath))
	a.downloaderManager.RegisterDownloader(downloader.NewNodeDownloader(a.toolsPath))
	a.downloaderManager.RegisterDownloader(downloader.NewPythonDownloader(a.toolsPath))
}

// ToolsConfig 工具配置文件结构体
type ToolsConfig struct {
	Tools map[string]ToolConfig `json:"tools"`
}

// ToolConfig 单个工具配置结构体
type ToolConfig struct {
	Name         string                 `json:"name"`
	DisplayName  string                 `json:"displayName"`
	Description  string                 `json:"description"`
	Website      string                 `json:"website"`
	Architecture map[string]interface{} `json:"architecture"`
	Mirrors      map[string]string      `json:"mirrors"`
	Versions     []string               `json:"versions"`
}

// loadDefaultTools 从tools.json文件加载工具配置
func (a *App) loadDefaultTools() {
	// 尝试从tools.json文件加载配置
	if err := a.loadToolsFromFile(); err != nil {
		log.Printf("从tools.json加载工具配置失败，使用默认配置: %v", err)
		// 如果加载失败，使用默认配置
		a.tools = []Tool{
			{
				Name:                "go",
				DisplayName:         "Go",
				DownloadUrlTemplate: "https://golang.google.cn/dl/go{{version}}.windows-{{arch}}.zip",
				MirrorUrlTemplate:   "https://golang.google.cn/dl/go{{version}}.windows-{{arch}}.zip",
				Website:             "https://golang.org/",
				Binaries:            []string{"bin/go.exe"},
			},
			{
				Name:                "node",
				DisplayName:         "Node.js",
				DownloadUrlTemplate: "https://nodejs.org/dist/v{{version}}/node-v{{version}}-win-{{arch}}.zip",
				MirrorUrlTemplate:   "https://npmmirror.com/mirrors/node/v{{version}}/node-v{{version}}-win-{{arch}}.zip",
				Website:             "https://nodejs.org/",
				Binaries:            []string{"node.exe", "npm.cmd", "npx.cmd"},
			},
			{
				Name:                "python",
				DisplayName:         "Python",
				DownloadUrlTemplate: "https://www.python.org/ftp/python/{{version}}/python-{{version}}-embed-{{arch}}.zip",
				MirrorUrlTemplate:   "https://registry.npmmirror.com/-/binary/python/{{version}}/python-{{version}}-embed-{{arch}}.zip",
				Website:             "https://www.python.org/",
				Binaries:            []string{"python.exe"},
			},
		}
	}
}

// loadToolsFromFile 从tools.json文件加载工具配置
func (a *App) loadToolsFromFile() error {
	// 读取tools.json文件
	data, err := os.ReadFile("tools.json")
	if err != nil {
		return fmt.Errorf("读取tools.json文件失败: %v", err)
	}

	// 解析JSON配置
	var config ToolsConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("解析tools.json文件失败: %v", err)
	}

	// 转换为Tool结构体数组
	a.tools = make([]Tool, 0, len(config.Tools))
	for _, toolConfig := range config.Tools {
		// 获取Windows架构配置
		windowsArch, ok := toolConfig.Architecture["windows"].(map[string]interface{})
		if !ok {
			continue
		}

		// 获取amd64配置
		amd64Config, ok := windowsArch["amd64"].(map[string]interface{})
		if !ok {
			continue
		}

		// 获取下载URL模板
		downloadUrl, _ := amd64Config["downloadUrl"].(string)
		executable, _ := amd64Config["executable"].(string)
		binPath, _ := amd64Config["binPath"].(string)

		// 构建二进制文件路径
		binaries := []string{}
		if binPath != "" && executable != "" {
			binaries = append(binaries, filepath.Join(binPath, executable))
		} else if executable != "" {
			binaries = append(binaries, executable)
		}

		// 获取镜像URL
		mirrorUrl := downloadUrl
		if officialMirror, exists := toolConfig.Mirrors["official"]; exists {
			mirrorUrl = officialMirror
		}

		tool := Tool{
			Name:                toolConfig.Name,
			DisplayName:         toolConfig.DisplayName,
			DownloadUrlTemplate: downloadUrl,
			MirrorUrlTemplate:   mirrorUrl,
			Website:             toolConfig.Website,
			Binaries:            binaries,
		}
		a.tools = append(a.tools, tool)
	}

	return nil
}

// loadState 加载应用状态
func (a *App) loadState() {
	if data, err := os.ReadFile(a.statePath); err == nil {
		json.Unmarshal(data, &a.state)
	}
	if a.state == nil {
		a.state = &AppState{
			Tools: make(map[string]*ToolState),
			Settings: &Settings{
				ToolsPath: a.toolsPath,
				Proxy:     "",
			},
		}
		for _, tool := range a.tools {
			a.state.Tools[tool.Name] = &ToolState{
				Installed: []string{},
				Current:   nil,
			}
		}
	}
}

// saveState 保存应用状态
func (a *App) saveState() error {
	data, err := json.MarshalIndent(a.state, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(a.statePath, data, 0644)
}

// GetTools 获取所有工具列表
func (a *App) GetTools() []Tool {
	// 创建工具列表的副本以避免修改原始数据
	sortedTools := make([]Tool, len(a.tools))
	copy(sortedTools, a.tools)

	// 按工具名称首字母排序
	sort.Slice(sortedTools, func(i, j int) bool {
		return sortedTools[i].Name < sortedTools[j].Name
	})

	return sortedTools
}

// GetToolState 获取工具状态
func (a *App) GetToolState(toolName string) *ToolState {
	if state, exists := a.state.Tools[toolName]; exists {
		return state
	}
	return nil
}

// GetAppState 获取应用状态
func (a *App) GetAppState() *AppState {
	return a.state
}

// downloadFile 下载文件
func (a *App) downloadFile(url, filepath string) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	out, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	return err
}

// unzipFile 解压文件
func (a *App) unzipFile(src, dest string) error {
	r, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer r.Close()

	os.MkdirAll(dest, 0755)

	for _, f := range r.File {
		path := filepath.Join(dest, f.Name)
		if f.FileInfo().IsDir() {
			os.MkdirAll(path, f.FileInfo().Mode())
			continue
		}

		fileReader, err := f.Open()
		if err != nil {
			return err
		}
		defer fileReader.Close()

		targetFile, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.FileInfo().Mode())
		if err != nil {
			return err
		}
		defer targetFile.Close()

		_, err = io.Copy(targetFile, fileReader)
		if err != nil {
			return err
		}
	}
	return nil
}

// createSymlink 创建软链接
func (a *App) createSymlink(target, link string) error {
	// 删除已存在的链接
	os.Remove(link)

	// 在Windows上创建软链接
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	createSymbolicLink := kernel32.NewProc("CreateSymbolicLinkW")

	targetPtr, _ := syscall.UTF16PtrFromString(target)
	linkPtr, _ := syscall.UTF16PtrFromString(link)

	ret, _, _ := createSymbolicLink.Call(
		uintptr(unsafe.Pointer(linkPtr)),
		uintptr(unsafe.Pointer(targetPtr)),
		uintptr(0), // 0 for file, 1 for directory
	)

	if ret == 0 {
		return fmt.Errorf("failed to create symbolic link")
	}
	return nil
}

// GetDownloadProgress 获取下载进度
func (a *App) GetDownloadProgress(toolName string) *DownloadProgress {
	a.progressMutex.RLock()
	defer a.progressMutex.RUnlock()

	if progress, exists := a.downloadProgress[toolName]; exists {
		return progress
	}
	return nil
}

// updateDownloadProgress 更新下载进度
func (a *App) updateDownloadProgress(toolName string, progress *DownloadProgress) {
	a.progressMutex.Lock()
	defer a.progressMutex.Unlock()

	a.downloadProgress[toolName] = progress
	// 通过runtime发送进度事件到前端
	if a.ctx != nil {
		wailsRuntime.EventsEmit(a.ctx, "download-progress", map[string]interface{}{
			"toolName": toolName,
			"progress": progress,
		})
	}
}

// clearDownloadProgress 清除下载进度
func (a *App) clearDownloadProgress(toolName string) {
	a.progressMutex.Lock()
	defer a.progressMutex.Unlock()

	delete(a.downloadProgress, toolName)
}

// downloadFileWithProgress 带进度的文件下载
func (a *App) downloadFileWithProgress(url, filepath, toolName string) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	out, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer out.Close()

	totalSize := resp.ContentLength
	var downloaded int64
	startTime := time.Now()

	buffer := make([]byte, 32*1024) // 32KB buffer
	for {
		n, err := resp.Body.Read(buffer)
		if n > 0 {
			out.Write(buffer[:n])
			downloaded += int64(n)

			// 计算进度
			percent := float64(downloaded) / float64(totalSize) * 100
			elapsed := time.Since(startTime)
			speed := float64(downloaded) / elapsed.Seconds()
			speedStr := formatSpeed(speed)

			// 更新进度
			a.updateDownloadProgress(toolName, &DownloadProgress{
				Total:      totalSize,
				Downloaded: downloaded,
				Percent:    percent,
				Speed:      speedStr,
				Status:     "正在下载...",
			})
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
	}

	return nil
}

// formatSpeed 格式化速度显示
func formatSpeed(bytesPerSecond float64) string {
	if bytesPerSecond < 1024 {
		return fmt.Sprintf("%.0f B/s", bytesPerSecond)
	} else if bytesPerSecond < 1024*1024 {
		return fmt.Sprintf("%.1f KB/s", bytesPerSecond/1024)
	} else {
		return fmt.Sprintf("%.1f MB/s", bytesPerSecond/(1024*1024))
	}
}

// InstallVersion 安装指定版本的工具
func (a *App) InstallVersion(toolName, version string, architecture ...string) error {
	// 初始化下载进度
	a.updateDownloadProgress(toolName, &DownloadProgress{
		Status: "准备下载...",
	})

	// 确定架构
	arch := "amd64"
	if len(architecture) > 0 && architecture[0] != "" {
		arch = architecture[0]
	} else if runtime.GOARCH == "386" {
		arch = "386"
	}

	// 创建进度回调函数
	progressCallback := func(progress downloader.DownloadProgress) {
		a.updateDownloadProgress(toolName, &DownloadProgress{
			Total:      progress.Total,
			Downloaded: progress.Downloaded,
			Percent:    progress.Percent,
			Speed:      progress.Speed,
			Status:     "正在下载...",
		})
	}

	// 使用下载管理器下载
	err := a.downloaderManager.Download(toolName, version, arch, progressCallback)
	if err != nil {
		a.clearDownloadProgress(toolName)
		return fmt.Errorf("下载失败: %v", err)
	}

	// 更新状态
	state := a.state.Tools[toolName]
	state.Installed = append(state.Installed, version)
	a.saveState()

	// 安装完成，清除进度
	a.clearDownloadProgress(toolName)

	return nil
}

// SwitchVersion 切换工具版本
func (a *App) SwitchVersion(toolName, version string) error {
	tool := a.findTool(toolName)
	if tool == nil {
		return fmt.Errorf("tool not found: %s", toolName)
	}

	// 检查版本是否已安装
	state := a.state.Tools[toolName]
	installed := false
	for _, v := range state.Installed {
		if v == version {
			installed = true
			break
		}
	}
	if !installed {
		return fmt.Errorf("version not installed: %s", version)
	}

	// 创建软链接
	for _, binary := range tool.Binaries {
		targetPath := filepath.Join(a.toolsPath, toolName, version, binary)
		linkPath := filepath.Join(a.binPath, filepath.Base(binary))
		if err := a.createSymlink(targetPath, linkPath); err != nil {
			return fmt.Errorf("failed to create symlink for %s: %v", binary, err)
		}
	}

	// 更新当前版本
	state.Current = &version
	a.saveState()

	return nil
}

// UninstallVersion 卸载指定版本
func (a *App) UninstallVersion(toolName, version string) error {
	// 删除目录
	targetDir := filepath.Join(a.toolsPath, toolName, version)
	if err := os.RemoveAll(targetDir); err != nil {
		return fmt.Errorf("failed to remove directory: %v", err)
	}

	// 更新状态
	state := a.state.Tools[toolName]
	for i, v := range state.Installed {
		if v == version {
			state.Installed = append(state.Installed[:i], state.Installed[i+1:]...)
			break
		}
	}
	if state.Current != nil && *state.Current == version {
		state.Current = nil
	}
	a.saveState()

	return nil
}

// findTool 查找工具
func (a *App) findTool(name string) *Tool {
	for _, tool := range a.tools {
		if tool.Name == name {
			return &tool
		}
	}
	return nil
}

// CheckPathEnvironment 检查PATH环境变量
func (a *App) CheckPathEnvironment() bool {
	path := os.Getenv("PATH")
	return strings.Contains(path, a.binPath)
}

// GetBinPath 获取bin路径
func (a *App) GetBinPath() string {
	return a.binPath
}

// checkPathEnvironment 检查PATH环境变量（内部方法）
func (a *App) checkPathEnvironment() {
	// 启动时检查PATH环境变量
	if !a.CheckPathEnvironment() {
		log.Printf("警告: %s 不在PATH环境变量中", a.binPath)
	}
}

// SetProxy 设置代理
func (a *App) SetProxy(proxy string) error {
	a.state.Settings.Proxy = proxy
	return a.saveState()
}

// GetSettings 获取设置
func (a *App) GetSettings() *Settings {
	return a.state.Settings
}

// UpdateSettings 更新设置
func (a *App) UpdateSettings(settings *Settings) error {
	a.state.Settings = settings
	return a.saveState()
}

// GetInstalledVersions 获取已安装版本
func (a *App) GetInstalledVersions(toolName string) []string {
	if state, exists := a.state.Tools[toolName]; exists {
		return state.Installed
	}
	return []string{}
}

// GetCurrentVersion 获取当前版本
func (a *App) GetCurrentVersion(toolName string) string {
	if state, exists := a.state.Tools[toolName]; exists && state.Current != nil {
		return *state.Current
	}
	return ""
}

// IsVersionInstalled 检查版本是否已安装
func (a *App) IsVersionInstalled(toolName, version string) bool {
	if state, exists := a.state.Tools[toolName]; exists {
		for _, v := range state.Installed {
			if v == version {
				return true
			}
		}
	}
	return false
}

// GetAvailableVersions 获取可用版本（通用实现）
func (a *App) GetAvailableVersions(toolName string) ([]string, error) {
	// 首先尝试从tools.json中读取缓存的版本
	if versions, err := a.getCachedVersions(toolName); err == nil && len(versions) > 0 {
		return versions, nil
	}

	// 如果缓存为空，从API获取版本列表
	var versions []string
	var err error

	switch toolName {
	case "go":
		versions, err = a.GetGoVersions()
	case "node":
		// TODO: 实现Node.js版本获取逻辑
		versions = []string{"20.10.0", "20.9.0", "18.19.0", "18.18.2", "16.20.2"}
	case "python":
		// TODO: 实现Python版本获取逻辑
		versions = []string{"3.12.1", "3.12.0", "3.11.7", "3.11.6", "3.10.13"}
	default:
		return []string{}, fmt.Errorf("不支持的工具: %s", toolName)
	}

	if err != nil {
		return nil, err
	}

	// 更新tools.json中的版本缓存
	if updateErr := a.updateCachedVersions(toolName, versions); updateErr != nil {
		log.Printf("更新版本缓存失败: %v", updateErr)
	}

	return versions, nil
}

// GetGoVersions 获取Go版本列表
func (a *App) GetGoVersions() ([]string, error) {
	// 使用fetcher获取Go版本列表
	goFetcher, err := fetcher.GlobalRegistry.GetFetcher("go")
	if err != nil {
		return nil, fmt.Errorf("获取Go版本抓取器失败: %v", err)
	}

	versions, err := goFetcher.FetchVersions()
	if err != nil {
		return nil, fmt.Errorf("抓取Go版本失败: %v", err)
	}

	return versions, nil
}

// AddToPath 将bin路径添加到PATH环境变量
func (a *App) AddToPath() error {
	// 在Windows上修改用户环境变量
	key := `HKEY_CURRENT_USER\Environment`
	cmd := fmt.Sprintf(`reg query "%s" /v PATH`, key)
	out, err := exec.Command("cmd", "/c", cmd).Output()
	if err != nil {
		return fmt.Errorf("failed to query PATH: %v", err)
	}

	currentPath := string(out)
	if strings.Contains(currentPath, a.binPath) {
		return nil // 已经在PATH中
	}

	// 添加到PATH
	newPath := fmt.Sprintf(`%s;%s`, strings.TrimSpace(currentPath), a.binPath)
	cmd = fmt.Sprintf(`reg add "%s" /v PATH /t REG_EXPAND_SZ /d "%s" /f`, key, newPath)
	err = exec.Command("cmd", "/c", cmd).Run()
	if err != nil {
		return fmt.Errorf("failed to add to PATH: %v", err)
	}

	return nil
}

// RemoveFromPath 从PATH环境变量中移除bin路径
func (a *App) RemoveFromPath() error {
	// 在Windows上修改用户环境变量
	key := `HKEY_CURRENT_USER\Environment`
	cmd := fmt.Sprintf(`reg query "%s" /v PATH`, key)
	out, err := exec.Command("cmd", "/c", cmd).Output()
	if err != nil {
		return fmt.Errorf("failed to query PATH: %v", err)
	}

	currentPath := string(out)
	if !strings.Contains(currentPath, a.binPath) {
		return nil // 不在PATH中
	}

	// 从PATH中移除
	newPath := strings.ReplaceAll(currentPath, a.binPath, "")
	newPath = strings.ReplaceAll(newPath, ";;", ";") // 清理多余的分号
	newPath = strings.Trim(newPath, ";")

	cmd = fmt.Sprintf(`reg add "%s" /v PATH /t REG_EXPAND_SZ /d "%s" /f`, key, newPath)
	err = exec.Command("cmd", "/c", cmd).Run()
	if err != nil {
		return fmt.Errorf("failed to remove from PATH: %v", err)
	}

	return nil
}

// getCachedVersions 从tools.json中获取缓存的版本列表
func (a *App) getCachedVersions(toolName string) ([]string, error) {
	a.fileMutex.RLock()
	defer a.fileMutex.RUnlock()

	data, err := os.ReadFile("tools.json")
	if err != nil {
		return nil, fmt.Errorf("读取tools.json文件失败: %v", err)
	}

	var config ToolsConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("解析tools.json文件失败: %v", err)
	}

	if toolConfig, exists := config.Tools[toolName]; exists {
		return toolConfig.Versions, nil
	}

	return nil, fmt.Errorf("工具 %s 不存在", toolName)
}

// updateCachedVersions 更新tools.json中的版本缓存
func (a *App) updateCachedVersions(toolName string, versions []string) error {
	a.fileMutex.Lock()
	defer a.fileMutex.Unlock()

	// 读取现有配置
	data, err := os.ReadFile("tools.json")
	if err != nil {
		return fmt.Errorf("读取tools.json文件失败: %v", err)
	}

	var config ToolsConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("解析tools.json文件失败: %v", err)
	}

	// 更新版本列表
	if toolConfig, exists := config.Tools[toolName]; exists {
		toolConfig.Versions = versions
		config.Tools[toolName] = toolConfig
	} else {
		return fmt.Errorf("工具 %s 不存在", toolName)
	}

	// 写回文件
	updatedData, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化配置失败: %v", err)
	}

	if err := os.WriteFile("tools.json", updatedData, 0644); err != nil {
		return fmt.Errorf("写入tools.json文件失败: %v", err)
	}

	return nil
}
