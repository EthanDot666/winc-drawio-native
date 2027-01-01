# Native Diagrams

**1.0.1 维护版**：用户已接受 Windows Winc 0.4.0 上的 0.30.3 作为 1.0.0 基础；本次按审核反馈调整文件关联、XML 输入边界和数据访问披露，功能冻结。官网原版反向打开使用独立合成样例验证；原 VS Code 扩展以及后续 Winc 版本未专项验收。

纯原生 Winc 标签页绘图编辑器，兼容基本 diagrams.net XML 图纸。支持普通/压缩
.drawio、.dio、.drawio.xml 和带可编辑图纸模型的 .drawio.svg/.drawio.png。
独立实现，不嵌入 diagrams.net 网页、Electron、WebView 或独立浏览器。

提供 58 项图形库（含步骤、纸带、卡片、标注、尖角标注、参与者、数据存储、OR/AND、单向/双向粗箭头、普通/纵向/横向容器、列表和列表项）和搜索、拖绘与选择、基本连接线、图层和组合、对齐分布、旋转翻转、
基本文本格式与富文本预览、自定义颜色和不透明度、四种通用图形独立黄色控制点、网格/纸张/背景、兼容容器折叠/展开、已验证列表行重排/尺寸/安全删除、页面复制
排序和撤销重做。复杂图纸不保证完全保真。参见 [完整功能说明和截图](https://github.com/EthanDot666/winc-native-diagrams)。

原生 Go helper 通过 Winc 的 stdio 画布和暂存文件协议运行。Windows/Linux
x64 与 ARM64 版本由项目源代码生成。Winc 0.4.0 正式版使用 Release 的 x64
合并安装 ZIP；官方插件市场中的社区代码插件需要高于 0.4.0 的正式版本。
本目录目前是市场注册准备，不表示已经注册或通过审核。普通 `*.svg` 不再与本插件关联，保留 Winc 正常文本/宿主打开方式；本插件仅为可编辑图纸 `.drawio.svg` 提供绘图和【打开方式 → Open SVG (Image Preview)】预览。旧手动默认关联可在 Winc 重置。

## Winc 0.4.408 外观适配（v1.0.3 候选）

正式稳定版 Winc 0.4.408 通过 `winc/initialize.appearance` 和 `winc/appearanceChanged` 提供真实实时配色与界面字号。跟随 Winc 时优先使用已校验的宿主值，打开的多标签可实时切换。半透明颜色在宿主背景上合成不透明工作区。宿主的 `appearance.font` 是编辑器字体，并未提供 UI 字体家族及字重；仍使用旧的限定读取界面字体设置或系统回退，不将编辑器字体误用为界面字体。有有效宿主配色时不读取主题文件或查询系统主题；旧 Winc 0.4.0 继续使用原有只读回退。手动设置仍优先，画纸及图纸数据、导出不改动。保持已验收布局；尚未独立实测真实桌面 GUI。

## 数据与权限
- **Winc 协议：** 清单声明 `file` 和两个限定程序路径的进程权限，用于启动插件自带 `drawio-native.exe` 或 `drawio-native`。读取 Winc 为打开图纸或主动选择的 `.drawio.svg` 预览提供的暂存快照（显式 Reload 同理），将 RGBA 画布和保存结果写入 Winc 提供的暂存路径，正式提交图纸由 Winc 管理。打开模型、有限撤销历史、帧缓冲存于内存，不另建文档数据库。
- **只读外观：** 仅按当前工作目录 `<Winc 数据根>/plugins/dot.drawio-native`、其 `bin` 或 `.winc-bin` 内的可执行文件和该安装目录的 `plugin.json`（64 KiB 上限）核实插件 ID 与数据根。跟随开启时读取确切 `<Winc 数据根>/config.json`（1 MiB 上限），仅解析 `theme`、`lightTheme`、`darkTheme`、`ui.font`、`ui.size`、`ui.fontWeight`。无有效实时宿主配色且跟随主题时，若选中自定义主题，只读取对应 `themes/<id>.json`（128 KiB 上限），使用 `base`、`dark`、`colors.frame/card/popup/text/textMuted/accent/accentFill/error`。为解析这些字段会读取有限的整个文件，但不持久化、不记录原配置。不扫描配置目录、不写入主题或配置，拒绝符号链接和重解析点穿越。自动外观使用 `WINC_THEME` 环境变量，Windows 读取 `HKCU\Software\Microsoft\Windows\CurrentVersion\Themes\Personalize` 下的 `AppsUseLightTheme` 外观值。
- **本地字体：** 跟随界面字体只解析配置的家族或明确指定的绝对本地 `.ttf`、`.otf`、`.ttc`、`.otc` 字体文件，候选须为已验证路径下的普通文件（单文件不超过 128 MiB），文件及字体 face 数量均有上限。Windows 枚举 `HKCU` 和 `HKLM` 中 `SOFTWARE\Microsoft\Windows NT\CurrentVersion\Fonts` 键的已安装字体数值元数据，筛选指定家族，打开注册的绝对文件或 `%WINDIR%/Fonts` 下匹配文件。Linux 如存在 `/usr/bin/fc-match`，可选地直接调用该固定程序通过本地 fontconfig 解析所选家族（一秒超时、不使用 shell、不接受图纸传入的命令字符串）；不可用或不匹配时回退。图纸文字另外尝试固定本机字体 `%WINDIR%/Fonts/msyh.ttc`、`simsun.ttc`、`segoeui.ttf`（Windows）或 `/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc`、`/usr/share/fonts/truetype/wqy/wqy-zenhei.ttc`、`/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf`（Linux），以及内置 Go 字体。若 `WINDIR` 不可用，则使用固定 Windows 回退目录 `C:\Windows`。不下载字体，helper 不任意扫描字体目录。
- **便笺本（Scratchpad）：** 只有用户主动添加选区才会将允许的条目名及选中图形（可能包含原始标签文字和内部连线）写入同一已验证数据根下的本地明文 JSON `dot.drawio-native-data/scratchpad.json`。在同目录使用 `scratchpad.lock` 及独立临时文件安全更新。最多 32 条目、单项 100 个单元（含连线）/128 KiB、总序列化大小 1 MiB。无法核实数据根则仅保存在会话内存。不自动捕获完整图纸；【在此图表中】图形类型模板不持久化。请只将有意长期本地留存的选区放入便笺本。
- **主动导出：** 独立于 Winc 的暂存另存为，导出面板要求提供源文件所在本地目录中的新文件名和相应扩展名。在同目录唯一临时文件生成图像，以硬链接方式在目标不存在时发布并清理自己的临时文件；不支持远程路径/任意路径或覆盖，不支持硬链接的文件系统等情况安全拒绝。可编辑图像可能含隐藏/未选中图形，不是脱敏。
- **不对外传输：** 无联网、云同步、遥测、外部服务器、浏览器或 shell 命令，图纸不向外部服务发送。上述固定本地 `fc-match` 为可选字体解析例外，并非 shell 或不限范围的进程授权。未知样式仍保留在源模型，不可靠图片导出拒绝。


作者 Ethan Dot，项目许可证 LicenseRef-MITNC-1.0；第三方原许可证及声明见
licenses/。draw.io 是 draw.io Ltd 的注册商标；本项目独立开发，与该公司及
Winc 官方无关联或背书。

已验证的基础通用图形及直线粗箭头可另存为内嵌完整多页 XML 的可编辑 PNG/SVG；复杂样式、几何、复杂内联富文本仍保守拒绝。

已验证直属图形的旋转/镜像、独立与局部组透明度支持可编辑图像导出，超限和复杂样式拒绝。

无选择时【导出】页支持图形/整张纸范围、透明背景、边距；只影响标签页图像保存，不修改源模型。

同层基础图形/内部连线支持当前标签内复制/剪切/粘贴，新 ID、路径点、撤销重做，保护或复杂选择拒绝。

小型单行源 XML 输入框（有效 UTF-8、最多 10,000 个 Unicode 标量值且不超过 16 KiB、无控制字符；初始内容和提交替换均须满足，超限拒绝而非截断）；其他原生单行输入框同样要求有效 UTF-8、最多 10,000 个 Unicode 标量值且无控制字符。干净标签显式校验重载，普通换行及整标签 B/I/U/S、颜色、字号、对齐的 SVG/PNG 导出；复杂内联标记保留源文件，拒绝不可靠图片导出。不做实时 XML 同步，详见完整 README。

最终功能冻结候选 v0.26：选区图像、可见多层、简单直属组/容器及规范列表。所有可编辑图像含完整多页/隐藏/未选中内容，非脱敏；仅 .drawio.svg/.drawio.png。官网实际反向已验，Windows Winc GUI 和原版 VS Code 待验。

0.29.0 验收候选增加通用/高级/基本/箭头/流程图分类，新增 25 个已验证常用原生图形，便笺本选区本地持久化与当前页样式复用；不宣称完整 stencil。Ctrl+左键拖动平移、Shift+滚轮横向。导出栏按真实界面字体换行和滚动。详情见 [路线图](https://github.com/EthanDot666/winc-native-diagrams/blob/main/ROADMAP.md)。

0.30.0 验收候选新增标准矩形可编辑表格（1–12 行列）、有限开放手绘路径及安全横纵流/树布局。该历史候选为最后一轮有限功能开发，随后进行了真实反馈修复；复杂表格、自定义 stencil、完整排版及联网生成不支持。
