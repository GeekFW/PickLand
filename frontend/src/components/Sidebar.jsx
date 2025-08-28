import { Card, CardBody, Chip } from '@heroui/react'
import { Settings } from 'lucide-react'
import 'devicon/devicon.min.css'

function Sidebar({ tools, appState, selectedTool, onToolSelect, onSettingsOpen }) {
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
        return <i className={`${iconClass} text-2xl`}></i>
    }

    return (
        <div className="flex flex-col w-xs max-w-sm bg-white/50 border-r border-gray-200 p-4">
            <h2 className="text-lg font-semibold mb-4">开发工具</h2>
            <div className="space-y-2 flex-1">
                {tools.map((tool) => {
                    const toolState = appState?.tools?.[tool.name]
                    const isActive = selectedTool?.name === tool.name
                    return (
                        <Card
                            key={tool.name}
                            isPressable
                            isHoverable
                            className={`w-full cursor-pointer transition-all ${
                                isActive ? 'bg-blue-50 border-blue-300' : 'bg-gray-50 hover:bg-gray-100'
                            }`}
                            onPress={() => onToolSelect(tool)}
                        >
                            <CardBody className="p-3">
                                <div className="flex items-center justify-between">
                                    <div className="flex items-center space-x-3">
                                        <div className="text-gray-600">
                                            {getToolIcon(tool.name)}
                                        </div>
                                        <div>
                                            <h3 className="font-medium">{tool.displayName}</h3>
                                            <p className="text-sm text-gray-500">
                                                {toolState?.current ? `v${toolState.current}` : '未安装'}
                                            </p>
                                        </div>
                                    </div>
                                    {toolState?.current && (
                                        <Chip size="sm" color="success" variant="flat">
                                            已激活
                                        </Chip>
                                    )}
                                </div>
                            </CardBody>
                        </Card>
                    )
                })}
            </div>
            
            {/* 设置卡片 */}
            <div className="mt-4">
                <Card
                    isPressable
                    isHoverable
                    className="w-full cursor-pointer transition-all bg-gray-50 hover:bg-gray-100"
                    onPress={onSettingsOpen}
                >
                    <CardBody className="p-3">
                        <div className="flex items-center space-x-3">
                            <Settings className="w-5 h-5 text-gray-600" />
                            <div>
                                <h3 className="font-medium">设置</h3>
                                <p className="text-sm text-gray-500">应用配置</p>
                            </div>
                        </div>
                    </CardBody>
                </Card>
            </div>
        </div>
    )
}

export default Sidebar