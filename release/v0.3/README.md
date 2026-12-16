---
theme: default
themeName: "默认主题"
title: "README"
---

# Z-lib GUI 桌面客户端 (v0.3)

<p align="center">
  <img src="./LOGO.png" alt="Z-lib GUI Logo" width="120" />
</p>

<p align="center">
  <img src="./Z-lib GUI.png" alt="Z-lib GUI Title" height="40" />
</p>

<p align="center">
  <strong>Freedom is not free, Library must be liberated.</strong>
</p>

<p align="center">
  基于 <strong>Wails v2 + Vue 3 + TypeScript + Tailwind CSS</strong> 构建的高颜值、轻量级原生 Z-Library 桌面客户端。<br/>
  底层核心网络检索与 EAPI 解析基于开源 <a href="https://github.com/heartleo/zlib"><strong>heartleo/zlib</strong></a> Go 模块。
</p>

<p align="center">
  <a href="./LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue.svg" alt="License: MIT" /></a>
  <img src="https://img.shields.io/badge/platform-Windows%20%7C%20macOS%20%7C%20Linux-lightgrey.svg" alt="Platform" />
  <img src="https://img.shields.io/badge/release-v0.3-emerald.svg" alt="Release v0.3" />
</p>

---

## 🌟 特性一览 (Features)

- 🚀 **超轻量原生体验**：编译后独立 EXE 仅约 10MB，内存占用极低，冷启动秒开。
- 🎨 **极简现代磨砂 UI**：精致卡片流/列表流排版，支持深色/浅色自适应磨砂玻璃（Glassmorphism）视觉设计。
- 🌐 **智能服务器节点探测**：
  - 支持 **常规首页检测** 与 **深度 EAPI 检测**（`zlib doctor --eapi` 同等能力）。
  - 直观区分节点健康状态（🟢 `healthy`/`challenged` 可用，🔴 `blocked`/`error` 不可用）并展示网络延迟。
  - 支持金黄色高亮展示当前生效服务器，随时切换低延迟节点。
- 🛡️ **全面网络代理支持**：支持配置 HTTP / HTTPS / SOCKS5 代理服务器（IP、端口、鉴权用户名与密码），内置 Google 204 真连接连通性测速。
- 📖 **文献检索与多重过滤**：
  - 关键词极速检索与自动分页，支持首页/尾页智能跳转与输入页码精准直达。
  - 多格式自由过滤（EPUB、PDF、MOBI、AZW3、TXT 等）与全语言筛选。
- 📥 **智能后台下载与额度管理**：
  - 实时显示下载速度（KB/s、MB/s）与动态进度条，支持任务随时取消。
  - 下载完成后支持：**一键投递 Kindle**、**打开文件**、**在系统资源管理器中高亮定位所在文件夹**。
  - 任务记录本地持久化保存，重启应用不丢失，支持一键清空记录。
  - 每日额度即时同步，额度用尽时弹出友好的 Warning 拦截提示，避免死锁或误下无效数据。
- 📮 **官方魔法邮箱一键免翻注册指引**：在登录与设置界面内置官方注册邮箱（`blackbox@z-library.so` / `blackbox@zlib.se`）一键复制卡片，发送空白邮件即可自动创建新账户。
- 🌍 **无死角双语国际化 (i18n)**：全界面支持 **简体中文** 与 **English** 实时切换，支持社区进一步扩充语言包。

---

## 📸 运行环境与使用流程 (Getting Started)

### 1. 下载即用 (绿色免安装)
1. 从 Releases 中下载最新版压缩包解压（或直接进入 `release/v0.3/` 目录）。
2. 双击运行 `zlib-gui.exe`。
3. 默认下载的书籍保存在程序同级目录的 `books/` 文件夹下。

### 2. 首次启动与网络配置
1. **网络测速与节点优选**：
   - 首次启动若未登录，可先点击界面顶部的 **当前服务器：xxx** 进入“服务器节点”测试界面。
   - 点击“常规首页检测”或“深度检测”，系统会自动并发探测官方各可用镜像。
   - 状态为绿色的节点均可使用，建议挑选延时最低的节点点击切换。
2. **代理服务器配置**：
   - 若您处于特殊网络环境或直连节点较少，点击“设置代理服务器”。
   - 支持填写本地代理工具（如 Clash / V2Ray / Sing-box）的 Socks5 或 HTTP 本地监听端口（如 `127.0.0.1:7890`）。
   - 点击“测试代理”，确认返回真连接延迟后点击“保存代理配置”。

### 3. 账号登录 / 免翻注册
1. **已有账号**：
   - 点击右上角“登录”按钮，支持 **账号密码** 登录或直接导入 **Cookie 凭证**。
2. **没有账号？**：
   - 点击登录框底部的 **【注册账号方法】**。
   - 用您的个人邮箱（Gmail、Outlook、Proton 等）向官方魔法邮箱 `blackbox@z-library.so` 或 `blackbox@zlib.se` 发送一封邮件（内容任意或空白）。
   - 数分钟内将收到包含初始登录凭据和个人专属访问域名的官方邮件，回到客户端登录即可。

### 4. 搜索与下载
- 在顶部搜索栏输入书名、作者或 ISBN，按回车或点击放大镜搜索。
- 支持按图书文件格式（EPUB、PDF 等）或书籍语言进行即时过滤。
- 点击卡片右下角的“下载”按钮，可在右上角的下载抽屉中查看实时下载速度与进度。

---

## 🏗️ 项目架构 (Architecture)

本项目采用桌面端原生现代化分层架构：

```
zlib-GUI/
├── app/                      # Wails 桌面客户端工程
│   ├── frontend/             # 前端工程 (Vue 3 + Vite + TypeScript + Tailwind CSS)
│   │   ├── src/
│   │   │   ├── locales/      # 响应式 i18n 多语言架构 (zh-CN.ts, en-US.ts, i18n.ts)
│   │   │   ├── assets/       # 精修裁切 Logo、吉祥物与副标图标资源
│   │   │   └── App.vue       # 主界面、书籍流、卡片、模态框与交互逻辑
│   │   ├── package.json
│   │   └── vite.config.ts
│   ├── app.go                # Wails 后端接口粘合层 (API 封装与双向事件调度)
│   ├── main.go               # 客户端主入口 (窗口尺寸、主题与系统初始化)
│   └── wails.json            # Wails 构建工程配置
├── release/                  # 打包输出发行版目录 (绿色单文件 exe 与相关资源)
├── client.go / eapi*.go ...  # 底层 Z-Library 网络通信与协议封装引擎
├── go.mod / go.sum           # Go 依赖清单
├── LICENSE                   # 开源许可协议 (MIT)
└── README.md                 # 项目详细说明文档
```

---

## 🛠️ 源码构建指南 (Build from Source)

如果您希望自行从源代码编译构建：

### 环境前置要求
1. **Go**: `>= 1.23`（推荐 Go 1.23+ 或 Go 1.25+）
2. **Node.js**: `>= 18.0.0` 及 npm
3. **Wails CLI**: `v2.10.2+`
   ```bash
   go install github.com/wailsapp/wails/v2/cmd/wails@latest
   ```

### 本地开发与调试
```bash
# 进入 app 目录
cd app

# 启动 Wails 本地热重载开发服务器
wails dev
```

### 生产环境打包
```bash
cd app
wails build -clean
```
编译产物将生成在 `app/build/bin/zlib-gui.exe`。

---

## 📄 鸣谢与开源许可证 (Credits & License)

### 核心代码与协议来源
- **核心协议与底层实现**：本项目底层核心文献索引与 EAPI 请求协议基于开源项目 [**heartleo/zlib**](https://github.com/heartleo/zlib) Go 模块（遵循 **MIT License**）。在此向原作者 `heartleo` 的卓越贡献致以诚挚敬意！
- **项目许可**：本项目基于 **MIT License** 开源，详情请参阅项目中的 [LICENSE](./LICENSE) 文件。
- **免责声明**：本项目仅供计算机技术研究、文献检索辅助与个人学术交流使用。本程序不保存、不上传任何电子书数据，请自觉遵守当地相关法律法规。

---

## ⚠️ 防骗警示 (Safety Warning)

> **防骗提示**：网络上存在大量第三方的 Z-Library 镜像站点。请注意：**这些镜像站页面内的捐赠、打赏与赞助渠道资金绝大多数并不会流向原官方团队，而是直接流入私人口袋**！请广大书友务必谨慎鉴别，切勿盲目充值打赏！
