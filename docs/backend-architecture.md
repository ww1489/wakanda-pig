# Wakanda PiG 桌面后端架构设计

**状态：修订提案，尚未实施。** 首版支持多项目、多会话和多任务并行。MyGo 仍是单实例原生桌面程序，单实例限制的是窗口进程数量，不限制后台任务数量。

同一会话的补充和追问由 **PiG 原生 Steering 和 FollowUp** 处理。Wakanda 只分配不同会话的执行名额，不再维护一份待发消息列表。编辑重发在原会话内保留新旧版本，Fork 则创建独立会话。切换页面只改变订阅，不停止后台任务。

后端保留三层单向依赖，本地后端只维护两个同级包。`wakanda` 管理项目、跨会话并发和审批策略。`pigadapter` 管理 SDK 会话并转换参数和事件。第三层是外部依赖 **官方 PiG Go SDK**，只有 `pigadapter` 直接调用它。

## 1. 一次分析过程中如何补充、追问和改写

在项目 A 的“分析日志”会话发送“分析一下报错原因”。应用启动任务 A1。运行中，输入框提供两种发送方式。

- **补充当前任务（Steering）。** 发送“只看最近三天”。PiG 在下一次模型调用前加入这条指示。它不会打断已经开始的模型请求，也不会撤销工具操作。
- **接着问（FollowUp）。** 发送“分析完再给一份修复方案”。这是运行中普通发送的默认方式。PiG 等当前工具调用和补充指示处理完，再接着回答。两条输入都属于 A1，没有第二个桌面任务，也不多占并发名额。

同时，项目 A 的“生成测试”和项目 B 的“整理文档”可以独立运行。需要和 A1 同时做另一件事时，选择“并行任务”。应用在子会话立即申请执行名额，只传入选定的已完成上下文。停止 A1 不停止其他会话。子任务的结果显示在父会话的任务列表，不直接写入父会话的对话历史。

分析结束后，用户有两种处理历史的方式。

- **编辑并重新发送。** 把原问题改为“只分析超时错误”。仍在同一会话生成新回答。旧问题、旧回答和后续对话保留在原版本中，可以切回查看。
- **Fork 会话。** 在一条已完成的回答上选择“从这里 Fork”。侧栏新增会话，带上截至该回答的历史。原会话不变。新会话等待用户输入，不自动请求模型。

## 2. 桌面与后端分组，只有适配器直接调用 SDK

`internal/` 下按职责分为 `desktop/` 和 `backend/`。这两个父目录只归类文件，不增加转发包、独立的 `go.mod` 或进程。`cmd/wakanda-pig/` 负责把应用服务交给窗口。

后端的依赖顺序是 `wakanda` → `pigadapter` → 官方 PiG Go SDK。原方案在适配器与官方 SDK 之间另设本地 `pigsdk` 包。它只有一个调用者，却要再定义一套事件、审批和停止接口。合并后，适配器直接处理 SDK 生命周期和数据转换，应用服务的调用方式不变。代价是这两类职责现在由同一个包维护，按文件分工。

图中箭头表示依赖或存储归属。主窗口与设置页合并显示。官方 SDK 位于本地后端分组之外。事件如何返回见第 7 节。

```mermaid
flowchart TB
    Main[cmd/wakanda-pig] --> UI
    Main --> App
    Main --> Assets
    subgraph Desktop[internal/desktop]
        UI[workbench 与 settings] --> Appearance[appearance · 外观配置]
        UI --> Widget[widget · 原生组件]
        UI --> Assets[assets · 内嵌资源]
    end
    UI --> App
    subgraph Backend[internal/backend]
        App[wakanda · 应用服务] --> Adapter[pigadapter · 会话管理与数据转换]
    end
    Adapter --> Official["官方 PiG Go SDK · github.com/MichaelKinsy/PiG/coding"]
    App --> Meta[(SQLite · 项目、会话关系与独立任务)]
    Official --> History[(PiG · 会话日志与历史分支)]
    Official --> Inputs[原生 Steering 与 FollowUp]
    Official --> Model[模型服务商]
    Official --> Tools[受控工具]
```

### 拟议目录

```text
wakanda-pig/
├── cmd/wakanda-pig/         单实例、创建应用服务、窗口、退出
├── internal/
│   ├── desktop/                 MyGo 桌面端
│   │   ├── workbench/           主窗口、输入框、侧栏、任务列表与审批
│   │   ├── settings/            原生设置页
│   │   ├── appearance/          主题、壁纸与外观配置读写
│   │   ├── widget/              桌面共用组件
│   │   └── assets/              内嵌图标与图片
│   └── backend/                 本地后端
│       ├── wakanda/             第一层：Wakanda 应用服务
│       │   ├── service.go       窗口命令、查询、订阅与关闭
│       │   ├── project.go       项目身份、目录与信任
│       │   ├── session.go       会话索引、子任务和 Fork 来源
│       │   ├── history.go       编辑重发、版本选择、分叉请求去重
│       │   ├── submission.go    区分启动任务和向指定运行追加输入
│       │   ├── dispatcher.go    跨项目公平分配会话执行名额
│       │   ├── run.go           任务执行、取消与结算
│       │   ├── approval.go      授权策略、待答请求、文件冲突
│       │   ├── activity.go      会话快照、任务汇总、未读和增量
│       │   └── store.go         SQLite 事务、索引与启动恢复
│       └── pigadapter/          第二层：PiG 适配器
│           ├── client.go        账号级服务容器、认证与共享模型资源
│           ├── runtime.go       按项目目录创建和释放会话专属运行时
│           ├── session.go       创建、重开、发送、取消与收尾
│           ├── input.go         调用 Steer、FollowUp，读取原生待处理状态
│           ├── history.go       历史条目、分支导航和独立会话分叉
│           ├── model.go         提供商与模型选择、可用性校验
│           ├── events.go        事件订阅、正文、工具进度和输入状态
│           ├── tools.go         配置工具集合、解析调用参数
│           ├── approval.go      执行前等待、一次性答复与失效
│           └── errors.go        按 SDK 错误和停止原因判定结果
└── docs/backend-architecture.md
```

`appearance` 虽然不依赖 MyGo，但只负责桌面外观，因此归入 `desktop/`。设置页负责展示；项目、模型和权限等业务规则仍由 `backend/wakanda` 管理。图标留在 `desktop/assets`，打包时单独分发的许可文件仍放在仓库根部的 `resources/`。

`wakanda` 和 `pigadapter` 是 `internal/backend/` 的直接子目录。第三层由 `go.mod` 固定 `github.com/MichaelKinsy/PiG` 的版本，公开会话入口是 `github.com/MichaelKinsy/PiG/coding`。本地联调可使用 Go 工作区映射，不把开发机路径写进发布依赖。

### 依赖约束

- `cmd/wakanda-pig` 创建 `wakanda.Service` 并交给窗口。桌面端只有 `workbench` 和 `settings` 可以调用后端，且只导入 `backend/wakanda`。`appearance`、`widget` 和 `assets` 不依赖后端。后端不引用桌面包或 MyGo。
- `wakanda` 只向下导入 `pigadapter`。它决定能否执行、何时执行、结果属于谁。它不导入 PiG，也不把适配器的类型暴露给窗口。
- `pigadapter` 是唯一直接导入 PiG 的本地包。它通过 `coding` 管理会话，在包内使用 SDK 签名所需的 `agent` 和 `ai` 类型，不实例化底层 `agent.Agent`，不自行请求模型。它不导入 `wakanda`，不持有任务数据库，不决定授权策略。
- 适配器只暴露自己的会话参数、执行句柄和更新类型。禁止通过类型别名、导出字段、方法签名、共享包或上层回调绕过分层。上层读取事件并向下提交决定，事件返回不需要反向导入。

Go 的 `internal` 规则不能强制同级包的引用方向。实施时在持续集成中分别运行 `go list -json ./...` 和 `go list -json -tags=automation,mygo_nowebview ./...`。检查各包及子包的 `Imports`、`TestImports` 和 `XTestImports`，沿本仓库内的依赖路径查找绕过相邻层的辅助包。另查适配器的导出类型和方法签名，防止调用者必须认识 SDK 类型。

桌面通过进程内 Go 方法和通道与后端交互，不使用 WebView、本地 HTTP 或 RPC。上游 `coding` 可以传递依赖终端相关代码，应用不启动 TUI 或 PiG CLI 子进程。

### 现有桌面代码迁移时要同步调整的路径

实际移动五个包时，同步更新 Go 导入、测试和 README。把 `mygo.json` 的图标路径改为 `internal/desktop/assets/icon.png`，把 `assets.go` 中的生成命令改为从 `../../../scripts/icon` 运行。同步更新 `scripts/icon` 的默认路径、测试和 `scripts/appearance-smoke.ps1` 的外观样本路径。迁移后运行 `go generate ./internal/desktop/assets`、`go test ./...` 并验证打包图标。当前方案只描述目标布局。

## 3. 借鉴 MiniMax Code 的组件分工

同级 `minimax-code` 提供进程内本地运行时。下列映射来自 `packages/local-runtime-v2/src/`。Wakanda 借鉴会话管理、并发控制、审批和事件分工。PiG 已提供会话内输入调度和历史树，这两项直接使用 SDK。

- **统一入口。** `local/cli-service.ts` 的 `CliService` 将命令交给 `ConversationApplication`、`SessionLifecycleApplication` 和 `SessionQueryApplication`。对应 `wakanda.Service`，提交、查询和选择视图相互独立。
- **输入与调度。** `service/turn-system/turn-submission.service.ts` 区分输入意图。Wakanda 也区分启动、补充、追问和并行任务，但不移植 `queue-application.ts` 的会话内消息重排或 `turn-priority-fence.ts` 的投递逻辑。`queue.dispatcher.ts` 的按会话唤醒只用于不同会话之间分配名额。
- **一致性与恢复。** 参考 `infra/db/schema/turn.ts` 和 `service/turn-system/persistence/turn-lease-recovery.ts` 保存独立任务的执行归属和请求标识。桌面已有单实例锁，用事务约束每会话最多一个未结束的任务。
- **活动和子任务。** `SessionActivityApplication.getSessionActivity` 汇总会话树、任务和待处理权限。`SessionStreamService` 给每个会话分配事件序号、有限缓存与订阅。Wakanda 同时提供全局活动摘要和单会话详情。子任务运行中时，父会话本身可以空闲，项目仍显示忙碌。
- **工具与审批。** `LocalAgentHost`、`LocalTurnPermissionGate` 及 `LocalTurnPermissionApprovalOwner` 分开处理能力装配、策略和用户决定。Wakanda 决定权限，适配器解释实际调用，SDK 执行前拦截。
- **执行和历史。** MiniMax 的 `LocalAgentTurnRunner` 调用 `packages/agent-core/src/pi-turn-runner/pi-turn-runner.ts`，逐轮创建底层 Agent。Wakanda 复用 PiG 会话，保留 `TurnCommitPipeline` 对临时显示与终态的区分。PiG 独占历史写入权，不再维护第二套消息库。

特意保留一处桌面差异。MiniMax 的 `execution/queue-pause-on-abort.ts` 将主动停止和终端离开会话都视为暂停信号。MyGo 的切换只改变订阅，不产生离开或停止指令。

## 4. 数据归属与并行边界

### 项目、会话、任务和执行

- `ProjectID` 标识规范化目录。校验目录真实身份，处理 Windows 大小写、符号链接、目录联接和同名目录。重复选择同一目录复用项目，不使用显示名做键。不改变进程的工作目录。
- `SessionRef` 包含 `ProjectID` 和全局唯一的 `SessionID`。普通会话由应用分配 ID，`pigadapter` 通过 `SessionStartOptions.SessionID` 交给 SDK。Fork 使用 SDK 产生的新 ID。`Spawn` 记录父任务归属，Fork 只记录来源会话和历史截点，不能把 Fork 当成会随父任务停止的子任务。
- `EntryID` 标识 PiG 日志中的条目。`HistoryRef` 包含 `SessionRef`、目标 `EntryID` 和打开操作时的 `ExpectedLeafID`（当前版本末尾的条目）。历史条目按会话定位，不能用行号、正文或列表下标定位。Fork 后即使条目 ID 相同，也属于不同会话。
- `TaskID` 标识一次独立执行请求。空闲发送、确认编辑重发和启动并行任务会创建任务。`RunID` 在领取名额时生成。`RunRef` 包含会话、任务和运行编号。Steering 和 FollowUp 只引用现有 `RunRef`，不添加任务。
- `RequestID` 标识一次用户操作。相同操作重试使用原 ID，相同正文的两次主动发送使用不同 ID。各类 ID 用不同的 Go 命名类型。
- `TicketID` 是 `wakanda` 给窗口签发的一次性审批票据。应用记录所属的 `SessionRef`、`TaskID`、`RunID`、工具调用 ID 和参数摘要，并绑定到具体的 `Execution` 和 `ApprovalID`。`ApprovalID` 只在这次执行内有效。不同会话可以产生相同的工具调用 ID。

### 每个活跃会话独占什么

`wakanda` 按 `SessionRef` 管理会话执行器。每个执行器最多有一个进行中的 `Execution`，同一项目可同时拥有多个执行器。界面的当前选中项只控制显示，不能用它查找正在执行的任务。

`pigadapter` 为每个活跃会话独立创建带明确 `CWD` 的 `AgentSessionServices`、`coding.Runtime` 和 `coding.Session`。同一会话的 `Session.Send` 串行运行。每次执行有独立的取消上下文、事件订阅和待答通道。普通 `Runtime` 可能复用扩展执行器，因此不作为多个并发会话的共享对象。

同一账号下只共享 SDK 明确支持注入的 `ModelRuntime`，由账号级服务容器持有。它负责模型目录和认证。会话服务借用它，但不负责关闭它。不同账号分别使用专属 `AgentDir` 和模型资源。会话设置不写全局默认模型。

### 一个会话、一份日志都只能有一个写入者

`tasks` 的唯一索引只能防止重复启动任务。打开历史、修改模型、切换版本也可能写日志。`wakanda` 在进程内按全局 `SessionID` 和实际日志文件登记同一个持有者，覆盖打开、使用、重建和关闭全过程。

1. **打开已有会话。** 先占用会话 ID。同一账号、项目和会话的并发打开共享一次结果，归属冲突则拒绝。`pigadapter` 根据 SDK 摘要验证目录和日志路径，取得文件身份。`wakanda` 在打开可写句柄前登记路径和文件身份。Windows 大小写差异、目录联接、符号链接和硬链接不能让同一文件登记两次。
2. **创建会话。** 普通会话先占用分配的 ID。Fork 在独立管理器生成新 ID 后立即登记，不能复用来源的写入权。新会话和空白 Fork 可能还没有文件。取得目标路径后先登记规范路径，文件生成后再核对并补登记实际身份。已存在但无法验证的文件不能当作空白日志。
3. **交付和释放。** `pigadapter` 用 `Session.ID()`、`CWD()` 和 `Path()` 复核实际打开的对象。发现冲突时不交付句柄。打开失败先清理本次创建的资源，再撤销自己的登记。更换句柄时保留登记，先关旧句柄再建新句柄。最终关闭完成后，只有原持有者可以释放登记，迟到的关闭操作不能移除后来者。

登记锁只保护内存中的归属和状态变化。读取文件身份、调用 SDK、等待另一次打开完成都在锁外进行。运行名额和常驻会话句柄的容量分开管理，回收条件见第 9 节。

### 哪些数据落盘

1. **Wakanda 的 `workspace.db`。** SQLite 保存项目与账号的关联、会话索引、Fork 来源、所选版本、独立任务的状态和回执。只为独立任务暂存一次启动所需的输入与参数，确认结算后移除正文。没有会话内的消息顺序、优先级或重排表。
2. **PiG 的会话日志。** SDK 唯一负责写入用户消息、助手回复、工具记录和分支。应用通过 SDK 读取，不解析或改写 JSONL。`AgentDir` 使用应用专属的用户本机数据目录，认证内容不进入 `workspace.db`。
3. **进程内存。** PiG 持有未消费的 Steering 和 FollowUp。Wakanda 在内存中维护句柄归属、运行内去重回执、审批票据和登录提示。窗口中的草稿、流式正文和快照不作为历史存储。待处理输入不承诺跨重启送达，不自动重放。诊断日志不写提示词、令牌或原始工具输出。`appearance.json` 由外观模块维护。

## 5. 会话内由 PiG 处理输入，跨会话由 Wakanda 分配名额

### 启动与追加是两种命令

- **空闲发送。** 窗口提交新任务。获得名额后，`pigadapter` 订阅事件，在后台调用一次阻塞的 `Session.Send`。同一会话不会并发启动第二个 `Send`。
- **执行中追加。** 绑定用户操作时看到的 `RunRef`。普通发送调用 `Session.FollowUp`，选择“补充当前任务”调用 `Session.Steer`。正在等工具审批时也能追加，追加不等于批准该工具。两者都沿用当前模型和权限，不申请新名额，不插入 `tasks`，不启动另一轮 `Send`。
- **投递状态。** `queued` 只表示 SDK 已接收，`handled` 表示输入处理器已消费，无需再次发送。通过 `QueueUpdateEvent` 更新两类待处理文本，用 `GetSteeringMessages()` 和 `GetFollowUpMessages()` 重建快照。队列通知可能早于模型收到输入。只把 SDK 已记录的消息显示为历史，不按文本匹配去重。
- **状态变化。** 在等待名额、准备、停止、切换版本或收尾时保留新草稿。检查目标运行仍有效且 `Session.IsStreaming()` 为真才允许追加。旧运行失效时提示重新确认，不把追加降级为新任务。空闲调用 `FollowUp` 也可能返回 `queued`，却不会自动启动模型。

### 追加与收尾如何互斥

`wakanda` 按 `RunRef` 找到这一次的 `Execution`。每个执行句柄有自己的追加入口、在途计数和 `RequestID` 回执，补充与追问共用这一套记录。

1. 在短锁内核对目标运行和入口状态，只有新请求才登记并增加在途计数。相同 ID 和相同输入在锁外等原回执，改变输入或投递方式则拒绝。
2. 解锁后检查 `Session.IsStreaming()`，仅在仍执行时调用 `Steer` 或 `FollowUp`。无论返回成功、失败还是运行已结束，都在锁内记录结果并减去在途计数。流式状态检查与 SDK 接收并非原子操作，最终仍须检查残留输入。
3. 停止或自然结束时先在同一把锁下关闭入口，再在锁外等在途调用结束。此后不能增加计数。完成收尾后，下次运行才能使用这个会话。

持有应用或执行状态锁时，不调用 SDK、不读写磁盘、不通知界面，也不等待外部结果。`Steer`、`FollowUp` 和 `ClearQueue` 都可能在返回前同步触发 `QueueUpdateEvent`。若调用者持锁，监听器再次取同一把锁就会死锁。监听器只复制事件并通知读取方，不能等待审批或执行清理。SDK 决定输入优先级和每次消费的条数。

### 独立任务的启动与结算

1. **受理。** 每个会话最多保留一个等待或执行中的独立任务。相同 `origin_id + request_id` 和内容返回原回执，内容不同则拒绝。并行任务在一个事务内创建子会话索引和任务，按来源会话去重。普通发送若与另一窗口操作冲突，保留草稿，不能偷偷转为追问。
2. **分配名额。** 在有等待任务的项目间轮转，再选择项目中等待最久的会话。建议默认允许四个会话同时执行，可配置，不是 SDK 限制。等待审批的任务仍占用原名额。追加、审批和停止不需要新名额。
3. **领取。** 在短事务中把 `waiting` 条件更新为 `claimed`，同时生成 `RunID`。只有命中一行的执行器获得资格。开始前核对项目、模型、历史位置和权限上限。把 `claimed` 更新为 `running` 并提交后才可改变历史位置或发送。不能持有数据库事务等待模型或用户。
4. **结算。** `pigadapter` 在 `Send` 返回后完成下文的收尾，发出一次最终结果并关闭更新通道。`wakanda` 按 `TaskID + RunID` 条件提交终态。只有工作协程退出后才能释放名额。若终态提交失败，释放名额前还须暂停该会话的写操作。一次执行可以包含多次模型请求、工具调用和追问。

### 分开报告执行结果和保存结果

窗口分别回答“任务做完了吗”和“重新打开还能看到吗”。例如，回答已生成但写入日志失败，窗口保留回答供复制，同时提示“历史可能未保存”。不能把它显示成一次可以直接重试的发送失败。

- **输入是否已接收。** 受理事务失败就不启动。受理后若能确认尚未调用模型、执行工具或消费输入，退回原稿。追加返回 `handled` 表示处理器已消费，不能因缺少模型事件而重发。仅凭没有收到开始事件，无法判定输入未处理。
- **执行结果。** `pigadapter` 只看本次运行的事件和消息，结合 Go 错误、最后一条助手消息的 `StopReason`、脱敏后的 `ErrorMessage` 和取消结果，区分完成、截断、失败、已停止与结果不明。即使 `err == nil`，`StopReason == "error"` 也表示模型失败。工具报错由模型继续处理，不直接判整次任务失败。停止保留已有输出。
- **保存结果。** `pigadapter` 报告 PiG 日志写入异常，`wakanda` 另查 SQLite 事务是否提交。`AgentSettledEvent` 和 `FlushEvents` 都不能证明历史已落盘。只有明确的写入错误才归因于存储。SQLite 终态提交失败提示“状态未能保存”，PiG 日志写入失败提示“历史可能未保存”。两种情况可同时出现。

任一保存异常都暂停该会话的发送、编辑、版本变更、Fork 和其他写操作。保留当前可见内容，待原执行退出后重新打开，核对 SDK 历史和任务记录。历史写入异常或执行结果不明时，任务记为 `uncertain`，由用户核对后恢复。数据库暂不可写时先在内存中阻止新操作，重启按最后一次已提交的状态恢复。SQLite 和 PiG 日志没有共同事务，不能保证重试不会重复产生外部副作用。

### 可以验证的存储约束

以下 SQL 只约束独立任务。`origin_id` 是来源会话，`session_id` 是实际执行会话。只有并行子任务的两者不同。`edit` 必须带目标历史条目，追加输入和 Fork 均不能插入任务表。

```sql
CREATE TABLE tasks (
    task_id TEXT PRIMARY KEY NOT NULL,
    origin_id TEXT NOT NULL,
    session_id TEXT NOT NULL,
    request_id TEXT NOT NULL,
    digest TEXT NOT NULL,
    kind TEXT NOT NULL CHECK (kind IN ('send', 'spawn', 'edit')),
    entry_id TEXT,
    run_id TEXT,
    state TEXT NOT NULL CHECK (state IN (
        'waiting', 'held', 'claimed', 'running', 'cancelling',
        'succeeded', 'failed', 'cancelled', 'uncertain', 'reviewed'
    )),
    CHECK ((kind = 'spawn') = (origin_id <> session_id)),
    CHECK ((kind = 'edit') = (entry_id IS NOT NULL)),
    CHECK (state NOT IN ('claimed', 'running', 'cancelling') OR run_id IS NOT NULL),
    UNIQUE (origin_id, request_id)
);
CREATE UNIQUE INDEX one_open_task_per_session ON tasks(session_id)
    WHERE state IN ('waiting', 'held', 'claimed', 'running', 'cancelling', 'uncertain');
```

`waiting` 表示会话等执行名额，`held` 表示重启后待用户确认。等待工具审批是 `running` 的显示状态。唯一约束从等待名额开始生效，因此同一会话不能积压多条独立发送。

### 主动停止和崩溃恢复

- **停止运行。** `wakanda` 核对 `RunRef`，标为 `cancelling` 并撤销未决票据。`Execution.Stop()` 关闭追加和工具放行入口，发起一次后台清理后立即返回。重复停止共用同一次清理，旧执行的停止请求不能影响新运行。后台先等在途追加返回，再调用 `Session.ClearQueue()` 取回未消费的用户输入，随后取消执行上下文并调用 `Session.RequestAbort()`。只取消上下文可能留下追问。
- **共同收尾。** 自然结束也要关闭追加入口并等在途调用返回。两条路径都要等 `Send` 返回、`WaitForIdle` 确认空闲，再复查并清除残留输入，最后调用 `FlushEvents`，处理完订阅中已接收的事件。清理使用独立的限时上下文。到期仍未完成则提示“仍在停止”或“收尾未完成”，不复用句柄，不释放仍在使用的资源和名额。
- **退回输入。** `ClearQueue()` 只返回两类待处理文本。窗口把取回的文字标为“未处理”，供用户手动恢复，不自动重发，不覆盖新草稿。清理与消费可能并发，已写入历史的输入以 SDK 为准。停止不能撤回已消费的消息或回滚文件操作。
- **取消等待。** 只按 `TaskID` 取消 `waiting` 或 `held`。已领取则返回最新状态。停止任务树或项目是独立操作，先暂停目标范围的新领取，再取消匹配的执行。单次停止不连带其他会话。
- **启动恢复。** 取得单实例锁后，把 `waiting` 和尚未进入 SDK 的 `claimed` 改为 `held`。用户确认后才可重新申请名额。`running` 或 `cancelling` 改为 `uncertain`，对照 SDK 历史后由用户确认已核对，记为 `reviewed`。不重投旧输入或审批。需要再次执行时创建新请求。

## 6. 编辑历史消息与 Fork 会话

历史操作以已保存的 `EntryID` 为准。`Session.SessionManager().GetBranch()` 提供当前路径，`GetBranch(entryID)` 提供到指定条目的路径。`UserMessagesForForking()` 可取用户条目的 ID 和文字，但可能包含其他版本的内容。适配器按所选路径校验身份和角色，不把整份列表当成当前对话。

修改历史位置、切换版本和创建 Fork 与同一会话的启动操作互斥。执行中允许查看历史和准备草稿，提交前须等执行结束或由用户明确停止。等待名额、待审批、压缩中、存在未处理输入或保存状态待核对时不能移动历史位置。提交时再次核对 `ExpectedLeafID` 和目标条目，已变化则保留草稿并刷新。操作期间保留第 4 节的写入权，即使重建句柄也不放行第二个写入者。其他会话不受影响。

### 编辑并重新发送，保留同一会话的多个版本

1. 用户在自己发出的历史消息上选择“编辑并重新发送”。窗口复制原文到编辑区，保留已有草稿。取消编辑不调用 SDK，不改变历史。助手、工具和系统消息不提供编辑入口。附件必须明确保留、替换或移除，不能只取文本后静默丢弃图片。
2. 用户确认后，`wakanda` 创建一个 `edit` 任务，记录目标、原版本末尾和新输入。等获得名额、通过校验并进入 `running` 后再改变位置。重复提交相同 `RequestID` 只执行一次。
3. `pigadapter` 调用 `Session.NavigateTree(ctx, userEntryID, coding.NavigateTreeOptions{Summarize: false})`。对用户消息，SDK 会移动到该消息的父条目并返回旧文本。关闭摘要，避免把旧答案写回新上下文。检查错误、`Cancelled`、`Aborted` 和实际 `LeafID()`。若目标本身就是当前末尾，导航会直接返回。此时关闭旧句柄，通过 `coding.SessionManagerFor` 重开同一日志，复核目标后调用 `SetLeafID(entry.Base().ParentID)`，用该管理器重建会话。父条目为 `nil` 表示回到第一条消息之前。不能只修改活跃管理器的指针而继续使用旧模型上下文。
4. 重新核对模型、可用工具和当前权限。只提交一次用户确认的新内容，使用 `Session.Send` 或带图片的 `SendContent`。新消息和回答构成同一 `SessionID` 下的新版本，旧消息及其后续记录留在原分支。不会自动重跑旧工具，也不会撤销旧工具的文件变更。新工具调用需重新授权。
5. 在改写处提供“上一版本 / 下一版本”。只查看时按版本末尾读取历史，不触发模型。选择继续对话时，将 SDK 定位到对应的已完成回答或完整分支末尾，再发新输入。窗口按版本重新获取快照，忽略旧版本迟到的增量。

例如原会话依次讨论“项目背景”“日志错误”“修复方案”。改写第二个问题时，模型只看到项目背景及其回答、改写后的问题。切回旧版本，仍能看到原问题和修复方案。

导航失败不一定意味着原位置没变。尚未发送时，复查实际位置并恢复原版本，保留编辑稿。已经开始发送的任务按第 5 节结算。若不能确认历史位置或写入结果，标为 `uncertain`，展示可读取的历史供核对，不自动重试。仅切换版本不一定改变下次打开时的默认末尾，应用索引记录所选版本和选择时的日志末尾。重新打开时先验证两者，遇到更新或缺失时以实际历史为准并提示。

### Fork 会话，创建新的独立历史

- **从会话菜单 Fork。** 复制当前选中版本的完整路径，不复制其他版本。
- **从已完成的助手回答 Fork。** 包含这条回答及之前的历史，不包含其后的内容。工具调用未闭合的中间消息不能作为截点。
- **从用户消息 Fork。** 复制该消息之前的历史，将该消息放入新会话的输入框，等待用户确认。首条用户消息之前没有对话时，新会话只有草稿。任何 Fork 操作本身都不发送消息。

`wakanda` 保留来源会话的操作权，禁止同时启动、编辑或回收来源句柄。`pigadapter` 用目标会话专属的服务，通过 `coding.SessionManagerFor` 和已验证的 `ResumePath` **单独加载**来源日志。独立管理器只读取来源，核对来源 ID、目录和截点后调用 `CreateBranchedSession(anchorID)`。按第 4 节登记 SDK 生成的新 ID 和目标日志，再把管理器传给新运行时的 `Runtime.New`（`SessionStartOptions.SessionManager`）。若没有父条目则按空白会话创建。没有文件时用应用索引展示，不假定日志已经存在。

`Session.Fork(entryID)` 只改变本会话的位置。`CreateBranchedSession` 会替换所用管理器的当前日志，不能在源会话持有的管理器上调用。新会话独立创建运行时、订阅和审批钩子，不继承源会话的未答授权、待处理输入或运行状态。两个会话随后可并行执行，但仍共享项目目录，见第 8 节。

`wakanda` 按来源会话和 `RequestID` 记录 Fork 意图、截点及生成的 `SessionID`。创建成功后更新侧栏并提供返回来源的入口。只有用户仍停留在发起操作的页面和版本时才打开新会话，否则只标记新会话，不抢焦点。重复请求返回同一结果。若生成日志后、登记索引前崩溃，先通过 SDK 清单核对来源和候选记录。无法唯一确定时提示核对，不自动创建第二份，也不删除日志。

## 7. MyGo 如何操作后台任务

### 窗口调用草图

空闲发送返回任务回执。运行中的补充和追问只返回输入接收状态。窗口拿到这两种不同结果，就能分别展示“等执行名额”和“PiG 待处理”。下列类型属于 `wakanda`，不使用 SDK 类型。

```go
type HistoryRef struct {
	Session        SessionRef
	Entry          EntryID
	ExpectedLeafID EntryID
}

type Desktop interface {
	OpenProject(context.Context, string) (ProjectID, error)
	NewSession(context.Context, ProjectID) (SessionRef, error)
	Providers(context.Context, AccountID) ([]Provider, error)
	Login(context.Context, LoginRequest) (CredentialResult, error)
	AnswerLogin(context.Context, PromptID, LoginAnswer) error
	Logout(context.Context, AccountID, ProviderID) (CredentialResult, error)
	RefreshModels(context.Context, AccountID) error
	Models(context.Context, ProjectID) ([]ModelRef, error)
	SelectModel(context.Context, SessionRef, ModelRef) (ModelSelection, error)
	SetThinking(context.Context, SessionRef, ThinkingLevel) (ModelSelection, error)
	Submit(context.Context, Submission) (Receipt, error)
	Spawn(context.Context, Submission) (Receipt, error)
	Steer(context.Context, RunRef, Input) (Delivery, error)
	FollowUp(context.Context, RunRef, Input) (Delivery, error)
	EditAndResend(context.Context, HistoryRef, Input) (Receipt, error)
	ForkSession(context.Context, HistoryRef, RequestID) (SessionRef, error)
	SelectVersion(context.Context, HistoryRef) (SessionSnapshot, error)
	CancelWaiting(context.Context, TaskID) error
	ResumeHeld(context.Context, TaskID) error
	Stop(context.Context, RunRef) error
	Decide(context.Context, TicketID, Decision) error
	WatchActivity(context.Context) <-chan ActivitySnapshot
	WatchSession(context.Context, SessionRef, Cursor) <-chan SessionUpdate
	Close(context.Context) error
}
```

`Input` 含请求标识、文字和附件。`Delivery` 区分 SDK 已接收和处理器已消费。`Receipt` 含任务 ID、目标会话和当前状态，表示应用已受理，不代表模型已回答或历史已保存。Fork 从消息角色或当前版本末尾确定截点，成功只返回新会话引用。

### 迟到的回执不能清空新草稿

窗口在 MyGo 主线程记录来源会话或新会话草稿的临时标识、草稿版本、`RequestID` 和页面代次，复制文字及附件后在后台提交。用户继续输入、更换附件或开始另一份编辑稿时，草稿版本随之改变。重试同一次操作复用原 `RequestID`。

回执只作用于发起操作的那份草稿。收到任务受理回执或 `queued`、`handled` 后，仅当来源、版本和请求仍匹配时才清空原稿。页面代次已变时，只更新来源会话和侧栏，不操作当前输入框或切换焦点。拒绝受理时保留原稿。已清空后又确认未启动，原输入可从来源会话手动恢复，不覆盖后来输入的文字和附件。无法确认是否执行时提示先核对历史。

### 登录和模型选择

设置页只调用 `wakanda`。账号决定凭据和模型目录，项目引用账号，会话保存自己的模型和思考等级。

1. **选择服务商。** `pigadapter` 从 `ModelRuntime.GetProviders()` 提取服务商及其支持的登录方式，包括尚未登录的服务商。`Models` 另列项目账号当前可用的模型。模型引用同时包含服务商 ID 和模型 ID。
2. **登录或登出。** `LoginRequest` 指定账号、服务商及 API Key 或 OAuth 登录方式。后台调用 `ModelRuntime.Login`。全局活动订阅只展示待答提示的非敏感信息。每次交互用独立的 `PromptID` 关联一次 `AnswerLogin`，不接受工具审批的 `TicketID`。取消登录上下文或退出应用会唤醒等待方并使提示失效。登出调用 `ModelRuntime.Logout`。
3. **确认变更。** `CredentialResult` 分开表示凭据变更是否提交和本地模型目录是否已同步。遇到 `coding.CredentialSynchronizationError`，按 `Operation` 显示“已登录”或“已登出”，另提示“模型列表刷新失败”。此时只通过 `RefreshModels` 重试 `ModelRuntime.Refresh`，不重复登录或登出。适配器不向外返回或记录包含 `Credential`、`Cause` 的原始错误。密钥、验证码和令牌只经一次性输入通道交给 SDK，凭据只由 SDK 存储，不进快照、日志或业务库。
4. **修改当前会话。** 只在会话空闲且可写时调用 `Session.SetModel` 或 `Session.SetThinkingLevel`，不传 `Persist`。无论调用是否报错，都重新读取 `Model()`、`AvailableThinkingLevels()` 和 `ThinkingLevel()`，用实际值构造 `ModelSelection`。读取失败则提示状态待确认，不显示未经确认的选择。变更只影响该会话之后的执行，不改其他会话和账号默认值。

### 每次执行只返回一个句柄

`pigadapter` 为本次运行返回一个 `Execution`，运行结束后不能再向它追加消息。更新包括待处理输入快照、正文、工具进度、审批申请和最终结果。下列类型都由 `pigadapter` 定义，历史操作通过空闲会话句柄完成，不依赖某个运行。

```go
// internal/backend/pigadapter
type Execution interface {
	Updates() <-chan Update
	Steer(context.Context, Input) (Delivery, error)
	FollowUp(context.Context, Input) (Delivery, error)
	Decide(ApprovalID, Decision) error
	Stop()
}
```

以工具审批为例，`pigadapter` 在执行前为这次申请分配 `ApprovalID`，通过 `Updates()` 发出工具名、实际参数和申请编号。`wakanda` 评估策略。需要用户确认时，它向窗口签发 `TicketID`。用户答复后，应用核对运行编号并一次性消费票据，直接调用所属执行的 `Decide`。适配器唤醒对应的执行前钩子。过期、重复或未知的申请不能放行。

`pigadapter` 在后台 `Session.Send` 前调用 `Session.Subscribe`。同步监听器只提取要保留的字段，写入本次执行的缓冲区并唤醒读取方。普通进度可以合并为最新完整值，审批和终态保留到消费或失效。不要同时启用 `Session.Events()`，否则还要持续读取和处理 `AcknowledgeEvent`。等待审批只能发生在执行前钩子，不能发生在事件监听器。

`pigadapter` 合并正文增量，用最终正文替换同一条临时消息。工具进度 `PartialResult` 是累计结果，按调用 ID 替换。`TurnEndEvent` 只表示内部一步结束，`AgentEndEvent` 后还可能重试。`Execution` 的最终更新包含本轮执行结果和历史写入情况。`wakanda` 再附上任务状态的保存结果，按第 5 节分别展示。

### 界面刷新和重新订阅

根视图用 `WatchActivity` 显示所有项目的运行、等待名额、待审批、登录提示和未读结果。未聚焦会话的审批也能在这里答复。`WatchSession` 只订阅当前会话的详情，分开显示待补充和待追问的输入。每条消息使用稳定的行标识，同一 `RunID` 下的多条回答不能互相覆盖。

MyGo 主线程捕获 `ui.Current()`。每个订阅最多保留一个尚未执行的 `Context.Post`，不按每个文本片段投递一次刷新。

1. 后台按 `SessionRef + TaskID + RunID` 区分各次执行，按游标顺序把详情增量合并到最新完整视图。全局订阅可直接替换完整快照。只有已合并的中间画面可以跳过，不能丢弃尚未合并的正文、待答请求或最终结果。
2. 在订阅锁内更新不可变快照和游标。仅当没有待执行的刷新时设置通知标记，解锁后调用 `Context.Post`。渲染较慢时，后续更新只替换待显示的快照。
3. 主线程在同一临界区取出最新快照并清除通知标记，解锁后渲染。此后到达的新状态会再次触发通知。渲染前核对订阅代次、会话和所选版本，避免从 A 切到 B 再回到 A 时显示第一次订阅的结果。

切换页面只取消旧详情订阅。返回时从已应用的游标补齐事件。若游标过期、增量不连续、版本变化或进程重启，先获取与游标对应的完整快照，再接后续事件。关闭订阅只释放视图资源，慢窗口不阻塞 SDK 回调或其他观察者。

## 8. 共享工作区、授权与安全

一个会话的独占执行并不能阻止另一个会话修改同一文件。并行生成与文件写入分别控制。

### 设置、审批和执行共用一份工具清单

`pigadapter` 为每个受控工具定义稳定标识、SDK 名称、直接或嵌套调用方式、动作类别和实际参数解析规则。`wakanda` 根据动作类别和项目权限决定是否开放、是否需要审批。设置页的选项、审批摘要和适配器的 `AllowedTools` 均从这份清单及授权结果生成。窗口不维护另一份工具名映射。无法识别的工具、动作或参数一律拒绝。

- **默认纯对话。** 显式设置 `ProjectTrusted` 指向 `false`，使用 `coding.NoResources` 并提供应用提示词，不加载项目扩展、MCP 或自动发现的指令。使用 `NoTools: "all"`，不混用白名单或工具修饰项。两组工具名称都必须为空。信任项目不等于允许工具调用，演示界面的“始终授权”不得作为真实默认值。
- **核对实际能力。** 只在会话空闲时重建工具集合。创建、恢复、重建会话和变更工具配置后，分别核对 `ActiveToolNames()` 和 `CallableToolNames()`。前者是当前直接可用的工具，后者还包括可嵌套调用的 `deferred` 和 `codemode` 工具。按各自的预期集合检查，不假定两者相等。不匹配时禁用工具，只有核实纯对话配置后才可继续。
- **执行前审批。** `pigadapter` 通过 `coding.NewRuntime` 创建运行时，在 `Runtime.New` 或 `Runtime.Open` 的 `SessionStartOptions.BeforeToolCall` 中拦截调用。`ToolExecutionStartEvent` 只代表准备调用。钩子解析实际参数，等待本次执行的决定。拒绝时返回 `agent.ToolCallHookResult{Block: true}`。超时、取消、窗口关闭和过期答复一律不放行。并行子任务不继承父任务的一次性授权。

### 两个会话操作同一个文件

审批显示项目、会话、动作、真实目标和差异。等待审批时不持文件锁。通过后，受控工具按目标文件的真实身份取得写入权，再核对项目边界、授权参数和批准时的文件版本。新文件按真实父目录和目标文件名保护，创建前复查目标。若文件已变更，要求重新检查差异。多文件按稳定顺序取得写入权。文件写入锁独立于第 5 节的状态锁。

即使项目目录包含应用目录，工具也不能读写应用配置和数据目录、SDK 凭据、会话日志、`workspace.db` 及其关联文件。目录遍历和搜索也要排除这些目标，不得通过路径别名、链接或嵌套项目绕过限制。用户审批不能解除这项保护。

前置钩子不是文件系统沙箱。无法在实际执行处保证检查与访问对象一致时，禁用对应内置工具，改由 SDK `ExtraTools` 注册受限实现。无法限制的工具保持关闭。自由命令和未经隔离的扩展默认关闭。

## 9. 会话恢复、资源回收与退出

### 按需打开和回收会话

启动时先取得单实例锁，读取 `workspace.db` 索引并执行第 5 节的中断恢复。侧栏不为每条历史创建运行时。打开会话、执行任务或访问模型设置时才加载对应资源。数据库或 SDK 初始化失败时，桌面和外观设置仍能打开，受影响的功能显示原因和重试入口。数据库不可用时不启动未登记的任务。

`pigadapter` 按真实项目目录创建服务，使用 `Registry().GetAvailable()` 与 `coding.BuildModel` 解析模型选择。`Runtime.ListSessions()` 按 SDK 默认目录规则列出会话，不自行推导 JSONL 路径。按第 4 节核对账号、会话 ID、`CWD` 和日志身份，只把已验证的路径交给 `Runtime.Open`。重开后核对实际会话和第 8 节的两组工具。目录或日志不匹配时只停用该会话。

恢复时不传首页默认模型覆盖已有选择。缺少历史模型或凭据时允许阅读，相关任务等待用户处理。完整当前分支从 `Session.SessionManager().GetBranch()` 投影。`Session.Messages()` 是模型当前上下文，可能已经压缩。新会话尚无历史文件时以应用索引展示。已有历史记录丢失时不得擅自新建同 ID 会话。

超过常驻句柄上限时，优先回收最久未用的非聚焦空闲会话。只选没有执行、审批、历史操作和在途调用且事件已处理完的句柄。登记为关闭中后，先退订，再依次释放该会话的 `Session`、`Runtime` 和借用模型资源的 `AgentSessionServices`。关闭完成才释放写入权。回收不删除历史，不关闭其他会话仍在借用的 `ModelRuntime`。

### 普通退出只清理一次

`cmd/wakanda-pig` 让主窗口的 `Window.OnClose` 和应用的 `App.OnBeforeQuit` 共用同一退出流程。切换页面或关闭设置页不触发退出。

1. 清理完成前，每次普通关闭都调用 `PreventDefault()` 保留窗口。第一次请求在后台开始 `Desktop.Close`，后续请求共用同一结果。窗口线程不等待清理，也不重复停止或释放资源。
2. `wakanda` 停止受理和领取，保留尚未启动的任务。撤销审批，取消登录和待答提示。按第 5 节并行停止各运行，等待执行、登录和其他正在使用资源的操作退出。完成后依次关闭会话、账号级服务容器和数据库。
3. 清理完成后标记为已关闭，再调用 `App.Quit()`，让后续关闭回调直接放行。若等待超时，窗口列出仍在停止的会话，允许继续等待或明确选择强制退出。超时不代表工作协程已经退出，不提前释放它们使用的资源。强制退出后按崩溃恢复处理。

### Windows 注销和关机

`OnBeforeQuit` 收到 `QuitEvent.SessionEnding == true` 时，系统退出不可否决。先记录系统正在结束会话，再在回调的有限时间内同步执行必要的停止和收尾步骤。若普通清理已开始，只推进同一流程，不重做已经完成的步骤。`CloseEvent` 没有 `SessionEnding` 字段，后续 `OnClose` 读取已记录的状态并直接放行。

系统可能在回调返回后立即终止进程。此路径不弹对话框，不依赖 `Context.Post` 或新启动的异步任务。任务状态和历史在运行期间持续提交，重启后按最后已保存的记录核对，不能留到关机时才保存。

## 10. 首版交付与验证

### 首版验收场景

以下是桌面应用接入后必须通过的场景。独立实验已覆盖的部分列在下一节。

1. **多项目并发。** 两个同名项目目录各开两个会话。让四个会话使用相同的工具调用 ID，同时等待审批。切换页面、拒绝或停止其中一个任务不影响其他任务。
2. **原生输入。** 在审批期间先提交 FollowUp 再提交 Steering，检查下一次模型请求先收到补充，后续追问看到分析结果。只产生一个桌面任务。覆盖相同正文、重复点击、处理器已消费和过期运行。
3. **编辑重发。** 覆盖首条、中间、当前末尾和含附件的用户消息。取消编辑、过期版本或无效目标不能追加。编辑后验证模型实际收到的上下文、版本切换和重启恢复。工具权限不因导航而扩大。
4. **独立 Fork。** 覆盖当前版本、历史回答和用户消息之前。创建不调用模型。新旧会话 ID 不同，源日志不变，可各自发送和重开。验证空白分叉、重复请求和登记中途崩溃。
5. **名额与恢复。** 不同会话能同时领取，同一会话不能积压多个任务。启动独立子任务，检查并发名额和审批归属。在领取后、SDK 开始后、终态提交前中断进程，验证恢复分类和不自动重放。
6. **日志独占。** 并发打开同一会话只产生一个可写句柄。通过目录联接、硬链接或不同 ID 指向同一日志，不能获得第二份写入权。覆盖首次生成日志、打开失败重试、编辑重开、回收和迟到的关闭请求。
7. **收尾竞态。** 让补充、追问分别与停止及自然结束重叠。同步队列回调不能死锁。每次请求只得到一份结果。未消费输入可取回，下一次发送不夹带上一轮的输入。
8. **执行与保存。** 分别模拟受理失败、模型返回错误消息但 Go 错误为空、工具失败后模型继续回答、日志不可写和 SQLite 终态提交失败。检查草稿、可见回复及两种保存提示。无法确认结果时禁止继续写入，重开核对前不重试。
9. **慢窗口与切换。** 快慢两个观察者最终看到相同的正文、审批和任务结果。暂停主线程期间每订阅最多一个待执行刷新。连续切换 A、B、A 和历史版本，旧增量不回写，其他会话的审批仍可答复。
10. **草稿归属。** 等待发送、编辑或 Fork 返回时继续输入、更换附件、切页或另建草稿。旧回执不清新稿、不切换焦点。确认未启动的输入可手动恢复。
11. **登录与模型。** 覆盖 API Key、OAuth、取消、迟到的答复，以及凭据已提交但刷新失败。检查只重试刷新，日志、快照和业务库不含密钥。验证模型切换失败和思考等级被 SDK 调整时显示实际值，其他会话与全局默认值不变。
12. **工具边界。** 对照设置、审批和两组实际工具名。注入额外嵌套工具必须阻止调用。经搜索和路径别名也不能访问受保护文件。两个会话获准修改同一文件时，后执行者不能用旧差异覆盖新内容。
13. **退出与降级。** 模拟后端启动失败，桌面和外观设置仍可用。审批和登录等待期间连续关闭窗口、触发应用退出，只执行一次清理。覆盖超时继续等待、明确强退和 Windows 注销。未退出的工作协程不能失去资源。
14. **依赖方向。** 在第 2 节两种构建配置下检查导入和公开签名。用故意违规的测试包证明检查能拒绝桌面直连 PiG、适配器反向导入、辅助包绕行和导出 SDK 类型。

### 已有证据与尚待验证的部分

源码基线为 `minimax-code` 的 `aa75e51e4369`、`PiG` 的 `940fde655fa4`、`wakanda-pig` 的 `3ee63636c745` 和 MyGo `v1.0.0-beta.9`。原生追加见 PiG 的 `coding/session_prompt.go`、`coding/session.go` 和 `agent/agent_loop.go`。历史操作见 `coding/session_tree.go`、`coding/session_ops.go`、`coding/runtime_replacement.go` 及 `internal/codingagent/session_branch_runtime.go`。最后一个文件用于核对行为，应用不导入 PiG 的内部包。MyGo 线程约束见 `docs/ui/views.md`。

会话启动和工具范围见 PiG 的 `coding/runtime.go` 和 `coding/session_loadout.go`。凭据同步见 `coding/model_runtime_native.go` 和 `coding/model_runtime_credential_sync_test.go`。MyGo 的 `app.go` 和 `events.go` 分别定义退出顺序和事件字段。

在 PiG 仓库中可复查共享模型资源、会话行为和失败处理。

```powershell
go test -race -count=1 -timeout=90s -v ./coding -run '^Test(ServicesShareAnInjectedModelRuntimeAndDoNotCloseIt|CreateAgentSessionSharesACallerModelRuntime|RuntimeListSessions|SessionSubscribePreservesOrderAndUnsubscribes)$'
go test -race -count=1 -timeout=90s -v ./coding -run '^Test(SendReportsFailedTurnOnMessageNotError|SendAbortedTurnIsNotAnError|PersistFailureFailsRun|ModelRuntimeCredentialSynchronizationErrorRetainsCommit|SessionQueueUpdatePrecedesAgentAdmission|WaitForIdleStaysPendingThroughEveryDeferredPrompt|SessionFlushEventsReleasesWithoutConsumer|SessionParallelPreflightAbortPreventsPreparedEffects)$'
```

上述两组测试已通过。`Send` 的模型失败和主动终止都可能返回空的 Go 错误。日志不可写时，`Send` 会返回错误。API Key 与 OAuth 测试在模拟刷新失败后直接读取凭据存储，确认登录已写入、登出已删除。队列测试验证了补充和追问的通知可以先于底层接收输入。

在另一个独立实验中，测试将日志路径指向目录再调用 `Prompt`。调用返回 `EISDIR`，监听器仍收到 `AgentSettledEvent`。这说明结算事件不能证明写入成功。桌面方案仍使用 `Send`。

在桌面仓库外用同一个 Go 调用方对照两种设计。两组都用 PiG 的 `ai.NewFauxProvider` 模拟模型，实际执行 SDK 会话、工具写入和历史重开。原型工作区中的两条命令均通过。

- 原设计保留额外的本地接入包，运行 `go test -tags=split -race -count=3 ./...`。
- 简化设计由适配器直接调用 SDK，运行 `go test -race -count=3 ./...`。

两组对照结果如下。

- **并发与审批。** 两个同名项目目录各开两个会话，共用账号模型资源，各自独占运行时。四个会话使用相同的工具调用 ID，同时等待审批。决定前没有文件产生。取消 A1、拒绝 B2 后均未写入，获准的 A3 和 B1 在各自项目写入不同内容的 `result.txt`。未知、重复和过期答复均被拒绝。
- **回复与恢复。** 流式文本与最终回复一致。关闭后重新打开 A3、B1 和 B2，回复归属正确，直接和嵌套工具均禁用。用 A 的目录查询 B1 失败。纯对话能完成，模拟的模型失败被识别为失败。
- **接口与依赖。** `go list` 显示简化组仅 `pigadapter` 直接导入 PiG。`go doc -all ./pigadapter` 显示公开签名不含 SDK 类型。两组调用方相同。简化组只维护 `Execution`，不再需要第二套事件通道、审批令牌转换和停止方法。这里比较的是接口和依赖，不是性能。

另在桌面仓库外用 `session_features_test.go` 验证第 5 至 6 节。实验从 PiG 工作区运行，使用真实会话与临时项目，仅模型为 `ai.NewFauxProvider`。`go test -race -count=3` 通过。

- **同次发送。** 在工具审批时先提交 FollowUp，再提交 Steering。模拟模型的下一次请求只收到原问题和补充，再下一次请求才包含分析结果和追问。只调用一次 `Send`。空闲时直接调用 `FollowUp` 返回 `queued`，没有启动模型。
- **停止。** 对照实验中，只取消运行时曾出现补充已写入历史、追问仍待处理的情况。在同一审批点先调用 `ClearQueue()` 再取消，下一次发送未携带这两条输入。这不保证撤回已消费的消息。
- **编辑。** 分别验证首条、中间和末尾尚未回答的用户消息。模型只收到应保留的前文和新问题。中间消息改写后，重开同一会话能切换新旧版本。只切换版本而不追加时，重新加载的日志仍默认指向最后写入的版本。
- **Fork。** 从旧版回答、用户问题之前和当前版本末尾分别创建新会话，检查模型收到的历史和重新打开后的回复。原会话 ID、所选版本和原文件内容均未变化。从首条问题之前分叉没有自动发送，空白会话尚未生成日志文件。

第 5 节 SQL 在内存 SQLite 中验证了不同会话并发、同会话唯一、编辑目标必填、请求去重、过期运行和重启分类。Steering、FollowUp 与 Fork 不能作为独立任务入库。依赖图已核对两个本地包的单向引用和外部 SDK 的位置。

以上证据来自 SDK 测试和独立实验，桌面应用尚未接入。真实服务商登录与模型请求、附件往返、同一日志的多路径打开、收尾与追加竞态、同文件并发写入、进程强退及 MyGo 界面和系统退出流程，仍需在桌面实现中验证。
