# Codex Proxy Start

<img src="assets/proxy-start-128.png" alt="Codex Proxy Start 图标" width="80" height="80">

**用你已有的本地代理，一键启动 Codex 桌面端。**

Codex Proxy Start 是面向 Windows 和 macOS 的独立启动器。填一次本地 HTTP 代理端口，就可以用该代理启动或重启 Codex，也可以在同一个窗口查看运行状态和停止 Codex。

## 下载

| 平台 | 下载 | 安装方式 |
| --- | --- | --- |
| Windows x64 | [CodexProxyStart.exe](https://github.com/javatoai/codex-proxy-start/releases/latest/download/CodexProxyStart.exe) | 下载后双击运行 |
| macOS（Apple Silicon 和 Intel） | [CodexProxyStart.dmg](https://github.com/javatoai/codex-proxy-start/releases/latest/download/CodexProxyStart.dmg) | 打开 DMG，把 `Codex Proxy Start.app` 拖入「应用程序」 |

版本记录见 [GitHub Releases](https://github.com/javatoai/codex-proxy-start/releases)。macOS 安装包使用临时签名，安装和升级细节见 [macOS 说明](docs/MACOS.md)。

## 用代理启动 Codex 桌面端

1. **准备 Codex。** Windows 会扫描当前用户的 `OpenAI.Codex` 安装包。macOS 支持独立的 `Codex.app`，也支持沿用 `com.openai.codex` 标识的 `ChatGPT.app`。首次安装可前往 [OpenAI 桌面客户端下载页](https://chatgpt.com/download/)。
2. **启动本地代理。** 在 Clash 或你使用的代理客户端里查看 **HTTP 端口**或**混合端口**。启动器使用 `127.0.0.1` 上的无认证 HTTP 代理，默认端口是 `7897`，以你的实际端口为准。
3. **测试并保存端口。** 打开 Codex Proxy Start，点右上角齿轮并填写端口。「测试连通性」会用当前输入的端口访问 `chatgpt.com`，因此可以先测试，再点「保存」。
4. **启动 Codex。** Codex 尚未运行时点「启动」。如果已经从桌面打开了 Codex，或者刚换过端口，点「重启」应用该端口。在 Codex 里发一条消息，确认实际会话能收到回复。

首页圆圈显示 Codex 的运行状态，点击可刷新和重新扫描。「已启动」表示启动器检测到了 Codex 进程。每次启动或重启 Codex 前，启动器都会通过已保存的代理端口向 `chatgpt.com` 发起一次 HTTPS 测试。测试失败时会提示「无法连通，请查看端口号是否正确」。如果是重启，正在运行的 Codex 会继续工作。

再次打开 Codex Proxy Start 会将已有窗口恢复到前台。点 Windows 的 `×` 或 macOS 的红色关闭按钮会退出启动器，已打开的 Codex 会继续运行。要结束 Codex，请点首页的「停止」。

## 排查 Codex 启动问题

- **显示「未找到」**。确认桌面客户端已安装。macOS 可将应用放在「应用程序」中。安装后点首页圆圈重新扫描。
- **测试连通性失败**。如果提示本机端口不可连接，检查代理是否启动，以及设置端口是否与代理客户端的 HTTP 或混合端口一致。如果端口可连接，但 HTTPS 请求失败，查看代理规则和节点是否能访问 `chatgpt.com`。
- **Codex 已启动，但请求超时**。先检查 Codex 的代理参数，再从 Codex 发送一条消息，同时查看代理客户端的连接记录。修改代理端口后，点「重启」应用新设置。
- **停止或重启时报错**。点启动器里的「详情」查看具体错误。

### 检查 Codex 的代理参数

`--check` 可检查 Codex 的发现路径、运行状态、保存的端口和代理参数识别结果。

```powershell
# Windows，在 EXE 所在目录运行
.\CodexProxyStart.exe --check | ConvertFrom-Json
```

```sh
# macOS，应用位于「应用程序」时运行
"/Applications/Codex Proxy Start.app/Contents/MacOS/proxy-start" --check
```

`Proxy.Kind` 为 `explicit` 时，`Proxy.Address` 显示识别到的显式代理地址。`unspecified` 表示启动参数里没有发现显式代理，实际路由还可能受环境变量、系统代理或 TUN 影响。`unknown` 表示参数无法读取或证据有冲突。

## 升级与开发

升级后可继续使用原来保存的代理端口。macOS 从旧的 `Proxy Start.app` 升级时，先退出旧启动器，把新的 `Codex Proxy Start.app` 拖入「应用程序」，再将旧应用移到废纸篓。

- [源码构建和测试](docs/BUILD.md)
- [架构说明](docs/ARCHITECTURE.md)
- [验证记录](docs/VERIFICATION.md)
- [更新日志](CHANGELOG.md)
- [第三方许可](LICENSE-THIRD-PARTY.md)
