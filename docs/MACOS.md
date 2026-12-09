# macOS

支持配置本地代理并启动 Codex 桌面端，界面固定浅色。

Codex 从 `/Applications`、用户 Applications 和 Spotlight 索引发现，必须匹配 `com.openai.codex` 及真实应用包可执行入口。每次启动重新解析位置。打开启动器和点击圆圈刷新仅观察；只有显式点击停止 / 重启时才按身份校验后的进程执行终止，启动和重启前都会通过已保存的代理端口对 chatgpt.com 发起一次 HTTPS 连通性测试。

本机 HTTP 端口默认 7897。启动器将 Chromium 代理参数和代理环境变量传给新启动的 Codex 进程。没有 Keychain、强制代理或驱动依赖。

现有进程通过真实路径、PID 和创建时间识别。启动参数来自 KERN_PROCARGS2，只解析 argv，不读取环境变量。无法读取时显示未知；未发现显式参数不代表实际未使用代理。

在 macOS 使用 `bash scripts/pack-macos.sh` 或 `scripts/pack-macos.ps1` 生成 `CodexProxyStart.dmg`，同时支持 Apple Silicon 和 Intel。DMG 内包含 `Codex Proxy Start.app` 与 Applications 入口。脚本检查应用名称、双架构、临时签名、磁盘映像完整性及挂载后内容。GitHub Release 的 DMG 由 macOS 构建机生成。

从旧版升级时，退出旧启动器，将 `Codex Proxy Start.app` 拖入「应用程序」，再将旧的 `Proxy Start.app` 移到废纸篓。设置继续保存在 `~/Library/Application Support/Proxy Start/settings.json`。点击新版的红色关闭按钮即可退出启动器。

本地临时签名不等于 Developer ID 签名或公证；真实 Mac GUI 和 Codex 代理流量仍需实机验证。
