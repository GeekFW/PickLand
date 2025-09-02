import { Card, CardBody, Button, Chip, Divider } from '@heroui/react'
import { Download, Trash2, RotateCcw, ExternalLink, Power, Settings } from 'lucide-react'
import 'devicon/devicon.min.css'
import { useState, useEffect } from 'react'

function ToolDetail({ 
    selectedTool, 
    selectedToolState, 
    onInstallOpen, 
    onSwitch, 
    onUninstall,
    onDeactivate,
    onConfigOpen 
}) {
    // 动画状态管理
    const [isVisible, setIsVisible] = useState(false)
    const [currentTool, setCurrentTool] = useState(selectedTool)

    // 处理工具切换动画
    useEffect(() => {
        if (selectedTool !== currentTool) {
            setIsVisible(false)
            const timer = setTimeout(() => {
                setCurrentTool(selectedTool)
                setIsVisible(true)
            }, 150) // 淡出时间
            return () => clearTimeout(timer)
        } else {
            setIsVisible(true)
        }
    }, [selectedTool, currentTool])
    // 获取工具图标
    const getToolIcon = (toolName) => {
        const iconMap = {
            'go': 'devicon-go-original-wordmark',
            'node': 'devicon-nodejs-plain',
            'python': 'devicon-python-plain',
            'rust': 'devicon-rust-plain',
            'git': 'devicon-git-plain'
        }
        const iconClass = iconMap[toolName] || 'devicon-devicon-plain'
        return <i className={`${iconClass} text-3xl`}></i>
    }

    if (!currentTool) {
        return (
            <div className="flex-1 p-6 overflow-auto">
                <div className="flex items-center justify-center h-full text-gray-500">
                    <p>请选择一个开发工具</p>
                </div>
            </div>
        )
    }

    return (
        <div className="flex-1 p-6 overflow-auto">
            <div 
                className={`max-w-4xl transition-all duration-300 ease-in-out transform ${
                    isVisible ? 'opacity-100 translate-y-0' : 'opacity-0 translate-y-4'
                }`}
                key={currentTool?.name} // 使用key确保重新渲染
            >
                {/* 工具信息头部 */}
                <div className="flex items-start justify-between mb-6">
                    <div className="flex items-center space-x-4">
                        <div className="text-gray-600">
                            {getToolIcon(currentTool.name)}
                        </div>
                        <div>
                            <h1 className="text-2xl font-bold text-gray-900">{currentTool.displayName}</h1>
                            <p className="text-gray-600 mt-1">{currentTool.description}</p>
                            <div className="flex items-center space-x-4 mt-2">
                                <a 
                                    href={currentTool.website} 
                                    target="_blank" 
                                    rel="noopener noreferrer"
                                    className="flex items-center space-x-1 text-blue-600 hover:text-blue-800 text-sm"
                                >
                                    <ExternalLink className="w-4 h-4" />
                                    <span>官方网站</span>
                                </a>
                                <Chip 
                                    size="sm" 
                                    color={selectedToolState?.current ? "success" : "default"}
                                    variant="flat"
                                >
                                    {selectedToolState?.current ? `当前: v${selectedToolState.current}` : '未安装'}
                                </Chip>
                            </div>
                        </div>
                </div>
                <div className="flex space-x-2">
                    <Button
                        color="default"
                        variant="flat"
                        startContent={<Settings className="w-4 h-4" />}
                        onPress={() => onConfigOpen && onConfigOpen(selectedTool)}
                    >
                        配置
                    </Button>
                    <Button
                        color="primary"
                        startContent={<Download className="w-4 h-4" />}
                        onPress={onInstallOpen}
                    >
                        安装版本
                    </Button>
                </div>
                </div>

                <Divider className="my-6" />

                {/* 已安装版本 */}
                <div className="mb-8">
                    <h2 className="text-lg font-semibold mb-4">已安装版本</h2>
                    {selectedToolState?.installed && selectedToolState.installed.length > 0 ? (
                        <div className="grid gap-3">
                            {selectedToolState.installed.map((version) => (
                                <Card key={version} className="bg-gray-50">
                                    <CardBody className="p-4">
                                        <div className="flex items-center justify-between">
                                            <div className="flex items-center space-x-3">
                                                <span className="font-mono text-sm bg-white px-2 py-1 rounded border">
                                                    v{version}
                                                </span>
                                                {selectedToolState.current === version && (
                                                    <Chip size="sm" color="success" variant="flat">
                                                        当前版本
                                                    </Chip>
                                                )}
                                            </div>
                                            <div className="flex items-center space-x-2">
                                                {selectedToolState.current !== version && (
                                                    <Button
                                                        size="sm"
                                                        color="primary"
                                                        variant="flat"
                                                        startContent={<RotateCcw className="w-3 h-3" />}
                                                        onPress={() => onSwitch(version)}
                                                    >
                                                        切换
                                                    </Button>
                                                )}
                                                {selectedToolState.current === version ? (
                                                    <Button
                                                        size="sm"
                                                        color="warning"
                                                        variant="flat"
                                                        startContent={<Power className="w-3 h-3" />}
                                                        onPress={onDeactivate}
                                                    >
                                                        停用
                                                    </Button>
                                                ) : (
                                                    <Button
                                                        size="sm"
                                                        color="danger"
                                                        variant="flat"
                                                        startContent={<Trash2 className="w-3 h-3" />}
                                                        onPress={() => onUninstall(version)}
                                                    >
                                                        卸载
                                                    </Button>
                                                )}
                                            </div>
                                        </div>
                                    </CardBody>
                                </Card>
                            ))}
                        </div>
                    ) : (
                        <div className="text-center py-8 text-gray-500">
                            <p>暂无已安装版本</p>
                            <p className="text-sm mt-1">点击上方"安装版本"按钮开始安装</p>
                        </div>
                    )}
                </div>

                <Divider className="my-6" />

                {/* 可用版本 */}
                <div>
                    <div className="flex items-center justify-between mb-4">
                        <h2 className="text-lg font-semibold">可用版本</h2>
                    </div>
                    {currentTool.versions && currentTool.versions.length > 0 ? (
                        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-3">
                            {currentTool.versions.slice(0, 12).map((version) => {
                                const isInstalled = selectedToolState?.installed?.includes(version)
                                const isCurrent = selectedToolState?.current === version
                                return (
                                    <Card 
                                        key={version} 
                                        className={`cursor-pointer transition-all ${
                                            isInstalled ? 'bg-green-50 border-green-200' : 'bg-white hover:bg-gray-50'
                                        }`}
                                    >
                                        <CardBody className="p-3">
                                            <div className="flex items-center justify-between">
                                                <span className="font-mono text-sm">v{version}</span>
                                                <div className="flex items-center space-x-1">
                                                    {isCurrent && (
                                                        <Chip size="sm" color="success" variant="flat">
                                                            当前
                                                        </Chip>
                                                    )}
                                                    {isInstalled && !isCurrent && (
                                                        <Chip size="sm" color="default" variant="flat">
                                                            已安装
                                                        </Chip>
                                                    )}
                                                </div>
                                            </div>
                                        </CardBody>
                                    </Card>
                                )
                            })}
                        </div>
                    ) : (
                        <div className="text-center py-8 text-gray-500">
                            <p>暂无可用版本</p>
                        </div>
                    )}
                </div>
            </div>
        </div>
    )
}

export default ToolDetail