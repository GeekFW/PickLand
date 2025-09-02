import { useState, useEffect } from 'react'
import { Button, Spinner, Modal, ModalContent, ModalHeader, ModalBody, ModalFooter, useDisclosure, Input, Select, SelectItem, addToast, HeroUIProvider, Table, TableHeader, TableColumn, TableBody, TableRow, TableCell } from '@heroui/react'
import { ToastProvider } from '@heroui/toast'
import { Minus, Square, X, Settings, Plus, Trash2, Edit } from 'lucide-react'
import { GetTools, GetAppState, InstallVersion, SwitchVersion, UninstallVersion, CheckPathEnvironment, GetBinPath, AddToPath, RemoveFromPath, GetAvailableVersions, GetDownloadProgress, CancelDownload, DeactivateVersion, CheckAdminPrivilege, GetMirrors, UpdateMirrors } from '../wailsjs/go/main/App'
import { EventsOn } from '../wailsjs/runtime/runtime'
import Sidebar from './components/Sidebar'
import ToolDetail from './components/ToolDetail'
import './App.css'

function App() {
    const [tools, setTools] = useState([])
    const [appState, setAppState] = useState(null)
    const [selectedTool, setSelectedTool] = useState(null)
    const [isLoading, setIsLoading] = useState(true)
    const [isInstalling, setIsInstalling] = useState(false)
    const [installVersion, setInstallVersion] = useState('')
    const [installArchitecture, setInstallArchitecture] = useState('')
    const [availableVersions, setAvailableVersions] = useState([])
    const [downloadProgress, setDownloadProgress] = useState(null)
    const [isLoadingVersions, setIsLoadingVersions] = useState(false)
    const [pathInEnvironment, setPathInEnvironment] = useState(false)
    const [binPath, setBinPath] = useState('')
    const selectedToolState = appState?.tools?.[selectedTool?.name]
    const { isOpen: isInstallOpen, onOpen: onInstallOpen, onClose: onInstallClose } = useDisclosure()
    const { isOpen: isPathOpen, onOpen: onPathOpen, onClose: onPathClose } = useDisclosure()
    const { isOpen: isSettingsOpen, onOpen: onSettingsOpen, onClose: onSettingsClose } = useDisclosure()
    const { isOpen: isConfigOpen, onOpen: onConfigOpen, onClose: onConfigClose } = useDisclosure()
    
    // 代理设置状态
    const [proxyEnabled, setProxyEnabled] = useState(false)
    const [proxyHost, setProxyHost] = useState('')
    const [proxyPort, setProxyPort] = useState('')
    const [proxyUsername, setProxyUsername] = useState('')
    const [proxyPassword, setProxyPassword] = useState('')
    
    // 镜像配置状态
    const [configTool, setConfigTool] = useState(null)
    const [mirrors, setMirrors] = useState({})
    const [selectedMirror, setSelectedMirror] = useState('official')
    const [editingMirror, setEditingMirror] = useState(null)
    const [newMirrorName, setNewMirrorName] = useState('')
    const [newMirrorUrl, setNewMirrorUrl] = useState('')

    useEffect(() => {
        loadData()
        loadProxyConfig()
        
        // 监听下载进度事件
        let unsubscribe
        const setupEventListener = () => {
            if (window.runtime && window.runtime.EventsOnMultiple) {
                unsubscribe = EventsOn('download-progress', (data) => {
                    if (data.toolName === selectedTool?.name) {
                        setDownloadProgress(data.progress)
                    }
                })
            } else {
                // 如果运行时还没准备好，延迟设置
                setTimeout(setupEventListener, 1000)
            }
        }
        setupEventListener()
        
        return () => {
            if (unsubscribe) unsubscribe()
        }
    }, [selectedTool])
    
    // 加载代理配置
    const loadProxyConfig = async () => {
        try {
            // 等待Wails运行时初始化
            if (!window.go || !window.go.main || !window.go.main.App) {
                console.log('代理配置加载：等待Wails运行时初始化...')
                await new Promise(resolve => setTimeout(resolve, 1000))
                if (!window.go || !window.go.main || !window.go.main.App) {
                    throw new Error('Wails运行时未能正确初始化')
                }
            }
            
            const config = await window.go.main.App.GetProxyConfig()
            setProxyEnabled(config.enabled || false)
            setProxyHost(config.host || '')
            setProxyPort(config.port || '')
            setProxyUsername(config.username || '')
            setProxyPassword(config.password || '')
        } catch (error) {
            console.error('加载代理配置失败:', error)
        }
    }
    
    // 保存代理配置
    const saveProxyConfig = async () => {
        try {
            const config = {
                enabled: proxyEnabled,
                host: proxyHost,
                port: proxyPort,
                username: proxyUsername,
                password: proxyPassword
            }
            await window.go.main.App.SetProxyConfig(config)
            console.log('代理配置已保存')
        } catch (error) {
            console.error('保存代理配置失败:', error)
        }
    }
    
    // 打开镜像配置弹框
    const handleConfigOpen = async (tool) => {
        try {
            setConfigTool(tool)
            const mirrorsData = await GetMirrors(tool.name)
            setMirrors(mirrorsData || { official: '' })
            setSelectedMirror('official')
            onConfigOpen()
        } catch (error) {
            console.error('获取镜像配置失败:', error)
            addToast({
                title: '错误',
                description: '获取镜像配置失败',
                color: 'danger',
                timeout: 3000
            })
        }
    }
    
    // 保存镜像配置
    const handleSaveMirrors = async () => {
        try {
            await UpdateMirrors(configTool.name, mirrors)
            addToast({
                title: '成功',
                description: '镜像配置已保存',
                color: 'success',
                timeout: 3000
            })
            onConfigClose()
        } catch (error) {
            console.error('保存镜像配置失败:', error)
            addToast({
                title: '错误',
                description: error || '保存镜像配置失败',
                color: 'danger',
                timeout: 3000
            })
        }
    }
    
    // 添加新镜像
    const handleAddMirror = () => {
        if (!newMirrorName || !newMirrorUrl) {
            addToast({
                title: '错误',
                description: '请填写镜像名称和地址',
                color: 'danger',
                timeout: 3000
            })
            return
        }
        
        if (mirrors[newMirrorName]) {
            addToast({
                title: '错误',
                description: '镜像名称已存在',
                color: 'danger',
                timeout: 3000
            })
            return
        }
        
        setMirrors(prev => ({
            ...prev,
            [newMirrorName]: newMirrorUrl
        }))
        setNewMirrorName('')
        setNewMirrorUrl('')
    }
    
    // 删除镜像
    const handleDeleteMirror = (mirrorName) => {
        if (mirrorName === 'official') {
            addToast({
                title: '错误',
                description: 'official镜像不能删除',
                color: 'danger',
                timeout: 3000
            })
            return
        }
        
        const newMirrors = { ...mirrors }
        delete newMirrors[mirrorName]
        setMirrors(newMirrors)
    }
    
    // 编辑镜像
    const handleEditMirror = (mirrorName) => {
        if (mirrorName === 'official') {
            addToast({
                title: '错误',
                description: 'official镜像不能编辑',
                color: 'danger',
                timeout: 3000
            })
            return
        }
        
        setEditingMirror(mirrorName)
        setNewMirrorName(mirrorName)
        setNewMirrorUrl(mirrors[mirrorName])
    }
    
    // 保存编辑的镜像
    const handleSaveEditMirror = () => {
        if (!newMirrorName || !newMirrorUrl) {
            addToast({
                title: '错误',
                description: '请填写镜像名称和地址',
                color: 'danger',
                timeout: 3000
            })
            return
        }
        
        const newMirrors = { ...mirrors }
        if (editingMirror !== newMirrorName) {
            delete newMirrors[editingMirror]
        }
        newMirrors[newMirrorName] = newMirrorUrl
        
        setMirrors(newMirrors)
        setEditingMirror(null)
        setNewMirrorName('')
        setNewMirrorUrl('')
    }
    
    // 取消编辑
    const handleCancelEdit = () => {
        setEditingMirror(null)
        setNewMirrorName('')
        setNewMirrorUrl('')
    }

    // 当选择的工具发生变化时，自动获取该工具的版本信息
    useEffect(() => {
        if (selectedTool) {
            handleFetchVersions(selectedTool.name)
        }
    }, [selectedTool])

    const loadData = async () => {
        try {
            setIsLoading(true)
            
            // 等待Wails运行时初始化
            if (!window.go || !window.go.main || !window.go.main.App) {
                console.log('等待Wails运行时初始化...')
                await new Promise(resolve => setTimeout(resolve, 1000))
                if (!window.go || !window.go.main || !window.go.main.App) {
                    throw new Error('Wails运行时未能正确初始化')
                }
            }
            
            const [toolsData, stateData, pathStatus, binPathData] = await Promise.all([
                GetTools(),
                GetAppState(),
                CheckPathEnvironment(),
                GetBinPath()
            ])
            setTools(toolsData || [])
            setAppState(stateData || { tools: {} })
            setPathInEnvironment(pathStatus)
            setBinPath(binPathData || '')
            
            // 单独检查管理员权限，避免影响其他功能
            try {
                const adminCheck = await CheckAdminPrivilege()
                if (adminCheck && !adminCheck.isAdmin) {
                    addToast({
                        title: '权限提醒',
                        description: adminCheck.message,
                        color: 'warning',
                        timeout: 8000
                    })
                }
            } catch (adminError) {
                console.warn('权限检查失败:', adminError)
            }
            
            if (toolsData && toolsData.length > 0 && !selectedTool) {
                setSelectedTool(toolsData[0])
            }
        } catch (error) {
            console.error('Failed to load data:', error)
        } finally {
            setIsLoading(false)
        }
    }

    const handleInstall = async () => {
        if (!selectedTool || !installVersion) return
        if (selectedTool.name === 'go' && !installArchitecture) return
        
        try {
            setIsInstalling(true)
            setDownloadProgress(null)
            
            // 统一调用InstallVersion，传递工具信息、架构参数和镜像参数
            const architecture = selectedTool.name === 'go' && installArchitecture ? installArchitecture : ''
            console.log('architecture', architecture, installVersion, 'mirror', selectedMirror)
            await InstallVersion(selectedTool.name, installVersion, architecture, selectedMirror)
            
            await loadData()
            onInstallClose()
            setInstallVersion('')
            setInstallArchitecture('')
            setAvailableVersions([])
            setDownloadProgress(null)
        } catch (error) {
            console.error('Installation failed:', error)
            // 显示错误toast提示
            addToast({
                title: '安装失败',
                description: error || '安装失败，请重试',
                color: 'danger',
                timeout: 3000
            })
        } finally {
            setIsInstalling(false)
            setDownloadProgress(null)
        }
    }

    const handleFetchVersions = async () => {
        const targetTool = selectedTool?.name
        console.log('targetTool', targetTool)
        if (!targetTool) return
        
        try {
            setIsLoadingVersions(true)
            // 调用后端通用API获取版本列表
            const versions = await GetAvailableVersions(targetTool)
            console.log(versions);
            setAvailableVersions(versions || [])
        } catch (error) {
            console.error('Failed to fetch versions:', error)
            setAvailableVersions([])
        } finally {
            setIsLoadingVersions(false)
        }
    }

    const handleSwitch = async (version) => {
        if (!selectedTool) return
        
        try {
            await SwitchVersion(selectedTool.name, version)
            await loadData()
            addToast({
                title: '切换成功',
                description: `已成功切换到 ${selectedTool.displayName} v${version}`,
                color: 'success',
                timeout: 3000
            })
        } catch (error) {
            console.error('Switch failed:', error)
            addToast({
                title: '切换失败',
                description: error || '切换版本失败，请重试',
                color: 'danger',
                timeout: 3000
            })
        }
    }

    const handleUninstall = async (version) => {
        if (!selectedTool) return
        
        try {
            await UninstallVersion(selectedTool.name, version)
            await loadData()
            addToast({
                title: '卸载成功',
                description: `已成功卸载 ${selectedTool.displayName} v${version}`,
                color: 'success',
                timeout: 3000
            })
        } catch (error) {
            console.error('Uninstall failed:', error)
            addToast({
                title: '卸载失败',
                description: error || '卸载版本失败，请重试',
                color: 'danger',
                timeout: 3000
            })
        }
    }

    // 停用版本处理函数
    const handleDeactivate = async () => {
        if (!selectedTool) return
        
        try {
            await DeactivateVersion(selectedTool.name)
            await loadData()
            addToast({
                title: '停用成功',
                description: `已成功停用 ${selectedTool.displayName}`,
                color: 'success',
                timeout: 3000
            })
        } catch (error) {
            console.error('Deactivate failed:', error)
            addToast({
                title: '停用失败',
                description: error || '停用版本失败，请重试',
                color: 'danger',
                timeout: 3000
            })
        }
    }

    // 取消下载处理函数
    const handleCancelDownload = async () => {
        if (!selectedTool || !isInstalling) return
        
        try {
            await CancelDownload(selectedTool.name)
            setIsInstalling(false)
            setDownloadProgress(null)
            addToast({
                title: '下载已取消',
                description: `${selectedTool.displayName} 的下载已被取消`,
                color: 'warning',
                timeout: 3000
            })
        } catch (error) {
            console.error('Cancel download failed:', error)
            addToast({
                title: '取消失败',
                description: error || '取消下载失败，请重试',
                color: 'danger',
                timeout: 3000
            })
        }
    }

    // 打开安装弹框时加载镜像配置
    const handleInstallOpen = async () => {
        try {
            if (selectedTool) {
                const mirrorsData = await GetMirrors(selectedTool.name)
                setMirrors(mirrorsData || { official: '' })
                setSelectedMirror('official')
            }
            onInstallOpen()
        } catch (error) {
            console.error('获取镜像配置失败:', error)
            setMirrors({ official: '' })
            setSelectedMirror('official')
            onInstallOpen()
        }
    }
    
    // 修改关闭安装弹框的处理函数
    const handleInstallClose = () => {
        if (isInstalling) {
            // 如果正在安装，则取消下载
            handleCancelDownload()
        } else {
            // 如果没有在安装，则直接关闭
            onInstallClose()
            setInstallVersion('')
            setInstallArchitecture('')
            setAvailableVersions([])
            setDownloadProgress(null)
            setMirrors({})
            setSelectedMirror('official')
        }
    }

    const minimizeWindow = () => {
        window.runtime.WindowMinimise()
    }

    const maximizeWindow = () => {
        window.runtime.WindowToggleMaximise()
    }

    const closeWindow = () => {
        window.runtime.Quit()
    }

    const copyBinPath = () => {
        navigator.clipboard.writeText(binPath)
    }

    const handleAddToPath = async () => {
        try {
            await AddToPath()
            const pathStatus = await CheckPathEnvironment()
            setPathInEnvironment(pathStatus)
        } catch (error) {
            console.error('Failed to add to PATH:', error)
        }
    }

    const handleRemoveFromPath = async () => {
        try {
            await RemoveFromPath()
            const pathStatus = await CheckPathEnvironment()
            setPathInEnvironment(pathStatus)
        } catch (error) {
            console.error('Failed to remove from PATH:', error)
        }
    }

    if (isLoading) {
        return (
            <div className="flex items-center justify-center h-screen bg-white">
                <div className="text-center">
                    <Spinner size="lg" />
                    <p className="mt-4 text-gray-600">加载中...</p>
                </div>
            </div>
        )
    }

    return (
        <HeroUIProvider>
            <ToastProvider />
            <div className="h-screen bg-white flex flex-col">
            {/* 标题栏 */}
            <div className="flex items-center justify-between bg-gray-100 border-b border-gray-200 px-4 py-2 select-none" style={{ '--wails-draggable': 'drag' }}>
                <div className="flex items-center space-x-2">
                    <div className="w-6 h-6 rounded bg-white/80 shadow-sm flex items-center justify-center">
                        <span className="text-xs font-bold bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 bg-clip-text text-transparent">P</span>
                    </div>
                    <span className="font-medium text-gray-800">PickLand</span>
                </div>
                <div className="flex items-center space-x-2" style={{ '--wails-draggable': 'no-drag' }}>
                    <Button
                        size="sm"
                        variant="flat"
                        color="primary"
                        startContent={<Settings className="w-4 h-4" />}
                        onPress={onPathOpen}
                    >
                        配置 PATH
                    </Button>
                    <Button
                        isIconOnly
                        size="sm"
                        variant="light"
                        onPress={minimizeWindow}
                        className="hover:bg-gray-200"
                    >
                        <Minus className="w-4 h-4" />
                    </Button>
                    <Button
                        isIconOnly
                        size="sm"
                        variant="light"
                        onPress={maximizeWindow}
                        className="hover:bg-gray-200"
                    >
                        <Square className="w-4 h-4" />
                    </Button>
                    <Button
                        isIconOnly
                        size="sm"
                        variant="light"
                        onPress={closeWindow}
                        className="hover:bg-red-100 hover:text-red-600"
                    >
                        <X className="w-4 h-4" />
                    </Button>
                </div>
            </div>

            {/* 主内容区域 */}
            <div className="flex flex-1 overflow-hidden">
                {/* 左侧工具栏 */}
                <Sidebar 
                    tools={tools}
                    appState={appState}
                    selectedTool={selectedTool}
                    onToolSelect={setSelectedTool}
                    onSettingsOpen={onSettingsOpen}
                />

                {/* 右侧详情区域 */}
                <ToolDetail 
                    selectedTool={selectedTool}
                    selectedToolState={selectedToolState}
                    onInstallOpen={handleInstallOpen}
                    onSwitch={handleSwitch}
                    onUninstall={handleUninstall}
                    onDeactivate={handleDeactivate}
                    onConfigOpen={handleConfigOpen}
                />
            </div>

            {/* 安装版本模态框 */}
            <Modal isOpen={isInstallOpen} onClose={handleInstallClose} isDismissable={false}>
                <ModalContent>
                    <ModalHeader>安装 {selectedTool?.displayName}</ModalHeader>
                    <ModalBody>
                        <div className="space-y-4">
                            {!isInstalling ? (
                                <>
                                    {/* 架构选择 - 仅对Go工具显示 */}
                                    {selectedTool?.name === 'go' && (
                                        <div>
                                            <Select
                                                label="选择架构"
                                                placeholder="请选择架构"
                                                selectedKeys={installArchitecture ? [installArchitecture] : []}
                                                onSelectionChange={(keys) => setInstallArchitecture(Array.from(keys)[0] || '')}
                                                className="w-full"
                                            >
                                                <SelectItem key="amd64" value="amd64">
                                                    amd64 (64位)
                                                </SelectItem>
                                                <SelectItem key="386" value="386">
                                                    386 (32位)
                                                </SelectItem>
                                            </Select>
                                        </div>
                                    )}
                                    
                                    {/* 镜像选择 */}
                                    <div>
                                        <Select
                                            label="选择镜像"
                                            placeholder="请选择镜像"
                                            selectedKeys={selectedMirror ? [selectedMirror] : ['official']}
                                            onSelectionChange={(keys) => setSelectedMirror(Array.from(keys)[0] || 'official')}
                                            className="w-full"
                                        >
                                            {Object.keys(mirrors).map((mirrorName) => (
                                                <SelectItem key={mirrorName} value={mirrorName}>
                                                    {mirrorName === 'official' ? 'Official (官方)' : mirrorName}
                                                </SelectItem>
                                            ))}
                                        </Select>
                                    </div>
                                    
                                    <div>
                                        <div className="flex items-center justify-between mb-2">
                                            <label className="block text-sm font-medium text-gray-600">
                                                选择版本
                                            </label>
                                            <Button 
                                                size="sm" 
                                                variant="flat" 
                                                color="primary"
                                                isLoading={isLoadingVersions}
                                                onPress={handleFetchVersions}
                                            >
                                                获取版本列表
                                            </Button>
                                        </div>
                                        <Select
                                            label="选择版本"
                                            placeholder="请选择版本"
                                            selectedKeys={installVersion ? [installVersion] : []}
                                            onSelectionChange={(keys) => setInstallVersion(Array.from(keys)[0] || '')}
                                            className="w-full"
                                        >
                                            {/* 显示动态获取的版本列表或默认版本 */}
                                            {(availableVersions.length > 0 ? availableVersions : selectedTool?.versions || []).map((version) => (
                                                <SelectItem key={version} value={version}>
                                                    {version}
                                                </SelectItem>
                                            ))}
                                        </Select>
                                    </div>
                                </>
                            ) : (
                                <div className="space-y-4">
                                    <div className="text-center">
                                        <h4 className="text-lg font-medium mb-2">正在安装 {selectedTool?.name} {installVersion}</h4>
                                        {downloadProgress && (
                                            <div className="space-y-2">
                                                <div className="text-sm text-gray-600">{downloadProgress.status}</div>
                                                {downloadProgress.total > 0 && (
                                                    <>
                                                        <div className="w-full bg-gray-200 rounded-full h-2">
                                                            <div 
                                                                className="bg-blue-600 h-2 rounded-full transition-all duration-300" 
                                                                style={{ width: `${downloadProgress.percent}%` }}
                                                            ></div>
                                                        </div>
                                                        <div className="flex justify-between text-xs text-gray-500">
                                                            <span>{downloadProgress.percent.toFixed(1)}%</span>
                                                            <span>{downloadProgress.speed}</span>
                                                        </div>
                                                        <div className="text-xs text-gray-500">
                                                            {(downloadProgress.downloaded / 1024 / 1024).toFixed(1)} MB / {(downloadProgress.total / 1024 / 1024).toFixed(1)} MB
                                                        </div>
                                                    </>
                                                )}
                                            </div>
                                        )}
                                    </div>
                                </div>
                            )}
                        </div>
                    </ModalBody>
                    <ModalFooter>
                        <Button variant="light" onPress={handleInstallClose}>
                            {isInstalling ? '取消下载' : '取消'}
                        </Button>
                        <Button 
                            color="primary" 
                            onPress={handleInstall}
                            isLoading={isInstalling}
                            isDisabled={!installVersion || (selectedTool?.name === 'go' && !installArchitecture)}
                        >
                            安装
                        </Button>
                    </ModalFooter>
                </ModalContent>
            </Modal>

            {/* PATH 配置模态框 */}
            <Modal isOpen={isPathOpen} onClose={onPathClose} isDismissable={false}>
                <ModalContent>
                    <ModalHeader>PATH 环境变量配置</ModalHeader>
                    <ModalBody>
                        <div className="space-y-4">
                            <div className="bg-gray-50 p-4 rounded-lg">
                                <h3 className="font-medium text-gray-600 mb-2">当前状态</h3>
                                <p className="text-sm">
                                    PATH 环境变量: {pathInEnvironment ? 
                                        <span className="text-green-600 font-medium">已配置</span> : 
                                        <span className="text-red-600 font-medium">未配置</span>
                                    }
                                </p>
                            </div>
                            
                            <div className="bg-gray-50 p-4 rounded-lg">
                                <h3 className="font-medium text-gray-600 mb-2">二进制文件目录</h3>
                                <div className="flex items-center space-x-2">
                                    <Input
                                        value={binPath}
                                        isReadOnly
                                        className="flex-1"
                                    />
                                    <Button size="sm" variant="flat" onPress={copyBinPath}>
                                        复制
                                    </Button>
                                </div>
                            </div>
                        </div>
                    </ModalBody>
                    <ModalFooter>
                        <Button variant="light" onPress={onPathClose}>
                            关闭
                        </Button>
                        {pathInEnvironment ? (
                            <Button color="danger" onPress={handleRemoveFromPath}>
                                从 PATH 中移除
                            </Button>
                        ) : (
                            <Button color="primary" onPress={handleAddToPath}>
                                添加到 PATH
                            </Button>
                        )}
                    </ModalFooter>
                </ModalContent>
            </Modal>

            {/* 设置模态框 */}
            <Modal isOpen={isSettingsOpen} onClose={onSettingsClose} size="2xl" className="max-h-[90vh]" isDismissable={false}>
                <ModalContent className="max-h-[90vh] flex flex-col">
                    <ModalHeader className="flex-shrink-0  text-gray-800">设置</ModalHeader>
                    <ModalBody className="flex-1 overflow-y-auto">
                        <div className="space-y-6">
                            {/* 通用设置 */}
                            <div>
                                <h3 className="text-lg font-semibold text-gray-800 mb-3">通用设置</h3>
                                <div className="space-y-3">
                                    <div className="flex items-center justify-between p-3 bg-gray-50 rounded-lg">
                                        <div>
                                            <h4 className="font-medium text-gray-800">自动检查更新</h4>
                                            <p className="text-sm text-gray-600">启动时自动检查应用更新</p>
                                        </div>
                                        <input type="checkbox" className="w-4 h-4" />
                                    </div>
                                    <div className="flex items-center justify-between p-3 bg-gray-50 rounded-lg">
                                        <div>
                                            <h4 className="font-medium text-gray-800">下载镜像源</h4>
                                            <p className="text-sm text-gray-600">选择下载镜像源以提高下载速度</p>
                                        </div>
                                        <Select
                                            placeholder="选择镜像源"
                                            defaultSelectedKeys={["official"]}
                                            className="w-32"
                                            size="sm"
                                        >
                                            <SelectItem key="official" value="official">
                                                官方源
                                            </SelectItem>
                                            <SelectItem key="mirror" value="mirror">
                                                国内镜像
                                            </SelectItem>
                                        </Select>
                                    </div>
                                    <div className="p-3 bg-gray-50 rounded-lg">
                                        <div className="flex items-center justify-between mb-3">
                                            <div>
                                                <h4 className="font-medium text-gray-800">系统代理</h4>
                                                <p className="text-sm text-gray-600">配置HTTP代理以提高下载速度</p>
                                            </div>
                                            <input 
                                                type="checkbox" 
                                                className="w-4 h-4" 
                                                checked={proxyEnabled}
                                                onChange={(e) => setProxyEnabled(e.target.checked)}
                                            />
                                        </div>
                                        {proxyEnabled && (
                                            <div className="space-y-3 mt-3 pt-3 border-t border-gray-200">
                                                <div className="grid grid-cols-2 gap-3">
                                                    <Input
                                                        label="代理主机"
                                                        placeholder="例如: 127.0.0.1"
                                                        value={proxyHost}
                                                        onChange={(e) => setProxyHost(e.target.value)}
                                                        size="sm"
                                                    />
                                                    <Input
                                                        label="端口"
                                                        placeholder="例如: 7890"
                                                        value={proxyPort}
                                                        onChange={(e) => setProxyPort(e.target.value)}
                                                        size="sm"
                                                    />
                                                </div>
                                                <div className="grid grid-cols-2 gap-3">
                                                    <Input
                                                        label="用户名 (可选)"
                                                        placeholder="代理用户名"
                                                        value={proxyUsername}
                                                        onChange={(e) => setProxyUsername(e.target.value)}
                                                        size="sm"
                                                    />
                                                    <Input
                                                        label="密码 (可选)"
                                                        placeholder="代理密码"
                                                        type="password"
                                                        value={proxyPassword}
                                                        onChange={(e) => setProxyPassword(e.target.value)}
                                                        size="sm"
                                                    />
                                                </div>
                                            </div>
                                        )}
                                    </div>
                                </div>
                            </div>

                            {/* PATH 环境变量 */}
                            <div>
                                <h3 className="text-lg font-semibold text-gray-800 mb-3">PATH 环境变量</h3>
                                <div className="space-y-3">
                                    <div className="p-3 bg-gray-50 rounded-lg">
                                        <h4 className="font-medium text-gray-800 mb-2">当前状态</h4>
                                        <p className="text-sm">
                                            {pathInEnvironment ? 
                                                <span className="text-green-600">✓ 已添加到 PATH 环境变量</span> : 
                                                <span className="text-red-600">✗ 未添加到 PATH 环境变量</span>
                                            }
                                        </p>
                                    </div>
                                    <div className="p-3 bg-gray-50 rounded-lg">
                                        <h4 className="font-medium text-gray-800 mb-2">二进制文件目录</h4>
                                        <p className="text-sm font-mono bg-white p-2 rounded border text-gray-800">{binPath}</p>
                                    </div>
                                </div>
                            </div>

                            {/* 关于 */}
                            <div>
                                <h3 className="text-lg font-semibold text-gray-800 mb-3">关于</h3>
                                <div className="space-y-3">
                                    <div className="p-3 bg-gray-50 rounded-lg">
                                        <h4 className="font-medium text-gray-800 mb-2">应用版本</h4>
                                        <p className="text-sm text-gray-700">PickLand v1.0.0</p>
                                    </div>
                                    <div className="p-3 bg-gray-50 rounded-lg">
                                        <h4 className="font-medium text-gray-800 mb-2">构建时间</h4>
                                        <p className="text-sm text-gray-700">2024-01-01 12:00:00</p>
                                    </div>
                                </div>
                            </div>
                        </div>
                    </ModalBody>
                    <ModalFooter className="flex-shrink-0">
                        <Button color="primary" onPress={() => {
                            saveProxyConfig()
                            onSettingsClose()
                        }}>
                            确定
                        </Button>
                    </ModalFooter>
                </ModalContent>
            </Modal>
            
            {/* 镜像配置弹框 */}
            <Modal isOpen={isConfigOpen} onClose={onConfigClose} size="2xl">
                <ModalContent>
                    <ModalHeader>配置 {configTool?.displayName} 镜像</ModalHeader>
                    <ModalBody>
                        <div className="space-y-4">
                            {/* 镜像列表 */}
                            <div>
                                <h4 className="text-lg font-medium mb-3">镜像列表</h4>
                                <Table aria-label="镜像配置表格">
                                    <TableHeader>
                                        <TableColumn>镜像名称</TableColumn>
                                        <TableColumn>镜像地址</TableColumn>
                                        <TableColumn>操作</TableColumn>
                                    </TableHeader>
                                    <TableBody>
                                        {Object.entries(mirrors).map(([name, url]) => (
                                            <TableRow key={name}>
                                                <TableCell>
                                                    <span className={name === 'official' ? 'font-semibold text-blue-600' : ''}>
                                                        {name === 'official' ? 'Official (官方)' : name}
                                                    </span>
                                                </TableCell>
                                                <TableCell>
                                                    <span className="font-mono text-sm">{url || '默认地址'}</span>
                                                </TableCell>
                                                <TableCell>
                                                    <div className="flex space-x-2">
                                                        {name !== 'official' && (
                                                            <>
                                                                <Button
                                                                    size="sm"
                                                                    variant="flat"
                                                                    color="primary"
                                                                    startContent={<Edit className="w-3 h-3" />}
                                                                    onPress={() => handleEditMirror(name)}
                                                                >
                                                                    编辑
                                                                </Button>
                                                                <Button
                                                                    size="sm"
                                                                    variant="flat"
                                                                    color="danger"
                                                                    startContent={<Trash2 className="w-3 h-3" />}
                                                                    onPress={() => handleDeleteMirror(name)}
                                                                >
                                                                    删除
                                                                </Button>
                                                            </>
                                                        )}
                                                        {name === 'official' && (
                                                            <span className="text-sm text-gray-500">不可编辑</span>
                                                        )}
                                                    </div>
                                                </TableCell>
                                            </TableRow>
                                        ))}
                                    </TableBody>
                                </Table>
                            </div>
                            
                            {/* 添加/编辑镜像 */}
                            <div className="border-t pt-4">
                                <h4 className="text-lg font-medium mb-3">
                                    {editingMirror ? '编辑镜像' : '添加新镜像'}
                                </h4>
                                <div className="grid grid-cols-2 gap-4">
                                    <Input
                                        label="镜像名称"
                                        placeholder="输入镜像名称"
                                        value={newMirrorName}
                                        onValueChange={setNewMirrorName}
                                        disabled={editingMirror === 'official'}
                                    />
                                    <Input
                                        label="镜像地址"
                                        placeholder="输入镜像地址"
                                        value={newMirrorUrl}
                                        onValueChange={setNewMirrorUrl}
                                    />
                                </div>
                                <div className="flex space-x-2 mt-3">
                                    {editingMirror ? (
                                        <>
                                            <Button
                                                color="primary"
                                                startContent={<Plus className="w-4 h-4" />}
                                                onPress={handleSaveEditMirror}
                                            >
                                                保存
                                            </Button>
                                            <Button
                                                variant="flat"
                                                onPress={handleCancelEdit}
                                            >
                                                取消
                                            </Button>
                                        </>
                                    ) : (
                                        <Button
                                            color="primary"
                                            startContent={<Plus className="w-4 h-4" />}
                                            onPress={handleAddMirror}
                                        >
                                            添加镜像
                                        </Button>
                                    )}
                                </div>
                            </div>
                        </div>
                    </ModalBody>
                    <ModalFooter>
                        <Button variant="light" onPress={onConfigClose}>
                            取消
                        </Button>
                        <Button color="primary" onPress={handleSaveMirrors}>
                            保存配置
                        </Button>
                    </ModalFooter>
                </ModalContent>
            </Modal>
            </div>
        </HeroUIProvider>
    )
}

export default App
