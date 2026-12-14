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

Go 的 `internal` 规则不能强制同级包的引用方向。实施时在持续集成中用 `go list -json ./...` 检查 `Imports`、`TestImports` 和 `XTestImports`，包含子包。检查本仓库内的依赖路径，禁止通过辅助包绕过相邻层。另查适配器的导出类型和方法签名，防止调用者必须认识 SDK 类型。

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

同一账号下只共享 SDK 明确支持注入的 `ModelRuntime`，由账号级服务容器持有。它负责模型目录和认证。会话服务借用它，但不负责关闭它。不同账号分别使用专属 `AgentDir` 和模型资源。会话设置不写全局默认模型。无运行、无待答请求且事件已处理完的空闲会话可被回收，之后通过 SDK 重开。

### 哪些数据落盘

1. **Wakanda 的 `workspace.db`。** SQLite 保存项目、会话索引、Fork 来源、所选版本、独立任务的状态和回执。仅等待执行名额的任务保留一次启动所需的输入与参数，确认结算后移除正文。没有会话内的消息顺序、优先级或重排表。
2. **PiG 的会话日志。** SDK 唯一负责写入用户消息、助手回复、工具记录和分支。应用通过 SDK 读取，不解析或改写 JSONL。`AgentDir` 使用应用专属的用户本机数据目录，认证内容不进入 `workspace.db`。
3. **进程内存。** PiG 持有未消费的 Steering 和 FollowUp。Wakanda 只保留显示快照、运行内去重回执、草稿、流式正文和审批票据。待处理输入不承诺跨重启送达，不自动重放。诊断日志不写提示词、令牌或原始工具输出。`appearance.json` 由外观模块维护。

## 5. 会话内由 PiG 处理输入，跨会话由 Wakanda 分配名额

### 启动与追加是两种命令

- **空闲发送。** 窗口提交新任务。获得名额后，`pigadapter` 订阅事件，在后台调用一次阻塞的 `Session.Send`。同一会话不会并发启动第二个 `Send`。
- **执行中追加。** 绑定用户操作时看到的 `RunRef`。普通发送调用 `Session.FollowUp`，选择“补充当前任务”调用 `Session.Steer`。正在等工具审批时也能追加，追加不等于批准该工具。两者都沿用当前模型和权限，不申请新名额，不插入 `tasks`，不启动另一轮 `Send`。
- **投递状态。** `queued` 只表示 SDK 已接收，`handled` 表示输入处理器已消费，无需再次发送。通过 `QueueUpdateEvent` 更新两类待处理文本，用 `GetSteeringMessages()` 和 `GetFollowUpMessages()` 重建快照。队列通知可能早于模型收到输入。只把 SDK 已记录的消息显示为历史，不按文本匹配去重。
- **状态变化。** 在等待名额、准备、停止、切换版本或收尾时保留新草稿。检查目标运行仍有效且 `Session.IsStreaming()` 为真才允许追加。旧运行失效时提示重新确认，不把追加降级为新任务。空闲调用 `FollowUp` 也可能返回 `queued`，却不会自动启动模型。

`pigadapter` 不持锁等待 `Send`，否则无法追加或停止。每次执行单独控制追加入口，按 `RequestID` 合并重复点击。收尾时关闭入口，等已开始的追加返回，再核对 SDK 待处理输入。回调只发布快照，不在回调中调用清理或等待审批。SDK 决定输入优先级和每次消费的条数。

### 独立任务的启动与结算

1. **受理。** 每个会话最多保留一个等待或执行中的独立任务。相同 `origin_id + request_id` 和内容返回原回执，内容不同则拒绝。并行任务在一个事务内创建子会话索引和任务，按来源会话去重。普通发送若与另一窗口操作冲突，保留草稿，不能偷偷转为追问。
2. **分配名额。** 在有等待任务的项目间轮转，再选择项目中等待最久的会话。建议默认允许四个会话同时执行，可配置，不是 SDK 限制。等待审批的任务仍占用原名额。追加、审批和停止不需要新名额。
3. **领取。** 在短事务中把 `waiting` 条件更新为 `claimed`，同时生成 `RunID`。只有命中一行的执行器获得资格。开始前核对项目、模型、历史位置和权限上限。把 `claimed` 更新为 `running` 并提交后才可改变历史位置或发送。不能持有数据库事务等待模型或用户。
4. **结算。** `pigadapter` 等待 `Send` 返回、`WaitForIdle` 和 `FlushEvents` 完成。回收尚未消费的输入后，发出一次最终结果并关闭更新通道。无法确认收尾时标为结果不明，不复用会话实例。`wakanda` 按 `TaskID + RunID` 提交唯一终态，再释放名额。一次执行可包含多次模型请求、工具调用和追问。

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

- **停止运行。** `wakanda` 核对 `RunID`，标为 `cancelling` 并撤销未决票据。`Execution.Stop()` 先禁止新追加和工具放行，等已开始的追加返回，再调用 `Session.ClearQueue()` 取回还未消费的用户输入，随后取消上下文并调用 `Session.RequestAbort()`。不能只取消上下文。
- **收尾。** `Send` 返回且会话空闲后再次核对待处理输入，清理残留并刷新事件。取回的文本标为“未处理”，供用户手动复制，不自动重发，不覆盖草稿。清理和消费可能并发，已写入历史的输入以 SDK 为准。停止不回滚文件操作。旧执行的停止请求不能影响新运行。
- **取消等待。** 只按 `TaskID` 取消 `waiting` 或 `held`。已领取则返回最新状态。停止任务树或项目是独立操作，先暂停目标范围的新领取，再取消匹配的执行。单次停止不连带其他会话。
- **启动恢复。** 取得单实例锁后，把 `waiting` 和尚未进入 SDK 的 `claimed` 改为 `held`。用户确认后才可重新申请名额。`running` 或 `cancelling` 改为 `uncertain`，对照 SDK 历史后由用户确认已核对，记为 `reviewed`。不重投旧输入或审批。需要再次执行时创建新请求。
- **写入失败。** 受理未提交就不启动，保留草稿。无法保存终态时冻结该会话并提示。SQLite 与 SDK 日志没有跨存储事务，不能承诺外部副作用恰好一次。

## 6. 编辑历史消息与 Fork 会话

历史操作以已保存的 `EntryID` 为准。`Session.SessionManager().GetBranch()` 提供当前路径，`GetBranch(entryID)` 提供到指定条目的路径。`UserMessagesForForking()` 可取用户条目的 ID 和文字，但可能包含其他版本的内容。适配器按所选路径校验身份和角色，不把整份列表当成当前对话。

修改历史位置、切换版本和创建 Fork 与同一会话的启动操作互斥。执行中允许查看历史和准备草稿，提交前须等执行结束或由用户明确停止。等待名额、待审批、压缩中或存在未处理输入时不能移动历史位置。提交时再次核对 `ExpectedLeafID` 和目标条目，已变化则保留草稿并刷新。其他会话不受影响。

### 编辑并重新发送，保留同一会话的多个版本

1. 用户在自己发出的历史消息上选择“编辑并重新发送”。窗口复制原文到编辑区，保留已有草稿。取消编辑不调用 SDK，不改变历史。助手、工具和系统消息不提供编辑入口。附件必须明确保留、替换或移除，不能只取文本后静默丢弃图片。
2. 用户确认后，`wakanda` 创建一个 `edit` 任务，记录目标、原版本末尾和新输入。等获得名额、通过校验并进入 `running` 后再改变位置。重复提交相同 `RequestID` 只执行一次。
3. `pigadapter` 调用 `Session.NavigateTree(ctx, userEntryID, coding.NavigateTreeOptions{Summarize: false})`。对用户消息，SDK 会移动到该消息的父条目并返回旧文本。关闭摘要，避免把旧答案写回新上下文。检查错误、`Cancelled`、`Aborted` 和实际 `LeafID()`。若目标本身就是当前末尾，导航会直接返回。此时关闭旧句柄，通过 `coding.SessionManagerFor` 重开同一日志，复核目标后调用 `SetLeafID(entry.Base().ParentID)`，用该管理器重建会话。父条目为 `nil` 表示回到第一条消息之前。不能只修改活跃管理器的指针而继续使用旧模型上下文。
4. 重新核对模型、可用工具和当前权限。只提交一次用户确认的新内容，使用 `Session.Send` 或带图片的 `SendContent`。新消息和回答构成同一 `SessionID` 下的新版本，旧消息及其后续记录留在原分支。不会自动重跑旧工具，也不会撤销旧工具的文件变更。新工具调用需重新授权。
5. 在改写处提供“上一版本 / 下一版本”。只查看时按版本末尾读取历史，不触发模型。选择继续对话时，将 SDK 定位到对应的已完成回答或完整分支末尾，再发新输入。窗口按版本重新获取快照，忽略旧版本迟到的增量。

例如原会话依次讨论“项目背景”“日志错误”“修复方案”。改写第二个问题时，模型只看到项目背景及其回答、改写后的问题。切回旧版本，仍能看到原问题和修复方案。

导航失败不一定意味着原位置没变。尚未发送时，复查实际位置并恢复原版本，保留编辑稿。若已经开始发送或无法确认写入结果，标为 `uncertain`，展示两条历史供核对，不自动重试。仅切换版本不一定改变下次打开时的默认末尾，应用索引记录所选版本和选择时的日志末尾。重新打开时先验证两者，遇到更新或缺失时以实际历史为准并提示。

### Fork 会话，创建新的独立历史

- **从会话菜单 Fork。** 复制当前选中版本的完整路径，不复制其他版本。
- **从已完成的助手回答 Fork。** 包含这条回答及之前的历史，不包含其后的内容。工具调用未闭合的中间消息不能作为截点。
- **从用户消息 Fork。** 复制该消息之前的历史，将该消息放入新会话的输入框，等待用户确认。首条用户消息之前没有对话时，新会话只有草稿。任何 Fork 操作本身都不发送消息。

`pigadapter` 用目标会话专属的服务，通过 `coding.SessionManagerFor` 和已验证的 `ResumePath` **单独加载**来源日志。核对来源 ID、目录和截点后，在这个独立管理器上调用 `CreateBranchedSession(anchorID)`，再把管理器传给新运行时的 `Runtime.New`（`SessionStartOptions.SessionManager`）。只接受 SDK 返回的新会话 ID。若没有父条目则按空白会话创建。尚无对话的分叉可能延迟生成文件，此时用应用索引展示，不假定日志已经存在。

`Session.Fork(entryID)` 只改变本会话的位置。`CreateBranchedSession` 会替换所用管理器的当前日志，不能在源会话持有的管理器上调用。新会话独立创建运行时、订阅和审批钩子，不继承源会话的未答授权、待处理输入或运行状态。两个会话随后可并行执行，但仍共享项目目录，见第 8 节。

`wakanda` 按来源会话和 `RequestID` 记录 Fork 意图、截点及生成的 `SessionID`。创建成功后在侧栏打开新会话，提供返回来源入口。重复请求返回同一结果。若生成日志后、登记索引前崩溃，先通过 SDK 清单核对来源和候选记录。无法唯一确定时提示核对，不自动创建第二份，也不删除日志。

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
	Models(context.Context, ProjectID) ([]ModelRef, error)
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

`Input` 含请求标识、文字和附件。`Delivery` 区分 SDK 已接收和处理器已消费。失败时保留草稿。`Receipt` 含任务 ID、目标会话和当前状态。Fork 从消息角色或当前版本末尾确定截点，成功只返回新会话引用。模型使用提供商和模型 ID 的组合。选择新模型只影响下一次独立执行。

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

`pigadapter` 合并正文增量，用最终正文替换同一条临时消息。工具进度 `PartialResult` 是累计结果，按调用 ID 替换。`TurnEndEvent` 只表示内部一步结束，`AgentEndEvent` 还可能重试。适配器结合本轮 Go 错误、最后一条助手消息的 `StopReason` 和实际取消结果区分完成、失败、取消、截断与结果不明。即使 `err == nil`，停止原因 `error` 也必须报告失败。

### 界面刷新和重新订阅

窗口根视图维护全局活动订阅，分别显示正在执行的会话、等待名额的会话、待审批请求和未读结果。当前会话另有详情订阅，区分“待补充”和“待追问”，不把它们计为独立任务。同一 `RunID` 下可能有多条回答，流式正文按消息分别合并，不能用最后一条回答覆盖先前的分析。

切换页面只取消旧详情订阅。返回时按会话内递增的事件游标补齐。游标过期、版本改变或进程重启则先取完整快照，再接新事件。快照和游标必须对应同一版本。

事件按 `SessionRef + TaskID + RunID` 路由。MyGo 主线程捕获 `ui.Current()`，后台用 `Context.Post` 合并刷新。执行刷新时再次核对详情订阅代次和所选历史版本，防止切走又切回后渲染过期数据。审批入口位于根视图，不随 `homeView` 切换消失。关闭订阅只释放视图资源。

## 8. 共享工作区、授权与安全

一个会话的独占执行并不能阻止另一个会话修改同一文件。并行生成与文件写入分别控制。

- 默认显式设置 `ProjectTrusted` 指向 `false`，使用 `coding.NoResources` 并提供应用提示词，不加载项目扩展、MCP 或自动发现的指令。纯对话使用 `NoTools: "all"`，不混用白名单或工具修饰项。验证 `ActiveToolNames()` 和 `CallableToolNames()` 都为空。演示界面的“始终授权”不得作为真实默认值。
- 开放工具时，`pigadapter` 按 `wakanda` 给出的权限上限配置精确的 `AllowedTools` 和 `SessionStartOptions.BeforeToolCall`。`ToolExecutionStartEvent` 只代表准备调用。钩子解析实际参数，等待本次执行的审批决定，拒绝时返回 `agent.ToolCallHookResult{Block: true}`。超时、取消、窗口关闭和过期答复一律不放行。
- 审批显示项目、会话、动作、实际目标和差异。等待时不持文件锁。通过后由受控工具按真实目标身份取得写入权，复核目录归属、文件版本和授权参数，再执行。若审批期间文件变更，要求重新检查差异。多文件按稳定顺序取得写入权。同名目录、路径别名和嵌套项目不能绕过冲突检查。
- 前置钩子不是文件系统沙箱。无法在实际执行处保证检查与写入一致时，禁用对应内置工具，改由 SDK `ExtraTools` 注册受限实现。自由命令和未经隔离的扩展默认关闭。并行子任务不继承父任务的一次性授权。

## 9. 会话恢复、资源回收与退出

`pigadapter` 按真实项目目录创建服务，使用 `Registry().GetAvailable()` 与 `coding.BuildModel` 解析模型选择。`Runtime.ListSessions()` 按 SDK 默认目录规则列出会话，无需自行推导 JSONL 路径。恢复时先核对账号、会话 ID 和 `CWD`，只把已验证的摘要路径交给 `Runtime.Open`，再核对 `Session.ID()`、`Session.CWD()` 与当前工具集合。目录或日志不匹配时停止该会话，不影响其他项目。

恢复时不传首页默认模型覆盖已有选择。缺少历史模型或凭据时允许阅读，相关任务等待用户处理。完整当前分支从 `Session.SessionManager().GetBranch()` 投影。`Session.Messages()` 是模型当前上下文，可能已经压缩。新会话尚无历史文件时以应用索引展示；已有历史记录丢失时不得擅自新建同 ID 会话。

仅在会话空闲时变更模型或重建工具集合。`SetModel` 不写账号的全局默认值，失败时重读实际会话状态。关闭空闲会话时先退订，依次释放该会话的 `Session`、`Runtime` 和借用模型资源的 `AgentSessionServices`。任务退出后是否保留空闲会话由容量策略决定，回收不删除历史。

程序退出时先停止受理和领取，保留尚未启动的任务，撤销待答请求，再按第 5 节的顺序并行停止各运行。清理使用独立的有期限上下文。未能确认完成的任务按结果待核对处理。最后关闭账号级模型资源和数据库。不得因为一个会话关闭而取消其他会话使用的模型资源。

## 10. 首版交付与验证

以下能力都列入首版验收。

1. **多项目并发。** 两个同名项目目录各开两个会话。所有会话能同时到达执行前审批。重复使用相同工具调用 ID。切换页面、拒绝或停止其中一个任务不影响其他任务。只有 `pigadapter` 直接导入 PiG。
2. **原生输入。** 在审批期间先提交 FollowUp 再提交 Steering，检查下一次模型请求先收到补充，后续追问看到分析结果。只产生一个桌面任务。停止后新输入不能夹带旧追问。覆盖相同正文、重复点击、输入处理器消费、过期运行、收尾时追加和重新订阅。
3. **编辑重发。** 覆盖首条、中间、当前末尾和含附件的用户消息。取消编辑、过期版本或无效目标不能追加。编辑后验证模型实际收到的上下文、版本切换和重启恢复。工具权限不因导航而扩大。
4. **独立 Fork。** 覆盖当前版本、历史回答和用户消息之前。创建不消耗模型调用。断言新旧会话 ID 不同，源日志不变，可各自发送和重开。验证空白分叉、重复请求和登记中途崩溃。
5. **名额与恢复。** 验证不同会话能同时领取，同会话不能积压多个任务。启动独立子任务，检查并发名额、草稿和审批归属。在领取后、SDK 开始后、终态提交前中断进程，验证恢复分类和不自动重放。另测两个会话写入同一文件的版本冲突。

### 已有证据与尚待验证的部分

源码基线为 `minimax-code` 的 `aa75e51e4369`、`PiG` 的 `940fde655fa4`、`wakanda-pig` 的 `3ee63636c745` 和 MyGo `v1.0.0-beta.9`。原生追加见 PiG 的 `coding/session_prompt.go`、`coding/session.go` 和 `agent/agent_loop.go`。历史操作见 `coding/session_tree.go`、`coding/session_ops.go`、`coding/runtime_replacement.go` 及 `internal/codingagent/session_branch_runtime.go`。最后一个文件用于核对行为，应用不导入 PiG 的内部包。MyGo 线程约束见 `docs/ui/views.md`。

在 PiG 仓库中可复查共享模型资源的所有权和会话行为。

```powershell
go test -race -count=1 -v ./coding -run '^Test(ServicesShareAnInjectedModelRuntimeAndDoNotCloseIt|CreateAgentSessionSharesACallerModelRuntime|SessionParallelPreflightAbortPreventsPreparedEffects|RuntimeListSessions|SessionSubscribePreservesOrderAndUnsubscribes)$'
```

上述 PiG 测试已通过。另在桌面仓库外用同一个 Go 调用方对照两种设计。两组都用 PiG 的 `ai.NewFauxProvider` 模拟模型，实际执行 SDK 会话、工具写入和历史重开。原型工作区中的两条命令均通过。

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

这些是独立实验，桌面应用尚未接入。真实模型、附件往返、收尾与追加竞态、同时写入同一文件、进程强制退出和 MyGo 端到端交互仍需在实现时验证。
