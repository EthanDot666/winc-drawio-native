# Native Diagrams

内嵌于 Winc 的轻量原生绘图编辑器，适用于模块框图、流程图、架构图和常见 draw.io 文件。绘图画布、图形库与属性面板由原生 Go 程序实现，不依赖 Electron、WebView 或独立浏览器。

## 功能

- **绘图与连线：** 通用、高级、基本、箭头和流程图五类共 58 种原生图形，支持中英文搜索、拖放、尺寸与位置调整、连线端点及折点编辑。
- **组织与排版：** 左右栏可拖动调整或收起，支持缩放和平移、对齐分布、图层管理、兼容图形分组、普通图纸多页管理、撤销重做及标签页内受保护的图形复制剪切粘贴。
- **样式与文字：** 填充、线条、透明度、文字格式、基本富文本预览、旋转翻转、网格、纸张及背景。
- **复用与辅助绘图：** 本地便笺本、当前图中图形类型复用、矩形表格（1–12 行列）、有限手绘路径、四种基础水平/垂直流程和树形排列。
- **保存与导出：** 兼容普通或压缩的 `.drawio`、`.dio`、`.drawio.xml`，以及带模型的可编辑 `.drawio.svg`、`.drawio.png`；支持兼容图形的普通 SVG/PNG 导出。

## 安装

社区插件市场提供 Windows/Linux x64 和 ARM64 运行包；支持社区代码插件的 Winc 版本可在 **设置 → 插件 → 浏览（Browse）** 搜索 **Native Diagrams**。Winc 0.4.0 不显示社区代码插件，请下载 [GitHub Releases](https://github.com/EthanDot666/winc-native-diagrams/releases) 的 Windows/Linux x64 合并 ZIP，在 **设置 → 插件 → 添加插件 → ZIP** 安装。启用插件，并批准清单声明的文件访问和自带程序启动权限。

当前正式版为 [v1.0.2](https://github.com/EthanDot666/winc-native-diagrams/releases/tag/v1.0.2)；可选的 [v1.0.3 预览版](https://github.com/EthanDot666/winc-native-diagrams/releases/tag/v1.0.3) 具备 Winc 0.4.408 实时外观协议及旧版本回退。该预览版尚未独立实测真实桌面 GUI 或市场安装。已有 ZIP 安装是否自动迁移至市场更新渠道未验证。

## 快速使用

1. 在工程中新建一个空的 `.drawio` 文件并打开。如果显示为文本，右键选择 **打开方式 → Open draw.io**。
2. 从左侧图形库拖入图形，双击编辑文字，然后在右侧属性面板调整样式或几何尺寸。
3. 拖动图形连接点创建连线；选中连线调整端点或折点。Ctrl+左键拖动平移，Shift+滚轮横向滚动。
4. 通过 Winc 的保存命令保留可编辑图纸。无选区时打开 **导出** 调整图形/纸张范围、透明背景和边距，再选择合适的格式。
5. `.drawio.svg` 右键 **打开方式 → Open SVG (Image Preview)** 可预览上次成功保存的 SVG；保存并刷新后显示变更。普通 `*.svg` 保留 Winc 原有打开方式。

编辑重要图纸前建议保留一份源文件副本。

## 兼容范围

Native Diagrams 实现 diagrams.net 的有界本地功能子集，并非原版编辑器或 VS Code 扩展的完整替代。未知 XML 保留；不支持的图像导出会明确拒绝。复杂图形库、嵌套变换、任意 HTML/CSS 与完整字体整形、复杂表格或布线、在线模板及多人协作不在支持范围内。

- 普通图纸支持多页；保存 `.drawio.svg` 限单页，PNG 可嵌入全部原始页面。可编辑图像可能包含隐藏或未选中的模型数据，不能用于脱敏。
- 原生单行输入仅接受有效 UTF-8、最多 10,000 个 Unicode 标量值且无控制字符，源 XML 编辑框另有 16 KiB 限制。较大或格式化 XML 可在独立文本副本中编辑。
- 工作区配色和界面字体支持跟随或手动设置。预览版使用 0.4.408 宿主实时配色和界面字号，UI 字体家族和字重仍取自限定本地配置或系统回退，不将编辑器字体当作 UI 字体。画纸与图像导出独立于工作区主题。

## 数据与权限

插件本地运行，无联网、遥测或云同步。清单的 `file` 与限定进程权限用于启动自带原生程序，通过 Winc 的暂存机制处理打开的图纸、画布和保存结果；独立导出在本地源文件所在目录新建文件，不覆盖已有文件。

跟随外观时，可读取已核实的 Winc 安装清单、有限 `config.json`（theme、lightTheme、darkTheme、ui.font、ui.size、ui.fontWeight），无实时配色时读取选定的 `themes/<id>.json`。Windows 回退可读取系统主题及已安装字体注册表项，Linux 可选调用固定的 `/usr/bin/fc-match` 解析指定字体家族。不执行任意 shell 命令、不下载字体、不写配置文件。便笺本仅在主动添加时将受限选区（可能含原标签及内部连线）保存为本地明文 `dot.drawio-native-data/scratchpad.json`；如不希望长期保留敏感内容，请勿加入。

## 使用截图与文档

[图形库和画布](https://github.com/EthanDot666/winc-native-diagrams/blob/06ab9ee80d867df3fd0a555008fd23b71bbe50c9/docs/screenshots/shape-library.png) · [连线编辑](https://github.com/EthanDot666/winc-native-diagrams/blob/06ab9ee80d867df3fd0a555008fd23b71bbe50c9/docs/screenshots/connector-controls.png) · [样式控件](https://github.com/EthanDot666/winc-native-diagrams/blob/06ab9ee80d867df3fd0a555008fd23b71bbe50c9/docs/screenshots/style-opacity.png)

截图为合成示例绘图实际原生插件画布，不是完整 Winc 桌面截图。

[详细使用指南](https://github.com/EthanDot666/winc-native-diagrams/blob/main/GUIDE.zh-CN.md) · [兼容性范围](https://github.com/EthanDot666/winc-native-diagrams/blob/main/QUALIFICATION.md) · [更新日志](https://github.com/EthanDot666/winc-native-diagrams/blob/main/plugins/native-diagrams/CHANGELOG.md) · [构建说明](https://github.com/EthanDot666/winc-native-diagrams/blob/main/BUILD.md)

## 许可证

作者 Ethan Dot。项目采用 [MITNC-1.0](https://github.com/EthanDot666/winc-native-diagrams/blob/main/LICENSE) 源代码可用许可证；第三方原许可证及声明见 `licenses/`。Native Diagrams 为独立开发项目，与 Winc 或 draw.io Ltd 无关联或背书。draw.io 是 draw.io Ltd 的注册商标。
