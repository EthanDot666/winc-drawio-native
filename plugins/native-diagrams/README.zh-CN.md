# Native Diagrams

纯原生 Winc 标签页绘图编辑器，兼容基本 diagrams.net XML 图纸。支持普通/压缩
.drawio、.dio、.drawio.xml 和带可编辑图纸模型的 .drawio.svg/.drawio.png。
独立实现，不嵌入 diagrams.net 网页、Electron、WebView 或独立浏览器。

提供 33 项图形库（含步骤、纸带、卡片、标注、尖角标注、参与者、数据存储、OR/AND、单向/双向粗箭头、普通/纵向/横向容器、列表和列表项）和搜索、拖绘与选择、基本连接线、图层和组合、对齐分布、旋转翻转、
基本文本格式与富文本预览、自定义颜色和不透明度、四种通用图形独立黄色控制点、网格/纸张/背景、页面复制
排序和撤销重做。复杂图纸不保证完全保真。参见 [完整功能说明和截图](https://github.com/EthanDot666/winc-native-diagrams)。

原生 Go helper 通过 Winc 的 stdio 画布和暂存文件协议运行。Windows/Linux
x64 与 ARM64 版本由项目源代码生成。Winc 0.4.0 正式版使用 Release 的 x64
合并安装 ZIP；官方插件市场中的社区代码插件需要高于 0.4.0 的正式版本。
本目录目前是市场注册准备，不表示已经注册或通过审核。

## 数据与权限
仅启动插件自己的原生可执行文件，读取 Winc 提供的图纸临时快照，写入由 Winc
提供的 RGBA 画布文件及保存暂存文件；Winc 管理实际提交。读取操作系统已有字体
用于绘制；打开的图纸、有界撤销历史及帧缓冲保存在内存，不额外持久化文档数据库。
不使用网络、云同步、外部服务、遥测、浏览器或 shell 命令，不向外部发送图纸数据。
文件和受限进程权限仅用于该 helper 和 Winc 协议。未支持的属性在 XML 中保留，
不可信图像导出保守拒绝。

作者 Ethan Dot，项目许可证 LicenseRef-MITNC-1.0；第三方原许可证及声明见
licenses/。draw.io 是 draw.io Ltd 的注册商标；本项目独立开发，与该公司及
Winc 官方无关联或背书。
