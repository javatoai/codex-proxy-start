<p align="center">
  <img src="assets/proxy-start-128.png" width="84" alt="Codex Proxy Start 图标">
</p>

<h1 align="center">Codex Proxy Start</h1>

<p align="center"><strong>让 Codex 单独走代理，<br>一键启动，无需修改系统代理。</strong></p>

<p align="center">
  <a href="https://github.com/javatoai/codex-proxy-start/releases/latest"><img alt="最新版本" src="https://img.shields.io/github/v/release/javatoai/codex-proxy-start?label=Release&amp;color=2865df"></a>
  <a href="https://github.com/javatoai/codex-proxy-start/releases"><img alt="累计下载量" src="https://img.shields.io/github/downloads/javatoai/codex-proxy-start/total?label=Downloads&amp;color=128053"></a>
  <img alt="Windows x64 和 macOS" src="https://img.shields.io/badge/Windows_x64_%C2%B7_macOS-34445A">
</p>

<p align="center">
  <a href="docs/assets/CodexProxyStart-Promo.mp4"><img src="docs/assets/video-preview.png" width="800" alt="观看 15 秒演示，了解如何设置代理端口、测试连通性并启动 Codex"></a>
</p>

<p align="center">
  <a href="docs/assets/CodexProxyStart-Promo.mp4">观看 15 秒演示</a> ·
  <a href="docs/assets/CodexProxyStart-Promo.mp4?raw=1">下载视频（MP4）</a>
</p>

## 下载最新版

| 安装包 | 安装方式 |
| --- | --- |
| [Windows&nbsp;x64](https://github.com/javatoai/codex-proxy-start/releases/latest/download/CodexProxyStart.exe) | 双击运行 EXE |
| [macOS](https://github.com/javatoai/codex-proxy-start/releases/latest/download/CodexProxyStart.dmg) | 拖入「应用程序」 |

macOS 的 DMG 安装包支持 Apple Silicon 和 Intel，使用临时签名。首次打开和升级步骤见 [macOS 说明](docs/MACOS.md)。

## 核心功能

<table>
  <thead>
    <tr><th width="112">功能</th><th>使用说明</th></tr>
  </thead>
  <tbody>
    <tr><td>一键启动</td><td>用现有的本地代理启动 Codex 桌面端。</td></tr>
    <tr><td>自动检测</td><td>每次启动或重启前，先通过代理访问 <code>chatgpt.com</code>。重启前检测失败，原来的 Codex 会继续运行。</td></tr>
    <tr><td>独立代理</td><td>只给启动的 Codex 设置代理，其他应用继续使用各自的网络设置。</td></tr>
    <tr><td>状态管理</td><td>点击圆圈刷新状态。关闭启动器后，Codex 继续运行。要退出 Codex，请点「停止」。</td></tr>
    <tr><td>配置记忆</td><td>端口保存一次即可。换了端口，保存后点「重启」应用新设置。</td></tr>
    <tr><td>跨平台</td><td>Windows 和 macOS 的操作步骤相同。</td></tr>
  </tbody>
</table>

## 用本地代理启动 Codex

### 1. 准备 Codex 和代理

先安装包含 Codex 的 [OpenAI 桌面客户端](https://chatgpt.com/download/)，再启动 Clash 或其他本地代理客户端。

在代理客户端里找到 **HTTP 端口**或**混合端口**。启动器连接 `127.0.0.1` 上无需认证的 HTTP 代理。下图以默认端口 `7897` 为例，请按你的实际配置填写。

### 2. 测试并保存端口

打开右上角的设置，填入端口，点击「测试连通性」。看到绿色的「可通过代理访问 ChatGPT」后，点击「保存」。

<img src="docs/assets/codex-settings.png" width="460" alt="设置窗口，示例端口 7897 已通过 ChatGPT 连通性测试">

### 3. 启动或重启

Codex 尚未运行时点「启动」。如果已经从桌面打开了 Codex，点「重启」让新进程使用保存的代理。

<img src="docs/assets/codex-running.png" width="460" alt="Codex 已启动，可以重启或停止">

「已启动」表示检测到了 Codex 进程。要确认实际会话可用，可以在 Codex 中发一条消息，查看能否收到回复。

## 常见问题

**提示「无法连通，请查看端口号是否正确」怎么办？**

检查代理客户端是否正在运行、端口是否填对，再到设置中点击「测试连通性」。如果本地端口可连接但测试仍失败，检查当前代理节点和规则能否访问 `chatgpt.com`。

**提示「未找到」怎么办？**

确认当前用户已安装 Codex 桌面端，然后点击首页圆圈重新扫描。Windows 通过 `OpenAI.Codex` 安装包识别应用。macOS 支持 `Codex.app` 和沿用 `com.openai.codex` 标识的 `ChatGPT.app`。

**测试通过了，为什么 Codex 里的请求仍然超时？**

如果 Codex 在设置代理前就已打开，请点「重启」。随后在 Codex 中发一条消息，同时查看代理客户端的连接记录。启动器出现错误时，点击「详情」查看具体原因。

<details>
<summary>检查 Codex 的启动参数</summary>

`--check` 会显示发现路径、运行状态、保存的端口和代理参数识别结果。

**Windows** 在 EXE 所在目录运行

```powershell
.\CodexProxyStart.exe --check | ConvertFrom-Json
```

**macOS** 在终端中运行

```sh
"/Applications/Codex Proxy Start.app/Contents/MacOS/proxy-start" --check
```

| `Proxy.Kind` | 含义 |
| --- | --- |
| `explicit` | 检测到显式代理，地址见 `Proxy.Address` |
| `unspecified` | 启动参数未指定代理，实际路由还可能受环境变量、系统代理或 TUN 影响 |
| `unknown` | 参数无法读取或识别结果有冲突 |

</details>

<details>
<summary>升级与开发文档</summary>

升级后可继续使用已保存的端口。安装包与各版说明见 [GitHub Releases](https://github.com/javatoai/codex-proxy-start/releases)。

- [源码构建和测试](docs/BUILD.md)
- [架构说明](docs/ARCHITECTURE.md)
- [验证记录](docs/VERIFICATION.md)
- [更新日志](CHANGELOG.md)
- [第三方许可](LICENSE-THIRD-PARTY.md)

</details>
