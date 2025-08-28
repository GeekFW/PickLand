# PickLand: 通用开发工具版本管理程序设计文档

## 1. 概述

`PickLand` 是一个使用 Wails + React + Vite 构建的桌面应用程序，旨在为开发者提供一个统一、高效的多版本开发工具管理方案。它借鉴了 `nvm-windows` 的设计思想，通过软链接（Symbolic Link）实现工具版本的快速切换，并提供一个简洁的图形化界面进行操作。

本项目旨在解决开发者在不同项目中需要使用不同版本开发工具（如 Go, Node.js, Python）时，手动切换环境繁琐且容易出错的问题。

## 2. 功能需求

根据用户需求，`PickLand` 将实现以下核心功能：

1.  **通用版本切换模型**:
    *   支持多种开发工具，默认集成 Go, Node.js, Python。
    *   通过 JSON 配置文件，用户可以轻松扩展支持新的工具。

2.  **统一的 PATH 管理**:
    *   所有通过 `PickLand` 安装的工具，其可执行文件将被统一管理。
    *   程序将在 `%APPDATA%/.pickland/.bin` 目录下创建当前激活版本工具的软链接。
    *   用户只需将 `%APPDATA%/.pickland/.bin` 这一个路径添加到系统 `PATH` 环境变量中，即可在任何命令行环境中使用当前激活的工具版本。

3.  **独立的工具下载目录**:
    *   所有下载的工具包将按 `工具名称/版本号` 的结构存放在用户配置的特定目录下（例如 `%APPDATA%/.pickland/tools`）。
    *   这种结构便于版本管理和清理。

4.  **核心版本管理能力**:
    *   **查看工具列表**: 展示所有已配置支持的工具。
    *   **查看版本列表**: 展示某个工具已安装的所有版本和可供下载的远程版本。
    *   **安装版本**: 从配置的下载源下载并解压指定版本的工具。
    *   **卸载版本**: 删除已下载的某个工具版本。
    *   **切换版本**: 更改当前全局激活的工具版本，通过更新软链接实现。

5.  **元数据持久化**:
    *   所有工具的配置信息、已安装版本列表、当前激活版本等元数据，都将以 JSON 文件的形式存储在程序的数据目录中（例如 `%APPDATA%/.pickland/metadata`）。

## 3. 技术选型

*   **后端**: Go + Wails v2
*   **前端**: React + Vite + HeroUI
*   **核心机制**: Windows 软链接 (Symbolic Link)

## 4. 架构设计

### 4.1. 目录结构

```
%APPDATA%/.pickland/
├── .bin/               # 存放当前激活版本工具的软链接
│   ├── go.exe
│   ├── node.exe
│   └── python.exe
├── tools/              # 存放所有下载的工具包
│   ├── go/
│   │   ├── 1.18.3/
│   │   └── 1.19.1/
│   ├── node/
│   │   ├── 16.15.1/
│   │   └── 18.7.0/
│   └── python/
│       ├── 3.9.13/
│       └── 3.10.6/
└── metadata/           # 存放元数据
    ├── tools.json      # 工具配置文件
    └── state.json      # 程序状态（已安装版本，当前版本等）
```

### 4.2. 数据模型 (JSON)

#### `tools.json` (工具配置)

此文件定义了 `PickLand` 支持的工具及其相关信息。

```json
[
  {
    "name": "go",
    "displayName": "Go",
    "downloadUrlTemplate": "https://golang.google.cn/dl/go{{version}}.windows-{{arch}}.zip",
    "mirrorUrlTemplate": "https://golang.google.cn/dl/go{{version}}.windows-{{arch}}.zip",
    "website": "https://golang.org/",
    "binaries": ["bin/go.exe"]
  },
  {
    "name": "node",
    "displayName": "Node.js",
    "downloadUrlTemplate": "https://nodejs.org/dist/v{{version}}/node-v{{version}}-win-{{arch}}.zip",
    "mirrorUrlTemplate": "https://npmmirror.com/mirrors/node/v{{version}}/node-v{{version}}-win-{{arch}}.zip",
    "website": "https://nodejs.org/",
    "binaries": ["node.exe", "npm.cmd", "npx.cmd"]
  },
  {
    "name": "python",
    "displayName": "Python",
    "downloadUrlTemplate": "https://www.python.org/ftp/python/{{version}}/python-{{version}}-embed-{{arch}}.zip",
    "mirrorUrlTemplate": "https://registry.npmmirror.com/-/binary/python/{{version}}/python-{{version}}-embed-{{arch}}.zip",
    "website": "https://www.python.org/",
    "binaries": ["python.exe"]
  }
]
```

*   `name`: 工具的唯一标识符。
*   `displayName`: 在 UI 中显示的名称。
*   `downloadUrlTemplate`: 官方下载地址模板。`{{version}}` 和 `{{arch}}` 是占位符。
*   `mirrorUrlTemplate`: 镜像下载地址模板。
*   `website`: 工具官网。
*   `binaries`: 工具包解压后，需要创建软链接的可执行文件相对路径列表。

#### `state.json` (程序状态)

此文件记录了用户的操作和当前环境状态。

```json
{
  "go": {
    "installed": ["1.18.3", "1.19.1"],
    "current": "1.19.1"
  },
  "node": {
    "installed": ["16.15.1"],
    "current": "16.15.1"
  },
  "python": {
    "installed": [],
    "current": null
  },
  "settings": {
    "toolsPath": "%APPDATA%/.pickland/tools",
    "proxy": ""
  }
}
```

### 4.3. 核心流程

#### a. 安装版本

1.  **前端**: 用户选择工具和版本，点击“安装”。
2.  **后端**:
    *   接收到安装请求（工具名，版本号）。
    *   根据 `tools.json` 中的模板和用户选择，拼接下载 URL。
    *   下载工具包（zip 文件）到临时目录。
    *   将 zip 文件解压到 `settings.toolsPath/<tool_name>/<version>` 目录下。
    *   更新 `state.json`，将新版本添加到对应工具的 `installed` 列表中。
3.  **前端**: 刷新界面，显示新安装的版本。

#### b. 切换版本

1.  **前端**: 用户在已安装版本列表中选择一个版本，点击“切换”。
2.  **后端**:
    *   接收到切换请求（工具名，版本号）。
    *   定位到 `%APPDATA%/.pickland/.bin` 目录。
    *   根据 `tools.json` 中该工具的 `binaries` 列表，执行以下操作：
        *   删除旧的软链接（例如 `go.exe`）。
        *   创建新的软链接，指向新版本的可执行文件（例如，从 `%APPDATA%/.pickland/tools/go/1.19.1/bin/go.exe` 链接到 `%APPDATA%/.pickland/.bin/go.exe`）。
    *   更新 `state.json`，修改对应工具的 `current` 值为新版本号。
3.  **前端**: 刷新界面，高亮显示当前激活的版本。

#### c. 首次运行

1.  程序启动时检查 `%APPDATA%/.pickland/.bin` 是否已在系统 `PATH` 中。
2.  如果不在，提示用户需要手动添加，并提供一键复制路径的功能。
3.  检查所需目录和文件是否存在，如果不存在则自动创建。

## 5. 实现步骤

1.  **【完成】编写项目设计文档和实施计划**
2.  **【待办】使用 Wails + React + Vite 初始化项目脚手架**
    *   运行 `wails init -n pickland -t react-vite`。
    *   安装 `heroui` 依赖。
3.  **【待办】实现后端核心逻辑 (Go)**
    *   定义 `Tool` 和 `State` 结构体。
    *   实现 JSON 文件的读取和写入。
    *   实现文件下载、解压功能。
    *   实现软链接的创建和删除功能。
    *   实现 `PATH` 检查功能。
    *   将 Go 函数暴露给前端。
4.  **【待办】实现前端界面 (React + HeroUI)**
    *   设计主界面布局，包括工具列表、版本列表、操作按钮。
    *   调用后端函数获取数据并渲染。
    *   实现用户交互逻辑。
5.  **【待办】联调与测试**
    *   完整测试安装、卸载、切换版本的核心流程。
    *   确保在不同 Windows 版本下的兼容性。
6.  **【待办】打包与发布**
    *   使用 `wails build` 命令打包应用程序。