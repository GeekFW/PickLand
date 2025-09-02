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
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sys/windows/registry"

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
	ToolsPath string      `json:"toolsPath"` // 工具安装路径
	Proxy     ProxyConfig `json:"proxy"`     // 代理设置
}

// ProxyConfig 代理配置结构体
type ProxyConfig struct {
	Enabled  bool   `json:"enabled"`  // 是否启用代理
	Host     string `json:"host"`     // 代理主机
	Port     string `json:"port"`     // 代理端口
	Username string `json:"username"` // 代理用户名
	Password string `json:"password"` // 代理密码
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
	fetcherRegistry   *fetcher.FetcherRegistry      // 版本抓取器注册表
	downloadCancels   map[string]context.CancelFunc // 下载取消函数映射
	cancelMutex       sync.RWMutex                  // 取消函数访问锁
}

// NewApp 创建新的App应用结构体
func NewApp() *App {
	return &App{
		downloadProgress: make(map[string]*DownloadProgress),
		downloadCancels:  make(map[string]context.CancelFunc),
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
	// 初始化fetcher注册表
	a.fetcherRegistry = fetcher.NewFetcherRegistry()
	// 加载默认工具配置
	a.loadDefaultTools()
	// 加载应用状态
	a.loadState()
	// 同步实际目录与状态文件
	a.syncInstalledVersions()
	// 初始化下载管理器（在加载状态后，以便应用代理配置）
	a.initializeDownloaderManager()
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
	a.downloaderManager.RegisterDownloader(downloader.NewGitDownloader(a.toolsPath))

	// 应用当前的代理配置
	if a.state != nil && a.state.Settings != nil {
		downloaderProxyConfig := &downloader.ProxyConfig{
			Enabled:  a.state.Settings.Proxy.Enabled,
			Host:     a.state.Settings.Proxy.Host,
			Port:     a.state.Settings.Proxy.Port,
			Username: a.state.Settings.Proxy.Username,
			Password: a.state.Settings.Proxy.Password,
		}
		a.downloaderManager.SetProxyConfig(downloaderProxyConfig)

		// 同时更新fetcher的代理配置
		a.updateFetcherProxyConfig(a.state.Settings.Proxy)
	}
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
				Proxy:     ProxyConfig{},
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

// syncInstalledVersions 同步实际目录与状态文件中的已安装版本
func (a *App) syncInstalledVersions() {
	for _, tool := range a.tools {
		toolPath := filepath.Join(a.toolsPath, tool.Name)
		
		// 检查工具目录是否存在
		if _, err := os.Stat(toolPath); os.IsNotExist(err) {
			continue
		}
		
		// 读取目录中的版本文件夹
		entries, err := os.ReadDir(toolPath)
		if err != nil {
			continue
		}
		
		// 收集实际存在的版本
		actualVersions := make([]string, 0)
		for _, entry := range entries {
			if entry.IsDir() {
				versionPath := filepath.Join(toolPath, entry.Name())
				// 检查版本目录是否包含有效的可执行文件
				if a.isValidVersionDirectory(tool, versionPath) {
					actualVersions = append(actualVersions, entry.Name())
				}
			}
		}
		
		// 确保工具状态存在
		if a.state.Tools[tool.Name] == nil {
			a.state.Tools[tool.Name] = &ToolState{
				Installed: []string{},
				Current:   nil,
			}
		}
		
		// 更新状态文件中的已安装版本列表
		a.state.Tools[tool.Name].Installed = actualVersions
		
		// 检查当前激活版本是否仍然有效
		state := a.state.Tools[tool.Name]
		if state.Current != nil {
			validCurrent := false
			for _, version := range actualVersions {
				if version == *state.Current {
					validCurrent = true
					break
				}
			}
			// 如果当前激活版本不存在，清除它
			if !validCurrent {
				state.Current = nil
			}
		}
	}
	
	// 保存更新后的状态
	a.saveState()
}

// isValidVersionDirectory 检查版本目录是否包含有效的可执行文件
func (a *App) isValidVersionDirectory(tool Tool, versionPath string) bool {
	// 检查是否包含工具的主要可执行文件
	for _, binary := range tool.Binaries {
		executablePath := filepath.Join(versionPath, binary)
		if _, err := os.Stat(executablePath); err == nil {
			return true
		}
	}
	return false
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
func (a *App) createSymlink(sourcePath, linkPath string) error {
	// 如果已存在，先删除
	if _, err := os.Lstat(linkPath); err == nil {
		if err := os.Remove(linkPath); err != nil {
			log.Printf("删除现有链接失败: %v", err)
		}
	}

	// 尝试创建软链接
	if err := os.Symlink(sourcePath, linkPath); err != nil {
		log.Printf("创建软链接失败: %v", err)
		return fmt.Errorf("创建软链接失败: %v", err)
	}
	
	log.Printf("已创建软链接: %s -> %s", linkPath, sourcePath)
	return nil
}



// createToolDirSymlink 为指定工具创建目录软链接
func (a *App) createToolDirSymlink(toolName, toolDir, targetDir string) error {
	// 创建工具目录软链接
	linkPath := filepath.Join(targetDir, toolName)
	
	// 如果已存在，先删除
	if _, err := os.Lstat(linkPath); err == nil {
		if err := os.RemoveAll(linkPath); err != nil {
			log.Printf("删除现有%s目录链接失败: %v", toolName, err)
		}
	}
	
	// 尝试创建目录软链接
	if err := os.Symlink(toolDir, linkPath); err != nil {
		log.Printf("创建%s目录软链接失败: %v", toolName, err)
		return fmt.Errorf("创建%s目录软链接失败: %v", toolName, err)
	}
	
	log.Printf("已创建%s目录软链接: %s -> %s", toolName, linkPath, toolDir)
	return nil
}

// IsRunningAsAdmin 检查当前程序是否以管理员权限运行
func (a *App) IsRunningAsAdmin() bool {
	if runtime.GOOS != "windows" {
		return false
	}

	// 获取当前进程句柄
	currentProcess, err := syscall.GetCurrentProcess()
	if err != nil {
		log.Printf("获取当前进程失败: %v", err)
		return false
	}

	// 获取进程令牌
	var token syscall.Token
	err = syscall.OpenProcessToken(currentProcess, syscall.TOKEN_QUERY, &token)
	if err != nil {
		log.Printf("获取进程令牌失败: %v", err)
		return false
	}
	defer token.Close()

	// 检查是否具有管理员权限
	// 使用GetTokenInformation检查TokenElevation
	var elevation uint32
	var returnedLen uint32
	err = syscall.GetTokenInformation(token, 20, (*byte)(unsafe.Pointer(&elevation)), 4, &returnedLen) // 20 = TokenElevation
	if err != nil {
		log.Printf("获取令牌信息失败: %v", err)
		return false
	}

	return elevation != 0
}

// CheckAdminPrivilege 检查管理员权限并返回结果
func (a *App) CheckAdminPrivilege() map[string]interface{} {
	isAdmin := a.IsRunningAsAdmin()
	return map[string]interface{}{
		"isAdmin": isAdmin,
		"message": func() string {
			if isAdmin {
				return "当前以管理员权限运行"
			}
			return "当前未以管理员权限运行，软链接功能可能受限。建议启用Windows开发者模式或以管理员身份运行程序。"
		}(),
	}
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

// CancelDownload 取消指定工具的下载
func (a *App) CancelDownload(toolName string) error {
	a.cancelMutex.RLock()
	cancel, exists := a.downloadCancels[toolName]
	a.cancelMutex.RUnlock()
	
	if !exists {
		return fmt.Errorf("没有找到正在下载的任务: %s", toolName)
	}
	
	// 调用取消函数
	cancel()
	
	// 更新下载进度状态
	a.updateDownloadProgress(toolName, &DownloadProgress{
		Status: "下载已取消",
	})
	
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
func (a *App) InstallVersion(toolName, version, architecture, mirror string) error {
	// 初始化下载进度
	a.updateDownloadProgress(toolName, &DownloadProgress{
		Status: "准备下载...",
	})

	// 创建可取消的context
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 保存取消函数
	a.cancelMutex.Lock()
	a.downloadCancels[toolName] = cancel
	a.cancelMutex.Unlock()

	// 确保在函数结束时清理取消函数
	defer func() {
		a.cancelMutex.Lock()
		delete(a.downloadCancels, toolName)
		a.cancelMutex.Unlock()
	}()

	// 确定架构
	arch := "amd64"
	if architecture != "" {
		arch = architecture
	} else if runtime.GOARCH == "386" {
		arch = "386"
	}

	// 创建进度回调函数
	progressCallback := func(progress downloader.DownloadProgress) {
		// 检查是否已取消
		select {
		case <-ctx.Done():
			return
		default:
		}

		a.updateDownloadProgress(toolName, &DownloadProgress{
			Total:      progress.Total,
			Downloaded: progress.Downloaded,
			Percent:    progress.Percent,
			Speed:      progress.Speed,
			Status:     "正在下载...",
		})
	}

	// 使用下载管理器下载
	var err error
	if mirror != "" && mirror != "official" {
		// 使用指定镜像下载
		err = a.downloaderManager.DownloadWithMirrorAndContext(ctx, toolName, version, arch, mirror, progressCallback)
	} else {
		// 使用默认下载
		err = a.downloaderManager.DownloadWithContext(ctx, toolName, version, arch, progressCallback)
	}
	if err != nil {
		a.clearDownloadProgress(toolName)
		if ctx.Err() == context.Canceled {
			return fmt.Errorf("下载已取消")
		}
		return fmt.Errorf("下载失败: %v", err)
	}

	// 检查是否在下载完成后被取消
	select {
	case <-ctx.Done():
		a.clearDownloadProgress(toolName)
		return fmt.Errorf("下载已取消")
	default:
	}

	// 更新状态 - 检查版本是否已存在，避免重复添加
	state := a.state.Tools[toolName]
	versionExists := false
	for _, v := range state.Installed {
		if v == version {
			versionExists = true
			break
		}
	}
	if !versionExists {
		state.Installed = append(state.Installed, version)
	}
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

	// 验证所有必需的二进制文件是否存在
	for _, binary := range tool.Binaries {
		targetPath := filepath.Join(a.toolsPath, toolName, version, binary)
		if _, err := os.Stat(targetPath); err != nil {
			if os.IsNotExist(err) {
				return fmt.Errorf("binary file not found: %s (version may not be fully extracted)", targetPath)
			}
			return fmt.Errorf("failed to check binary file %s: %v", targetPath, err)
		}
	}

	// 先清理现有的软链接
	for _, binary := range tool.Binaries {
		linkPath := filepath.Join(a.binPath, filepath.Base(binary))
		os.Remove(linkPath) // 忽略错误，可能文件不存在
	}

	// 创建软链接
	for _, binary := range tool.Binaries {
		targetPath := filepath.Join(a.toolsPath, toolName, version, binary)
		linkPath := filepath.Join(a.binPath, filepath.Base(binary))
		if err := a.createSymlink(targetPath, linkPath); err != nil {
			return fmt.Errorf("failed to create symlink for %s: %v", binary, err)
		}
	}

	// 为所有工具创建目录软链接
	toolVersionDir := filepath.Join(a.toolsPath, toolName, version)
	if _, err := os.Stat(toolVersionDir); err == nil {
		if err := a.createToolDirSymlink(toolName, toolVersionDir, a.binPath); err != nil {
			return fmt.Errorf("failed to create %s directory symlink: %v", toolName, err)
		}
	}

	// 更新当前版本
	state.Current = &version
	a.saveState()

	return nil
}

// DeactivateVersion 停用当前激活的版本
func (a *App) DeactivateVersion(toolName string) error {
	tool := a.findTool(toolName)
	if tool == nil {
		return fmt.Errorf("tool not found: %s", toolName)
	}

	state := a.state.Tools[toolName]
	if state == nil || state.Current == nil {
		return fmt.Errorf("no active version for %s", toolName)
	}

	// 删除软链接
	for _, binary := range tool.Binaries {
		linkPath := filepath.Join(a.binPath, filepath.Base(binary))
		if err := os.Remove(linkPath); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("failed to remove symlink for %s: %v", binary, err)
		}
	}

	// 删除工具目录软链接
	toolDirLink := filepath.Join(a.binPath, toolName)
	if _, err := os.Lstat(toolDirLink); err == nil {
		if err := os.RemoveAll(toolDirLink); err != nil {
			return fmt.Errorf("failed to remove %s directory symlink: %v", toolName, err)
		}
	}

	// 清除当前版本
	state.Current = nil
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
	// 为了向后兼容，将字符串代理转换为ProxyConfig
	if proxy != "" {
		a.state.Settings.Proxy = ProxyConfig{
			Enabled: true,
			Host:    proxy,
		}
	} else {
		a.state.Settings.Proxy = ProxyConfig{Enabled: false}
	}
	return a.saveState()
}

// GetProxyConfig 获取代理配置
func (a *App) GetProxyConfig() ProxyConfig {
	return a.state.Settings.Proxy
}

// SetProxyConfig 设置代理配置
func (a *App) SetProxyConfig(config ProxyConfig) error {
	a.state.Settings.Proxy = config

	// 更新下载管理器的代理配置
	if a.downloaderManager != nil {
		downloaderProxyConfig := &downloader.ProxyConfig{
			Enabled:  config.Enabled,
			Host:     config.Host,
			Port:     config.Port,
			Username: config.Username,
			Password: config.Password,
		}
		a.downloaderManager.SetProxyConfig(downloaderProxyConfig)
	}

	// 更新fetcher的代理配置
	a.updateFetcherProxyConfig(config)

	return a.saveState()
}

// updateFetcherProxyConfig 更新fetcher的代理配置
func (a *App) updateFetcherProxyConfig(config ProxyConfig) {
	fetcherProxyConfig := &fetcher.ProxyConfig{
		Enabled:  config.Enabled,
		Host:     config.Host,
		Port:     config.Port,
		Username: config.Username,
		Password: config.Password,
	}

	// 重新创建带有代理配置的HTTP客户端
	httpClient := fetcher.NewDefaultHTTPClientWithProxy(fetcherProxyConfig)

	// 更新所有fetcher的HTTP客户端
	toolNames := a.fetcherRegistry.GetAllToolNames()
	for _, toolName := range toolNames {
		if f, err := a.fetcherRegistry.GetFetcher(toolName); err == nil {
			f.SetHTTPClient(httpClient)
		}
	}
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

	// 使用fetcher获取版本列表
	fetcher, err := fetcher.GlobalRegistry.GetFetcher(toolName)
	if err != nil {
		return nil, fmt.Errorf("获取%s版本抓取器失败: %v", toolName, err)
	}

	versions, err := fetcher.FetchVersions()
	if err != nil {
		return nil, fmt.Errorf("抓取%s版本失败: %v", toolName, err)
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
	log.Printf("开始添加路径到PATH环境变量: %s", a.binPath)
	
	// 打开用户环境变量注册表键
	key, err := registry.OpenKey(registry.CURRENT_USER, `Environment`, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		log.Printf("打开注册表键失败: %v", err)
		return fmt.Errorf("failed to open registry key: %v", err)
	}
	defer key.Close()
	
	// 读取当前PATH值
	currentPath, _, err := key.GetStringValue("PATH")
	if err != nil {
		if err == registry.ErrNotExist {
			log.Printf("PATH环境变量不存在，将创建新的PATH")
			currentPath = ""
		} else {
			log.Printf("读取PATH环境变量失败: %v", err)
			return fmt.Errorf("failed to read PATH: %v", err)
		}
	} else {
		log.Printf("当前PATH值: %s", currentPath)
	}
	
	// 检查路径是否已存在
	if strings.Contains(currentPath, a.binPath) {
		log.Printf("路径已存在于PATH中，无需添加")
		return nil
	}
	log.Printf("路径不在PATH中，准备添加")
	
	// 构建新的PATH值
	newPath := currentPath
	if currentPath != "" {
		newPath = fmt.Sprintf("%s;%s", currentPath, a.binPath)
	} else {
		newPath = a.binPath
	}
	log.Printf("新的PATH值: %s", newPath)
	
	// 设置新的PATH值
	err = key.SetExpandStringValue("PATH", newPath)
	if err != nil {
		log.Printf("设置PATH环境变量失败: %v", err)
		return fmt.Errorf("failed to set PATH: %v", err)
	}
	log.Printf("成功添加路径到PATH环境变量")
	
	return nil
}

// RemoveFromPath 从PATH环境变量中移除bin路径
func (a *App) RemoveFromPath() error {
	log.Printf("开始从PATH环境变量中移除路径: %s", a.binPath)
	
	// 打开用户环境变量注册表键
	key, err := registry.OpenKey(registry.CURRENT_USER, `Environment`, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		log.Printf("打开注册表键失败: %v", err)
		return fmt.Errorf("failed to open registry key: %v", err)
	}
	defer key.Close()
	
	// 读取当前PATH值
	currentPath, _, err := key.GetStringValue("PATH")
	if err != nil {
		if err == registry.ErrNotExist {
			log.Printf("PATH环境变量不存在，无需移除")
			return nil
		} else {
			log.Printf("读取PATH环境变量失败: %v", err)
			return fmt.Errorf("failed to read PATH: %v", err)
		}
	}
	log.Printf("当前PATH值: %s", currentPath)
	
	// 检查路径是否存在
	if !strings.Contains(currentPath, a.binPath) {
		log.Printf("路径不在PATH中，无需移除")
		return nil
	}
	log.Printf("路径在PATH中，准备移除")
	
	// 从PATH中移除目标路径
	newPath := strings.ReplaceAll(currentPath, a.binPath, "")
	log.Printf("移除路径后: %s", newPath)
	
	// 清理多余的分号
	newPath = strings.ReplaceAll(newPath, ";;", ";")
	log.Printf("清理多余分号后: %s", newPath)
	
	// 移除首尾的分号
	newPath = strings.Trim(newPath, ";")
	log.Printf("最终新PATH值: %s", newPath)
	
	// 设置新的PATH值
	err = key.SetExpandStringValue("PATH", newPath)
	if err != nil {
		log.Printf("设置PATH环境变量失败: %v", err)
		return fmt.Errorf("failed to set PATH: %v", err)
	}
	log.Printf("成功从PATH环境变量中移除路径")
	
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

// GetMirrors 获取指定工具的镜像配置
func (a *App) GetMirrors(toolName string) (map[string]string, error) {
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
		// 确保official镜像存在
		if toolConfig.Mirrors == nil {
			toolConfig.Mirrors = make(map[string]string)
		}
		if _, hasOfficial := toolConfig.Mirrors["official"]; !hasOfficial {
			toolConfig.Mirrors["official"] = "" // 默认官方地址
		}
		return toolConfig.Mirrors, nil
	}

	return nil, fmt.Errorf("工具 %s 不存在", toolName)
}

// UpdateMirrors 更新指定工具的镜像配置
func (a *App) UpdateMirrors(toolName string, mirrors map[string]string) error {
	a.fileMutex.Lock()
	defer a.fileMutex.Unlock()

	// 确保official镜像不被删除
	if _, hasOfficial := mirrors["official"]; !hasOfficial {
		return fmt.Errorf("official镜像不能被删除")
	}

	// 读取现有配置
	data, err := os.ReadFile("tools.json")
	if err != nil {
		return fmt.Errorf("读取tools.json文件失败: %v", err)
	}

	var config ToolsConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("解析tools.json文件失败: %v", err)
	}

	// 更新镜像配置
	if toolConfig, exists := config.Tools[toolName]; exists {
		toolConfig.Mirrors = mirrors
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
