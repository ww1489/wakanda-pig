# Wakanda PiG

使用 MyGo v1.0.0-beta.9 原生 UI 组件构建的 Go 桌面应用，首页布局参考 MiniMax Code。界面不使用 HTML、JavaScript 或 WebView。

本项目已接入 PiG 的模型目录、订阅登录和凭据存储。模型设置、外观设置、主题导入复制和壁纸选择会保存到本机。任务发送和图片生成仍未接入。

应用与 MiniMax Code 一样每个用户只运行一个实例。再次启动时，新进程把已打开的窗口切到前台后退出，因此同一时间只有一个进程写入配置目录。

## 目录结构

`cmd/wakanda-pig` 创建 `internal/workbench`。工作台和设置页通过 `internal/backend/wakanda` 读写模型设置。只有 `internal/backend/pigadapter` 直接调用 PiG SDK。`internal/widget` 和 `internal/assets` 不依赖其他内部包。

- `cmd/wakanda-pig` 是程序入口。`main.go` 申请单实例锁，读取外观配置并创建窗口。`automation.go` 只在带 `automation` 标签的测试版本中编入自动化监听器。
- `internal/workbench` 是主窗口。`workbench.go` 保存窗口状态和演示数据，`view.go` 组合首页、标题栏、提示和搜索对话框，并在打开设置时切换到设置窗口。其余文件各自负责侧栏、输入框、项目栏、会话、模型选择和工作区面板。
- `internal/settings` 是设置窗口。`settings.go` 保存导航和页面切换，`appearance.go` 连接外观模型与界面信号，`page.go` 和 `color.go` 绘制外观页面与颜色编辑器，`theme.go` 把外观配置转换为窗口主题。
- `internal/appearance` 是外观模型，不依赖界面库：主题格式与默认值、支持的预设和字体、导入导出编码、配置文件读写和壁纸副本管理。`testdata` 保存从 MiniMax Code 复制的原始主题数据。
- `internal/widget` 保存各界面共用的配色变量、按钮与弹出层样式、图标和窗口按钮。
- `internal/assets` 保存产品名称和内嵌图片：应用图标、生成图标用的像素数据 `pig.json` 和 Bunny 头像。
- `resources` 保存 PiG 的许可文件，打包时复制到程序旁边。
- `ref` 在本地保存原客户端的参考截图和从安装包解出的资源，不提交到仓库。
- `scripts` 保存验证工具，见下文。`.audit` 在本地保存外观功能的历史决策记录，不提交到仓库。

每个包的测试与代码放在一起。

## 开发与运行

在包含 `mygo.json` 的项目目录执行 `go tool mygo dev`，启动带热重载的窗口。`mygo.json` 的 `main` 指向 `./cmd/wakanda-pig`。

执行 `go test ./...` 运行原生组件交互测试，执行 `go vet ./...` 检查 Go 代码，执行 `go tool mygo vet` 检查原生界面的常见错误。

在 PowerShell 中设置 `$env:GOFLAGS = '-tags=mygo_nowebview'`，再执行 `go tool mygo build -skip-installer` 生成不含 WebView 支持的 Windows 可执行文件，输出为 `build/windows-amd64/Wakanda PiG.exe`。双击此文件即可运行。

打包后执行 `pwsh -File ./scripts/verify-branding.ps1`，检查可执行文件名称、产品名称和内嵌的粉色猪头图标。提取出的图标保存为 `build/exe-icon.png`。

## 设置与外观

点击左下角账户，再点击“设置”，或按 `Ctrl+,` 打开设置。左侧“偏好”分组包含通用、外观、语音、快捷键、个性化和浏览器。“Harness”分组包含插件、技能、MCP、Agents、模型和钩子，下方保留管理、编码和归档分组。搜索框按入口名称或分组名称筛选导航。外观和模型页面已实现。返回应用会保留输入草稿。

### 模型配置

在“模型”页点击“添加服务”。输入名称、别名或服务地址即可筛选。用方向键选择服务，按 Enter 确认。

- **用订阅登录**。选择服务商后点击“登录”，按提示完成授权。每个订阅入口可保存一个账号。点击已登录的服务可退出登录。若提示已登录或已登出但模型列表刷新失败，点击“更新模型目录”即可。
- **用 API Key 连接**。选择预设或“自定义端点”，然后按下方步骤配置模型。支持 OpenAI Chat Completions、OpenAI Responses、Anthropic Messages 和 Google Gemini。
- **分类器**。选择“Jev 结构化分类器”，输入 TypeSafe 密钥。点击“测试并保存”会向 `api.typesafe.ai` 发送一个固定测试问题，不发送会话内容。测试成功才保存密钥。再次进入此处可以移除密钥。分类器不会出现在对话模型列表中。

配置 API Key 服务的步骤如下。

1. 确认服务地址，输入 API Key。“测试连接”和“获取模型”只请求该服务的模型列表，不发送对话。服务不提供模型列表时可手动添加。
2. 从左侧选择模型，或点击“手动添加”。打开已选模型可以修改显示名称、上下文窗口、最大输出、推理和图片输入能力。勾选“设为生图模型”会将它从对话列表移至生图候选。
3. 点击“保存服务”。模型页的“生图模型”区域会显示已选服务和模型 ID。有多个可用候选时，可以切换默认生图模型。

点击服务名称可编辑配置，更多菜单可以复制、排序、测试和删除服务。配置了服务后，首页模型和顾问选择器只列出已启用的对话模型。没有配置服务时显示原有演示列表。

“更新模型目录”通过 PiG 刷新服务商目录。“从其他工具导入”可以预览文件或剪贴板中的 PiG `models.json`、OpenCode `provider`、兼容服务数组和包含 Anthropic 地址及模型的 Claude Code JSON。选择一项后确认并保存。不会自动扫描其他工具的配置，也不复制密钥或自定义请求头。

配置保存到 `WAKANDA_PIG_CONFIG_DIR` 指定目录下的 `pig` 子目录，Windows 默认为 `%APPDATA%\wakanda-pig\pig`。`model-services.json` 记录服务顺序、启停状态和生图选择。`models.json` 只包含已启用的 API Key 服务中的对话模型。订阅模型由 PiG 提供。PiG 的 `auth.json` 单独保存凭据，请勿分享。修改服务地址时必须重新输入或清除原密钥。

### 外观

外观页面支持以下功能。

- 浅色、深色、跟随系统三种模式，以及默认、石墨灰、暖陶三个主题。主题预设通过横向缩略图选择。首页、侧栏、菜单和工作区使用相同的主题配色。
- UI 字体与字号、代码字体与字号。未安装的字体使用后备字体。字体菜单显示当前选中项，支持方向键选择。当前应用没有真实代码编辑器，代码字体在页面底部的代码预览中生效。
- 对话宽度、强调色、前景色、背景色和页面对比度。强调色菜单显示颜色圆点，“自定义”打开颜色编辑器。点击前景色或背景色的整个颜色按钮，可用二维饱和度与亮度面板、色相条和 RGB 数值输入修改颜色，也可切换为 HEX 输入。文本输入在按 Enter 或移开焦点时确认，色板和色相条的调整即时应用。颜色编辑器不提供透明度或桌面吸管取色。前景色和背景色可以重置。浅色和深色的自定义颜色分别保存。
- 添加、更换和移除壁纸。系统文件对话框支持 PNG、JPEG，图片至少为 1024×576，最长边不超过 8192，最多 3200 万像素和 20 MB。首页按可用区域裁切显示。应用复制图片到配置目录，更换或移除时清理已确认属于应用的旧副本，保留源图片。
- 导入和复制主题。剪贴板数据采用原客户端的 `mcode-appearance-v1:` JSON 格式，包含主题、字体、字号、颜色、对比度与宽度。默认和非默认主题均已在安装的 MiniMax Code 中验证，原始导出保存在 `internal/appearance/testdata/minimax-appearance-*.txt`。壁纸文件和本地路径不包含在主题数据中。

设置即时应用并保存到 `os.UserConfigDir()/wakanda-pig/appearance.json`，Windows 默认位于 `%APPDATA%\wakanda-pig\appearance.json`。重启时恢复设置和壁纸。`WAKANDA_PIG_CONFIG_DIR` 可以指定独立的配置目录。无法确定配置目录时，启动会提示设置仅在本次运行有效，之后每次修改的状态提示也会说明未保存。无效导入和保存失败会保留上一次成功的配置，并显示错误。

主题预设的部分配色、字体渲染和颜色编辑器布局与 MiniMax Code 仍有差异，不保证像素级一致。主题数据兼容已验证的版本 1 字段，未知字段或不支持的值会明确拒绝。

## 图标来源

界面 Logo 和应用图标共用 `internal/assets/icon.png`。图案使用同级 PiG 项目 `coding/piglogin/art.go` 中的原始 16×14 像素阵列，以及 `variants.go` 中 `pink / Classic PiG` 的配色。

`internal/assets/pig.json` 保存这份像素和配色。执行 `go generate ./internal/assets` 生成透明背景的 1024×1024 应用图标，保持原图像素边缘。PiG 的 MIT 许可保留在 `resources/PIG-LICENSE.txt`，并随应用一起分发。

侧栏 Bunny 入口的头像 `internal/assets/bunny-avatar.png` 是 MiniMax Code 安装包中的原图，与 `ref/asar/bunny-avatar.7c122f54.png` 相同，仅用于界面对照。对外分发前需要另行确认使用许可。

## 验证真实窗口

1. 执行 `go install github.com/egoist/mygo/plugins/automation/cmd/mygo-automation` 安装与项目版本一致的官方自动化客户端。
2. 执行 `go build -tags automation,mygo_nowebview -o build/wakanda-pig-e2e.exe ./cmd/wakanda-pig` 构建自动化版本。
3. 在 PowerShell 中设置 `$env:MYGO_AUTOMATION = "$env:TEMP\wakanda-pig.sock"`，再运行 `./build/wakanda-pig-e2e.exe`。
4. 在另一个终端使用 PowerShell 7.3 或更高版本执行 `pwsh -File ./scripts/smoke.ps1`。脚本检查原生窗口、首页控件、中文和英文输入、模型与顾问的独立选择、授权选择、侧栏、工作区面板和演示发送。截图保存为 `build/home.png`。
5. 执行 `pwsh -File ./scripts/menu-captures.ps1` 检查模型搜索、面板开关，并保存添加内容、授权、模型、顾问和工作区的截图到 `build/updated-*.png`。
6. 执行 `pwsh -File ./scripts/window-smoke.ps1` 检查最大化、还原和最小化。
7. 启动新的测试窗口后，在另一终端使用 PowerShell 7.3 或更高版本执行 `pwsh -File ./scripts/project-controls.ps1`，检查底栏尺寸、清除项目、系统目录选择与取消、会话预览、固定排序和删除确认。脚本会选择项目的 `resources` 目录并移除一条内存中的演示会话，不会修改目录中的文件。截图保存为 `build/project-*.png` 和 `build/conversation-hover.png`。

连接运行中进程的脚本在找到多个匹配窗口时直接失败，可以用 `-ProcessId` 指定进程。发送鼠标和键盘输入前，脚本确认前台窗口属于该进程。

自动化仅编入带 `automation` 标签的测试版本。正式构建没有自动化监听器。

关闭测试窗口后执行 `pwsh -File ./scripts/models-smoke.ps1 -Executable ./build/wakanda-pig-e2e.exe`。脚本在独立配置目录中添加三个示例服务，禁用其中一个，检查首页模型列表，再重启检查保存结果。截图保存在 `build/models-smoke/`。

构建自动化版本后，先关闭所有 `wakanda-pig-e2e.exe` 进程，再执行 `powershell -File ./scripts/appearance-smoke.ps1` 检查设置。脚本自行启动和关闭测试进程，退出后清理本次配置目录。它检查全部设置导航、明暗模式、字体字号、滑块、Hex 颜色输入、原生壁纸选择与取消、重启恢复和 900×620 窗口布局；剪贴板可安全恢复时，还检查主题导入、复制和无效输入。截图保存在 `build/appearance-smoke/`。

外观检查默认短暂切换 Windows 的应用明暗设置，只向测试进程发送主题变化通知，并在结束或失败时恢复原值。添加 `-SkipSystemTheme` 可以跳过这项检查。脚本会恢复原先的空剪贴板或可还原的文本格式；遇到无法安全还原的格式时，会跳过剪贴板检查。正式应用的配置不受影响。

执行 `pwsh -File ./scripts/font-captures.ps1` 可对照“跟随主题”“系统默认”和大号字体。脚本使用独立配置启动自动化版本，通过 Windows `PrintWindow` 捕获原生窗口，不缩放图像，结束后关闭测试进程并删除临时配置。截图保存在 `build/font-comparison/`。运行前需要关闭其他自动化版本。MyGo 自动化截图会使用 CPU 重新绘制，因此字体观感应以原生窗口截图为准，不与缩略图混用。

## 对照参考截图

本地 `ref` 目录保存原客户端截图，仓库不包含这些文件。运行图像对照前，需要自行准备参考图。`scripts/compare` 按原始像素比较指定区域，不缩放图片，也不修改参考图。

先执行 `powershell -File ./scripts/capture.ps1 -Process "Wakanda PiG" -Out build/home-window.png` 截取运行中正式版本的窗口。再执行 `go run ./scripts/compare -reference ref/minimax-home.png -actual build/home-window.png -region 0,0,240,901 -out build/sidebar-diff.png` 比较侧栏。两张图片尺寸必须一致。图像有差异时命令返回非零状态，不能据此宣称像素级一致。

以下工具用于分析参考截图，没有被其他脚本调用，用法写在各自文件开头：`scripts/drive.ps1` 用真实鼠标操作指定窗口后截图，用于记录悬停和菜单展开状态；`scripts/crop.ps1` 裁切放大截图或读取像素颜色；`go run ./scripts/measure` 找出区域内文字、图标和边框所在的行与水平范围。

当前版本已补齐添加菜单图标、授权勾选列、模型搜索与提供方分组、顾问选项和右侧工作区入口。模型和顾问列表在原弹出位置展开，选择后关闭。顾问默认为“无”，与主模型独立保存。

右侧工作区包含浏览器、文件、轻应用和终端入口，支持显示的键盘快捷键。窄窗口打开工作区时会临时收起侧栏。入口和 M4 的升级按钮显示演示提示，不会启动真实服务或发起付费操作。

项目工具栏与输入框等宽，高 38px，项目标签和“选择文件夹”按钮高 32px。悬停项目标签显示清除按钮，清除后可打开系统目录选择对话框。选择或清除目录都会保留草稿，只保存所选路径，不读取或上传文件。

左侧会话支持整行悬停背景、单行省略、固定排序、删除确认，以及右侧显示标题、示例更新时间和项目名的预览卡片。会话与目录选择仅保存在本次运行的内存中。删除演示会话不会删除本地文件，重新启动会恢复示例列表。

图标线条、头像、字体渲染和部分间距仍有差异，尚未达到像素级一致。

## 官方文档

- [原生 UI 与 Signal 状态](https://github.com/egoist/mygo/blob/v1.0.0-beta.9/docs/ui/README.md)
- [布局](https://github.com/egoist/mygo/blob/v1.0.0-beta.9/docs/ui/layout.md)
- [原生窗口与自定义标题栏](https://github.com/egoist/mygo/blob/v1.0.0-beta.9/docs/ui/windows.md)
- [组件测试](https://github.com/egoist/mygo/blob/v1.0.0-beta.9/docs/ui/testing.md)
- [运行中窗口自动化](https://github.com/egoist/mygo/blob/v1.0.0-beta.9/docs/plugins/automation.md)
- [原生预览卡片](https://github.com/egoist/mygo/blob/v1.0.0-beta.9/docs/ui/preview-card.md)
- [系统目录选择对话框](https://github.com/egoist/mygo/blob/v1.0.0-beta.9/docs/native.md#dialogs)

本地开发使用 Go 模块缓存中与项目版本一致的上述官方文档。
