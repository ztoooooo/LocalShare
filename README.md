# LocalShare

😮 局域网文件共享工具 —— 一个单窗口桌面应用，启动后即可在局域网内通过浏览器分享与接收文件。

基于 [Wails v2](https://wails.io/)（Go + 原生 TypeScript/Vite）构建，打包产物为单个可执行文件，无需安装运行环境。

## 功能特性

- **单文件交付**：Windows 为单个 `LocalShare.exe`，Linux 为单个可直接运行的二进制，双击即用
- **单窗口管理**：端口选择、共享目录选择、一键启停，全部在桌面窗口内完成
- **访客浏览与下载**：同一局域网设备通过浏览器访问，支持文件下载、文件夹自动打包为 zip 流式下载
- **访客上传开关**：管理端可控制访客是否允许上传，默认关闭
- **可选访问令牌**：开启后访问地址携带 `?access=xxxx` 令牌，由服务端中间件强制校验；令牌可随时刷新、仅保存在内存中
- **二维码与多网卡地址**：自动枚举局域网 IP，生成二维码方便手机扫码访问
- **拖拽上传 / 目录管理**：管理端支持添加文件、整个文件夹，支持删除与清空
- **Liquid Glass 风格界面**：CSS 轻量复刻玻璃质感（背景模糊、动态高光、细腻动效），无重型 UI 依赖

## 目录结构

```
LocalShare/
├── app.go                # Wails 绑定方法（桌面端调用的 Go 接口）
├── main.go               # 程序入口与窗口配置
├── helpers.go            # 辅助函数
├── internal/
│   ├── share/            # 配置、令牌、网络、文件存储
│   └── server/           # HTTP 服务（鉴权中间件、列表、上传、下载/zip）
├── frontend/             # 桌面端界面（Vite + 原生 TS，Liquid Glass 风格）
├── webclient/            # 浏览器访客端（自包含单文件，go:embed 内嵌）
└── wails.json
```

## 环境要求

- Go ≥ 1.26
- Node.js ≥ 18（含 npm）
- Wails CLI v2：`go install github.com/wailsapp/wails/v2/cmd/wails@latest`
- Linux 额外需要 WebKit2GTK 依赖：

```bash
# Debian / Ubuntu
sudo apt install libgtk-3-dev libwebkit2gtk-4.1-dev libayatana-appindicator3-dev librsvg2-dev
```

## 构建

### Windows

```bash
wails build -clean -webview2 embed
```

产物位于 `build/bin/LocalShare.exe`，内嵌 WebView2 Loader，未安装 WebView2 的机器也可运行。

### Linux

```bash
wails build -clean
```

产物位于 `build/bin/localshare`，赋予执行权限后直接运行：

```bash
chmod +x build/bin/localshare
./build/bin/localshare
```

## 使用说明

1. 启动应用，设置开放端口（默认 `18081`）与共享目录（默认可执行文件同级的 `localShareData` 目录）
2. 按需开启「访问令牌」与「允许访客上传」，点击启动
3. 手机或其他设备扫描二维码，或在浏览器打开窗口中显示的地址
   - 未开启令牌：`http://<局域网IP>:<端口>/`
   - 开启令牌：`http://<局域网IP>:<端口>/?access=<令牌>`
4. 访客可浏览、下载；开启上传后可向共享目录上传文件（重名自动追加序号）

## 配置与数据

- 配置文件 `config.json` 与可执行文件同级，保存端口、共享目录、令牌开关、上传开关
- 访问令牌仅存于内存，重启后自动重新生成，不落盘
- 共享文件存放在所选共享目录中，应用不会修改该目录之外的任何文件

## 技术说明

- 桌面端与浏览器端的静态资源均通过 Go `embed.FS` 内嵌，发布时只有一个二进制
- 令牌校验在 HTTP 中间件统一拦截页面、API、下载与 zip 请求
- 文件夹下载使用 `archive/zip` 流式打包，不产生临时文件
- 所有文件操作经过路径清洗，防止目录穿越
