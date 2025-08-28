import { useState, useEffect } from 'react'
import { Button, Spinner, Modal, ModalContent, ModalHeader, ModalBody, ModalFooter, useDisclosure, Input, Select, SelectItem } from '@heroui/react'
import { Minus, Square, X, Settings } from 'lucide-react'
import { GetTools, GetAppState, InstallVersion, SwitchVersion, UninstallVersion, CheckPathEnvironment, GetBinPath, AddToPath, RemoveFromPath, GetAvailableVersions, GetDownloadProgress } from '../wailsjs/go/main/App'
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

    useEffect(() => {
        loadData()
        
        // 监听下载进度事件
        const unsubscribe = EventsOn('download-progress', (data) => {
            if (data.toolName === selectedTool?.name) {
                setDownloadProgress(data.progress)
            }
        })
        
        return () => {
            if (unsubscribe) unsubscribe()
        }
    }, [selectedTool])

    // 当选择的工具发生变化时，自动获取该工具的版本信息
    useEffect(() => {
        if (selectedTool) {
            handleFetchVersions(selectedTool.name)
        }
    }, [selectedTool])

    const loadData = async () => {
        try {
            setIsLoading(true)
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
            
            // 统一调用InstallVersion，传递工具信息和架构参数
            const architectures = selectedTool.name === 'go' && installArchitecture ? [installArchitecture] : []
            await InstallVersion(selectedTool.name, installVersion, architectures)
            
            await loadData()
            onInstallClose()
            setInstallVersion('')
            setInstallArchitecture('')
            setAvailableVersions([])
            setDownloadProgress(null)
        } catch (error) {
            console.error('Installation failed:', error)
            alert(`安装失败: ${error.message || error}`)
        } finally {
            setIsInstalling(false)
            setDownloadProgress(null)
        }
    }

    const handleFetchVersions = async (toolName = null) => {
        const targetTool = toolName || selectedTool?.name
        if (!targetTool) return
        
        try {
            setIsLoadingVersions(true)
            // 调用后端通用API获取版本列表
            const versions = await GetAvailableVersions(targetTool)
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
        } catch (error) {
            console.error('Switch failed:', error)
        }
    }

    const handleUninstall = async (version) => {
        if (!selectedTool) return
        
        try {
            await UninstallVersion(selectedTool.name, version)
            await loadData()
        } catch (error) {
            console.error('Uninstall failed:', error)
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
                    onInstallOpen={onInstallOpen}
                    onSwitch={handleSwitch}
                    onUninstall={handleUninstall}
                />
            </div>

            {/* 安装版本模态框 */}
            <Modal isOpen={isInstallOpen} onClose={onInstallClose}>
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
                                    
                                    <div>
                                        <div className="flex items-center justify-between mb-2">
                                            <label className="block text-sm font-medium text-gray-600">
                                                选择版本
                                            </label>
                                            {selectedTool?.name === 'go' && (
                                                <Button 
                                                    size="sm" 
                                                    variant="flat" 
                                                    color="primary"
                                                    isLoading={isLoadingVersions}
                                                    onPress={handleFetchVersions}
                                                >
                                                    获取版本列表
                                                </Button>
                                            )}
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
                        <Button variant="light" onPress={onInstallClose}>
                            取消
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
            <Modal isOpen={isPathOpen} onClose={onPathClose}>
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
            <Modal isOpen={isSettingsOpen} onClose={onSettingsClose} size="2xl" className="max-h-[90vh]">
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
                        <Button color="primary" onPress={onSettingsClose}>
                            确定
                        </Button>
                    </ModalFooter>
                </ModalContent>
            </Modal>
        </div>
    )
}

export default App
