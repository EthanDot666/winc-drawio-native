# Native Diagrams 0.2.2（经典界面预览版）
适配 Winc 0.4.0 正式版（Windows x64 / Linux x64）。插件直接在 Winc 标签页内绘制 RGBA Canvas 并接收 Winc 交互事件；无 Electron、WebView2、网页、Node、Python 运行时或外部图形窗口。使用 Go 编译为独立原生机器码，采用 Winc 的受控文件快照和原子暂存保存协议。

## 安装与操作
1. Winc 设置 → 插件 → 添加插件 → ZIP，选择 winc-native-diagrams-0.2.2.zip。启用插件，并批准启动其自带程序及工作区文件读写（不需要任意进程许可）。
2. 在打开的项目中新建**实际空文件** `demo.drawio`，双击。若打开的是 XML，右键文件 → 打开方式 → Native Diagrams；可设为此扩展名默认打开方式。
3. 左侧通用图形库包含矩形、圆角、椭圆、菱形、便笺、文字、三角与六边形。既可直接从图形库拖放到画布，也可点选后在画布拖绘。选择工具点选图形；Shift 多选、空白处框选、拖动选中的图形；拖右下角控制点改变尺寸。
4. 双击图形（或选中后在右侧文本 → 编辑文字），使用 Winc 原生输入框编辑文本。连接线工具依次点击源图形和目标图形。
5. 顶部工具栏提供撤销、重做、删除、内部复制/粘贴、适应视图、缩放、网格、选择和平移。最左、最右按钮可折叠左右栏。右侧样式面板提供填充、线条色板、线宽及虚线；文本面板支持纯文本、字号、文字颜色；排列面板可精确输入单个普通图形的 X/Y、宽/高。标签中的中键或右键拖动平移，滚轮平移，缩放工具栏缩放；也支持方向键微移（Shift 大步）、V/H/R/O/D/T/A 工具键。Winc 本身快捷键优先，删除等按键不送入 Canvas 时使用按钮。
6. 底部页签可直接切换页面、创建和重命名页面。Ctrl+S 使用 Winc 保存机制；如果 Winc Save As 支持目标扩展名，可另存为 .drawio.svg / .drawio.png（嵌入完整 XML；当前页面生成图像）。不使用网络。
7. 右键 → 打开方式 → Winc 内置文本编辑器，可查看原始 XML；插件页面上 Reload 仅允许无未保存修改时重新加载。尚不支持实时双向同步或并发编辑，外部改变后保存失败请先处理冲突，勿强制覆盖。
8. 当前版本请先复制重要文件再测试。绘图是近似预览，不代表完整 mxGraph 渲染。

## 兼容范围
- 读取并保存 .drawio/.dio/.drawio.xml；支持多页面、裸 mxGraphModel、压缩（raw DEFLATE + Base64）与非压缩 XML、嵌套未知元素/属性和图形数据。未修改的压缩页字符串保留。编辑后 XML 可能重新序列化，不承诺原字节格式不变。
- 支持 .drawio.svg 的 content 属性、.drawio.png 的 mxfile/mxGraphModel tEXt/zTXt 元数据读取；普通 SVG/PNG 不接管。
- 编辑兼容的基本图形可保存嵌入 XML 的 SVG/PNG。对未实现的形状、复杂 HTML 文本、样式、连接线或相对/嵌套几何，拒绝生成不可信图像，可另存 .drawio 保留原 XML。
- 未知图形显示占位形状；复杂布局、富文本、原始图形库、自定义模板、公式、图片、完整连线布线与连接点、对齐、图层/分组编辑、系统图形剪贴板、PDF、多人协作、代码跳转、Markdown 内嵌等尚未等价实现。
- UI 随 Winc zh 语言显示中文按钮。文本使用系统可用字体及备用 Go 字体。特别字体、多语言整形与画布 IME 尚未完全覆盖；文本编辑使用 Winc 输入框。
- 文件模型上限 16 MiB，解压后同样限制 16 MiB；历史上限 32 MiB、50 次；每帧限制约 2.4M 像素（最高 1920×1440）以约束内存，超大高 DPI 窗口可能降低清晰度。
- Winc 在插件闲置时负责退出，不需要后台服务器或 JVM。没有兼容远程 SSH 的真实验证。

## 测试范围
实际使用 Winc 0.4.0 Linux CLI 进行 plugin check/pack；Go 单元测试和原生二进制的模拟 Winc JSON-RPC 集成测试涵盖文件快照、真实 RGBA 图像、拖绘和图形库拖放、样式/文本/数值属性编辑、标签编辑、连接线、暂存保存、退出。Windows 二进制为交叉编译，云电脑无真实桌面，Windows UI、输入法和鼠标流畅度需要本机验证。截图来自协议测试，不是实际 Winc 窗口。

## 后续开发
重点：与原版图形库/样式和连接线的保真渲染；分组、层、更完整的属性面板、编辑器同步；导出兼容和更多快捷键。不会用缺功能的第一版冒充 VS Code 插件全部功能。

## 构建
源目录 src；Go 1.23+（本次 1.27.5）。`go test ./...`；`CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o ../bin/drawio-native.exe .`（Linux 同理）。回到插件目录运行 `winc plugin check .` 与 `winc plugin pack .`。第三方许可证在 licenses/。独立 Git 历史另附 bundle。

## 作者
Ethan Dot。项目独立实现，与 draw.io Ltd 及 Winc 官方团队无关联或背书。draw.io 是 draw.io Ltd 的注册商标。

## 许可证
从 v0.2.1 起，本项目使用 [MITNC-1.0（MIT + NO CLAUDE）](LICENSE)，属于源码可用许可，并非 OSI 认可的开源许可。v0.2.0 及更早发布版本维持其原 MIT 许可证；第三方 Go、x/image、x/text 和字体许可证保持不变。

## 截图
[查看 README 中的三个实测原生画布截图](README.md#screenshots)。这些来自原生插件 Canvas 协议测试，未包含整个 Winc 窗口。
