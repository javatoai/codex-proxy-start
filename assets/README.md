# Codex Proxy Start 品牌资源

[`proxy-start-source.png`](proxy-start-source.png) 是品牌图标的源文件。灰蓝圆角底上排列着 Codex 字样、双色握手和 Clash 字样。

窗口和托盘使用 32px PNG，项目首页使用 128px PNG。生成器从同一张图缩放出所有尺寸，保留透明边角并在 PNG 元数据中记录来源。

运行以下命令重新生成图标。

```powershell
go generate ./assets
```

`proxy-start.ico` 包含 16、24、32、48、64、128、256px 条目，供 Windows EXE 与安装快捷方式使用。独立 PNG 提供 16、32、64、128、256、512、1024px；macOS 打包据此生成高分辨率 ICNS。
