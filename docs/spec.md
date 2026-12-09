# go-trycatch 完善项目 — 设计规格（SSOT）

> **文档性质**：本文件是 go-trycatch 完善项目的**设计规格单一事实源（SSOT）**，是 L3 任务拆解与 L4 编码实现的**唯一依据**。所有行为定义均以可测试化表述给出。
> **设计权威来源**：`.agent-work-b652f803/reports/2026-12-08-design-converge.md`（L2-3a 设计收敛报告，architecture-designer 产出）。本文件为其无歧义转写，不发明新需求、不新增设计决策。
> **配套文档**：`docs/decision-log.md`（决策记录 ADR：DP1-DP7 / D1-D6 / Q5-Q6 / 双路径对比 / 风险登记）、`docs/open-questions.md`（非阻塞开放项）。
> **术语基线**：术语与 `.agent-work-b652f803/reports/2026-12-08-normalized-task.md` §3 术语映射一致。
> **日期**：2026-12-08　**语言**：spec 正文中文；代码标识符 / pseudocode 保持英文。

---

## 0. 文档说明

### 0.1 规范词义

本文件使用以下规范词，含义固定：

- **必须 / 禁止**：绝对要求；违反即验收 FAIL。
- **可以（条件）**：在括号内条件满足时允许。
- **维持**：保持现状行为，不修改。
- **修复**：消除已实测复现的缺陷。
- **偏离**：有意变更现状行为（须按 §6.7 签署门确认）。

禁止使用"适当""合理""尽量""应该""可能"等模糊词描述行为；本文件所有行为定义均落到语义矩阵（§6.4）的确定格值或验收标准（§8）的机器判定命令。

### 0.2 上游证据链引用约定

正文以 `[来源: <报告简称> <节号>]` 标注证据出处。报告简称：

| 简称 | 文件 |
|---|---|
| 收敛报告 | 2026-12-08-design-converge.md（设计事实唯一权威） |
| 规范任务单 | 2026-12-08-normalized-task.md |
| 验证报告 | 2026-12-08-validation-report.md |
| grill 报告 | 2026-12-08-grill-questions.md |
| 补充调研 | 2026-12-08-research-addendum.md |

源码行号引用已在起草时只读实核（见 §6.1 各代码定位）。

### 0.3 三件套文档职责边界

- **spec.md（本文件）**：行为规格 + 范围 + 验收 + 约束，回答"要做成什么样、如何判定完成"。
- **decision-log.md**：决策记录，回答"为什么这样定、否掉了什么、证据在哪、如何复议"。
- **open-questions.md**：非阻塞开放项，回答"哪些点待后续闭环、触发条件是什么"。阻塞项不写入 open-questions，直接 FAIL 上报。

---

## 1. 背景

go-trycatch（模块 `github.com/shengyanli1982/go-trycatch`）是一个通用性强、生产可用的 try-catch 错误处理库（单一职责，非多领域工具库）。它实现 try-catch-finally 模式，含：链式 Builder（`TryCatchBlock`：New/Try/TryCtx/Catch/Finally/ApplyOptions/Reset/Do）、泛型 API（TryWithResult/TryWithResultAndFinally/TryCatchR）、functional Options（WithContext/WithHooks/WithName）、对象 Pool（Reset + sync.Pool）与 Hooks 观测回调（OnTryStart/OnTryEnd/OnCatch/OnFinally）。[来源: 规范任务单 §1]

现状基线（已验证）：

- **性能**：热路径 ~8ns/op 0 allocs；error+catch ~28ns/op 1 alloc；panic ~113ns/op 1 alloc；Pool 模式 0 allocs。[来源: 规范任务单 §1；README Performance 表 206-214]
- **核心不变量**：finally 恰好执行一次（含 catch panic 路径——catchGuard 隔离后于 finally 之后重抛）。[来源: README:200；规范任务单硬约束 8]
- **依赖与基线**：零运行时依赖（go.mod 仅 testify 测试用）；语言基线 go 1.21；非 goroutine-safe by design。
- **发布与下游**：v0.1.0 已发布（pkg.go.dev，2026-07-05）；存在真实下游（Imported by 3 modules / 2 packages）。[来源: 验证报告 §0/§6.1]
- **测试规模**：53 个测试函数、24 个 benchmark、2 个 examples。

**触发本项目的关键事实**：grill 阶段以探针实测（go1.21.13 与 go1.26.11 双工具链 darwin/arm64 复现）发现库存在**可复现的核心不变量漏洞**——当 `Hooks.OnCatch` 或 `Hooks.OnFinally` 回调自身 panic 时，用户 `finally` 不被执行，直接违反 README:200 的公开保证与硬约束 8；现有 53 个测试无一覆盖。[来源: grill 报告 §0 红旗 / N1-N5 / 附录 A]

用户已就 4 个 P0 质询裁定（不得重开）：**Q1=A**（修 Hooks panic 隔离 bug + 补测试 + benchmark 举证）、**Q2=A**（接受本轮产出 + 六项 no-op 逐项标注复议入口）、**Q3=A**（补竞品扫描 + 维持拒绝 G3 倾向）、**Q4=A**（保留 I5-I9、暂缓 I10、I7 升级为 Do() 语义分支覆盖矩阵）。[来源: 黑板 SUMMARY；grill 报告 §5]

---

## 2. 目标

本项目交付"完整的设计和开发方案"文档链之 L2 层——设计规格（SSOT），并为 L3/L4 提供可执行依据。具体目标：

1. **修复 Q1 缺陷**：消除 4 个实测缺陷（N1-N4），使"finally 恰好执行一次"成为全路径定理，并以 26 行语义矩阵锁定修复后行为（§6.4）。
2. **锁定语义**：把既有未定义/未锁定的行为（finally panic 遮蔽、复合 panic 优先级、泛型路径 F1）转为显式契约并以测试固化。
3. **文档主张可执行化**：新增包级 godoc（doc.go）、3 个 godoc Example、README 图文一致性核查，使"文档主张 = 可执行证据"。
4. **决策可追溯**：D1-D6、Q5/Q6、DP1-DP7 全部裁定入 decision-log，含被否选项与复议入口。
5. **范围与验收冻结**：10 个文件级变更项（§7）、16 条机器可判定验收标准（§8）、9 项用户要求逐项裁定（§9）。

**成功判据**：M1-M16 全部 PASS（§8），其中 M13 仓库围栏要求 L4 变更文件集 ⊆ §7 清单。

---

## 3. 非目标

以下明确**不在**本项目范围内（绑定约束编号，继承 [来源: 收敛报告 §5.1 out-of-scope] 与 [来源: 验证报告 §5.2]）：

1. **性能优化**：**"性能无需优化"是本轮的合法结论，不是遗漏**。热路径 0 allocs/8ns 已近 runtime 地板（panic 路径距地板 ≈30% 且为功能成本；栈捕获 4.2–43x 成本），grill CL9 已闭合"性能无需优化"。本轮的性能相关工作 = **测量完备性**（补 default 分支 benchmark 盲区 + 修订门禁判定形态 + Q1 修复的 A/B 举证），**不是**优化。[来源: 收敛报告 §5.3 要求③；grill 报告 CL9]
2. **新功能域**：retry / circuit-breaker / rate-limit / 错误分类体系一律不做（硬约束 2 / HC1）。
3. **类型化 catch / 原值保留（G3）**：D1 维持拒绝，仅做拒绝操作化三件套（详见 §11、decision-log D1）。
4. **库内嵌栈捕获（G4）/ 库内嵌全局 sync.Pool（G5）/ log/slog 桥接 Option（G6/HC4）**：已拒绝（G4 触性能门禁；G5 收益≈0；G6 用户已明确拒绝）。
5. **API 导出面变更**：21 个导出标识符（顶层 11 + 方法 10）零增删改签名；私有符号更名除外（§6.5）。[来源: 补充调研 §3.7 C3 口径]
6. **抬高语言基线**：维持 go 1.21，不使用 1.22+ 特性（硬约束 3）。
7. **抬高 CI 触发分支**：workflow 维持 `push: [dev]` + `pull_request: [main]`，不扩到 feature 分支（属 L4 范围变更，需用户另行同意；本轮以 L3 任务顺序缓解，见 §10.4 / decision-log D6）。[来源: 收敛报告 §3.6；grill N13]
8. **examples/ 目录新增 demo**：维持现状 2 个 demo（D5 避免双载体漂移）。
9. **staticcheck 入 CI**：D3 暂缓，转独立 follow-up（§12）。

---

## 4. 术语与定义

术语与规范任务单 §3 术语映射一致；首次出现给出定义，后续用同一称呼。

| 术语 | 定义 |
|---|---|
| 通用库 | 通用性强、生产可用的 try-catch 错误处理库（单一职责，非多领域工具库） |
| 高性能处理大量任务 | 高并发调用场景下的低延迟低分配执行（ns/op、allocs/op 指标；热路径 0 allocs、sync.Pool 复用） |
| 优雅错误处理 | panic→error 转换、catch panic 隔离（catchGuard）、finally 恰好一次不变量、errors.Is/As 留给使用方 |
| 日志记录 | 观测性接入点（Hooks 回调，机制/策略分离；非内嵌日志框架） |
| 配置管理 | 库级构造期配置（functional Options 模式；非配置文件/应用级配置系统） |
| 设计模式架构 | 现有模式之完善：链式 Builder（TryCatchBlock）、functional Options、对象 Pool（Reset+sync.Pool）、泛型 API |
| 最小可行设计元约束 | 每个新增抽象须论证现有机制不足；不为不可能场景加守卫；benchmark 证据驱动（HC5：不过度思考/过度设计/防御性编程） |
| **guard（本规格新增术语）** | 泛化自 `catchGuard` 的私有隔离器：在 defer/回调调用点用 `defer{recover()}` 捕获 panic 原值并返回，使被包裹函数之后的语句不被跳过。含 `guardErr`（服务 `func(error)` 形态）与 `guardVoid`（服务 `func()` 形态）两种（§6.5）。 |
| **pendingPanic（本规格新增术语）** | `Do()` 内原 `catchPanicErr` 局部变量更名并语义扩展：记录**首个 hook panic 或 catch panic**（catch 优先，见 DP4），在共享尾部经既有重抛点传播。 |
| **call-site guard** | 在函数调用发生的**当前作用域**（Do body / defer 体）用 guard 包裹调用点，使 panic 不流入 defer 顶层 recover 的 panic 分支（DP2 修 OnTryEnd 吞 error 的手法）。 |
| **F1（finally 遮蔽语义）** | 原生 Go defer 语义：finally 的**活体 panic**（正在传播、未被 recover）遮蔽此前被捕获的一切重抛与返回值（DP3 裁定维持，测试锁定）。 |
| **M9' 判定集（门禁 benchmark；"门禁行"= 判定集内的行）** | 性能门禁判定所用的 benchmark 集合，**以 §8 M9'-① 枚举为判定口径**：Do_NoError/Do_Error/Do_ErrorWithFinally/Do_Panic/Do_ContextCancelled/Do_NilTry/PoolReuse 7 行 + TryWithResult*/TryCatchR*（单列，allocs 同须整数严格相等）。README Performance 表 7 行（Do_NoError/Do_Error/Do_ErrorWithFinally/Do_Panic/TryWithResult/TryCatchR/PoolReuse）仅作为**公开基线数值出处**，其成员集合与判定集不重合（README 含泛型 2 行、无 Do_ContextCancelled/Do_NilTry 2 行）。本规格一律以 M9' 判定集为准，不以裸词"门禁 7 行"指代成员集合（OQ-2 裁定口径，评审阶段已吸收）。受 P3 性能门禁约束（§10.2）。 |
| **同机 A/B** | 性能判定方法：基线 commit vs 修复 commit，在同一台机、同 GOTOOLCHAIN、`-count≥5` 取中位数比较（§6.9 / §10.2）。 |

---

## 5. 硬约束与已裁事项（不得重开）

### 5.1 硬约束基线（优先级从高到低）

[来源: 规范任务单 §1；收敛报告 §1.3]

1. **元约束（HC5）**：不过度思考、不过度设计、不防御性编程——任何新增抽象/机制须论证"现有机制为何不够"；性能提案须附 benchmark 证据。
2. **单一职责（HC1）**：深耕 try-catch，禁止扩展新功能域。
3. **语言基线**：go 1.21，不强制升级；CI 矩阵 1.21.x–1.25.x × ubuntu/macos/windows 须全绿。
4. **零运行时依赖（P1'）**：库零日志能力；优先标准库。
5. **API 100% 向后兼容（P2）**：新功能只做增量，不改既有签名与语义。**唯一例外 = B1 注记（§6.7），须用户显式签署确认**。
6. **性能无回归门禁（P3）**：热路径与 error 路径 ns/op、allocs/op 相对 README 基线波动 ≤±5%，allocs/op 整数不得增加；**ns/op 仅同机可比**。
7. **finally exactly-once 不变量（硬约束 8）**：任何设计变更不得破坏。
8. **HC5 不过度设计**：贯穿所有增量项审查（decision-log 风险登记与 HC5 总表）。

### 5.2 用户已裁事项（直接采纳，不重开）

| 裁定项 | 结论 |
|---|---|
| Q1 | A：修 Hooks panic 隔离 bug + 补测试 + benchmark 举证 |
| Q2 | A：接受本轮产出 + 六项 no-op 逐项标注复议入口 |
| Q3 | A：补竞品扫描 + 维持拒绝 G3 倾向（D1 本层签署终裁） |
| Q4 | A：保留 I5-I9、暂缓 I10、I7 升级为 Do() 语义分支覆盖矩阵 |
| P1' | 库零日志能力 |
| P2 | API 100% 向后兼容（唯一例外 B1，须签署） |
| P3 | 性能门禁 ±5% + allocs 整数不增（ns/op 仅同机） |
| P4 | 维持英文 README + 中文代码注释；每个导出符号有以符号名开头的完整 doc comment |
| P5 | 调研参照系三类（错误处理库/高性能范本/工程质量标杆），1000+ stars 且附证据 |
| 基线 | go1.21；零运行时依赖；HC5 不过度设计 |

---

## 6. Q1 修复设计（核心产出）

### 6.1 缺陷机制（实测证据定位）

`Do()` 的 defer 体是**单一函数**（trycatch.go:86-133），defer 体内**不能再嵌 recover**（recover 仅在 defer 函数顶层有效，trycatch.go:87 注释已自我声明）。因此 defer 体内任何未隔离的回调 panic 都会使该 defer 函数剩余语句全部跳过。四个实测缺陷（grill 附录 A，go1.21.13/go1.26.11 双端复现）：

| 探针 | 缺陷 | 代码机制（行号已实核） |
|---|---|---|
| N1 | OnCatch panic → 用户 finally 与 OnFinally 均跳过；error 路径下**用户 catch 也被跳过**（114 panic 则 116 的 catchGuard 不执行，破坏"catch 必被调用"承诺） | trycatch.go:102（panic 路径 OnCatch）/114（error 路径 OnCatch）无内层隔离 |
| N2 | OnFinally panic → 用户 finally 跳过 | trycatch.go:122-123（OnFinally 调用）无内层隔离，125-126（finally 调用）被跳过 |
| N3 | OnTryEnd panic → try 原始 error 被静默丢弃（catch 收到 hook panic 转换的 error） | trycatch.go:167-169（OnTryEnd 调用，168 行 panic）流入 defer，107 行 `returnedErr = panicErr` 无条件覆盖 |
| N4 | 用户 finally panic → 遮蔽 catch panic 重抛（131 行不执行）；现有测试仅裸 `assert.Panics` 不锁定传播的是哪个 panic | trycatch.go:125-126（finally）未定义遮蔽语义 + N5 测试缺口（重抛点 130-131） |

**既有范式对照**：`catchGuard`（trycatch.go:16-22）专为"用户 catch 可能 panic"而设——隔离、finally 先执行、之后重抛原值（trycatch.go:130-131）。**同一风险类别（用户提供的回调 panic）在 catch 路径已处理，在 4 个 Hook 路径未处理**——本修复是范式应用的一致性补全，不是新增防御性编程（符合 HC5；grill Q1 钢人论证②采纳）。[来源: 收敛报告 §2.1]

### 6.2 设计原则（P-1 至 P-5，全部决策点的裁决依据）

[来源: 收敛报告 §2.2]

| 编号 | 原则 | 内容 | 来源 |
|---|---|---|---|
| P-1 | 承诺闭包 | "finally 恰好执行一次"（README:200，硬约束 8）必须是全路径定理：defer 体内 finally 调用点之前的所有回调调用点，其 panic 不得以未隔离形态传播。"执行"定义 = 被调用（invoked）；finally 自身中途 panic 不违反承诺（已被调用）。 | README:200 + 规范任务单硬约束 8 |
| P-2 | 范式一致 | 用户回调 panic 同等待遇：隔离（recover 捕获原值）→ 生命周期继续 → finally 之后重抛**原始 panic 值**（非转换 error）。 | catchGuard 既有范式（trycatch.go:16-22,130-131） |
| P-3 | 信息保全 | 观测层（Hooks）不得修改/覆盖被观测的数据流：try 产生的 error 必须原样送达 OnCatch/catch，hook 自身缺陷不得顶替它。 | N3 缺陷的反面；探针 P3 实证 |
| P-4 | 静默禁止 | 用户代码（try/catch/finally/hook）的 panic 必须可见：或作为返回值、或传播；禁止吞掉。 | Go 惯例 + 库既有"catch panic 必传播"承诺（README:197） |
| P-5 | 最小干预 | 只修 4 个实测缺陷 + 锁定必要语义；不重构未定位代码、不美化未破损路径。 | HC5 + dispatch 围栏规则 |

### 6.3 设计决策点 DP1-DP7（决策摘要）

> 完整理由、被否选项与证据引用见 `docs/decision-log.md` 对应条目。此处为规格摘要。

| 编号 | 决策摘要 | 关键约束 |
|---|---|---|
| DP1 | Hook panic 处置 = 隔离后**重抛原值**（与 catchGuard 同等待遇）；否决转 error 返回 / 静默吞。Do() 以 panic 结束（而非返回 error）。 | P-2 / P-4 |
| DP2 | OnTryEnd panic 时 try 原始 error **保全并送达 catch**；hook panic 走重抛通道。手法 = call-site guard（在 Do body 调用点隔离，不流入 defer panic 分支）。 | P-3 |
| DP3 | finally panic 遮蔽 = **维持原生 Go 语义（F1）+ 文档化 + 测试锁定**，不改造。 | P-5 / HC5 |
| DP4 | 重抛优先级 = **catch panic > 时序首个 hook panic**；finally 活体 panic（F1）覆盖一切。实现 = 赋值纪律（hook 记录用 `if p != nil && pendingPanic == nil`；catch 记录用 `if p != nil`）。 | README:197 承诺优先 |
| DP5 | guard 结构 = **泛化 catchGuard 为两个私有 guard（guardErr / guardVoid）**，复用 pendingPanic 变量与既有重抛点（trycatch.go:130-131）。 | 零 API 导出面影响 |
| DP6 | OnTryStart panic **维持现状路由**（流入 defer panic 分支，返回转换 error），不加 guard。 | P-5（无实测缺陷不动） |
| DP7 | 泛型路径（TryWithResult / TryWithResultAndFinally / TryCatchR）**零代码变更**（仅私有符号 catchGuard→guardErr 更名机械伴随），F1 同构语义以测试锁定。 | P-5 |

### 6.4 完整语义矩阵（26 行 — 修复后行为锁定，规范正文）

> **本矩阵是行为规格 SSOT 的核心**：每行每格有确定行为定义，无"未定义"占位。L4 实现的行为必须逐格匹配本矩阵；L4 测试必须逐行锁定（M16 判定映射覆盖率 100%）。本矩阵与收敛报告 §2.4 逐行一致。
>
> **列语义**：**try** = 用户 try/tryCtx 是否执行；**catch** = 用户 catch 是否被调用（括号内 = 收到的 error）；**OnF** = Hooks.OnFinally 是否执行；**fin** = 用户 finally 是否执行；**Do() 结果** = 返回值或传播的 panic（P'=P 经 switch 转换的 error；P/P_h/P_c/P_f=原始 panic 值；R16b 中的 P1/P2 = 时序第一/第二个 hook panic 原值——与 §6.8 探针编号 P1-P4、§6.2 设计原则编号 P-1 至 P-5 相互无关，仅符号复用）；**兼容** = 维持现状 / 修复（缺陷消除）/ **偏离**（有意变更，§6.7 注记）/ 语义锁定（现状行为不变，本次首次显式定义并以测试锁定，如 R15/R18/R19）/ 新定义（现状无契约，本设计确立新契约，如 R16/R16b/R16c）；**性能路径** = 该行为落在哪个 benchmark 面（门禁=M9' 判定集（§4/§8）；非门禁=判定集之外）。
> **约定**：所有 hook panic 场景默认 Hooks 已配置；catch 列标 ✓ 的行另默认用户已配置 catch（未配置时该列为 ✗、该行其余各格不变——panic 路径下 OnCatch 调用与共享尾部不受 catch 存在性影响，trycatch.go:101-108）；"guard 隔离"= panic 被捕获记入 pendingPanic；重抛一律为**原始值**（P-2）。

**第一部分：基础路径（行为全部维持，参照行）**

| # | 场景 | try | catch | OnF | fin | Do() 结果 | 兼容 | 性能路径 |
|---|---|---|---|---|---|---|---|---|
| R1 | 全部成功（无 error 无 panic） | ✓(nil) | ✗ | ✓ | ✓ | 返回 nil | 维持 | **门禁** Do_NoError（hooks 为零值 → guard 不执行，零增量） |
| R1b | try 返回 E，catch 正常 | ✓(E) | ✓(E) | ✓ | ✓ | 返回 E | 维持 | **门禁** Do_Error/Do_ErrorWithFinally（catchGuard 赋值改条件式，±1 比较指令） |
| R1c | try panic(T)，catch 正常 | ✓(panic T) | ✓(T') | ✓ | ✓ | 返回 T' | 维持 | **门禁** Do_Panic（同 R1b，±1 比较指令） |
| R1d | ctx 已取消 | ✗ | ✗ | ✓ | ✓ | 返回 ctx.Err() | 维持（trycatch_test.go:490 已锁返回 ctx.Err()、OnFinally 与 finally 执行、catch 跳过；try 与 OnTryStart/OnTryEnd/OnCatch 未执行在该测试中未配置亦未断言——M16 将本行映射到存量测试时须补这几格断言） | **门禁** Do_ContextCancelled（零增量） |

**第二部分：Hook panic（修复核心区）**

| # | 场景 | try | catch | OnF | fin | Do() 结果 | 兼容 | 性能路径 |
|---|---|---|---|---|---|---|---|---|
| R2 | **OnTryStart panic(P)**（DP6：现状路由） | ✗ | ✓(P') | ✓ | ✓ | **返回 P'**（error，非 panic） | 维持（现状已满足 P-1，无缺陷） | 非门禁（hook panic 路径无门禁 benchmark） |
| R3 | OnTryStart panic(P) + catch panic(P_c) | ✗ | ✓(P')→panic P_c 被 guard | ✓ | ✓ | panic(P_c)（finally 后重抛） | 维持 | 非门禁 |
| R4 | OnTryStart panic(P) + OnCatch panic(P_h) | ✗ | ✓(P')（P_h 被 guard 记录） | ✓ | ✓ | panic(P_h)——pendingPanic=P_h 于 finally 后重抛；err=P' 被重抛覆盖 | **修复**（现状：P_h 逃逸、catch/finally 全跳过） | 非门禁 |
| R5 | **OnTryEnd panic(P)，try 已返回 E≠nil，catch 存在**（N3 主场景） | ✓(E) | ✓(**E**——原始 error 保全，P-3) | ✓ | ✓ | **panic(P)**（E 已送达 catch；Do 不以 error 返回） | **修复**（现状：catch 收到 P'、E 丢弃、返回 P'） | 非门禁 |
| R6 | **OnTryEnd panic(P)，try 成功（E=nil）** | ✓(nil) | ✗（try 未失败，hook 缺陷不路由给 catch） | ✓ | ✓ | **panic(P)** | **偏离 B1**（现状：返回 P' 且 catch(P') 被调用） | 非门禁 |
| R7 | **OnCatch panic(P_h) @ panic 路径**（try panic T）（N1 主场景） | ✓(panic T) | ✓(T')——**catch 必被调用承诺保全** | ✓ | ✓（**N1 修复核心**） | panic(P_h)（T' 已送达 catch；T' 返回值被重抛覆盖） | **修复**（现状：catch/finally/OnFinally 全跳过，panic(P_h)） | 非门禁 |
| R8 | **OnCatch panic(P_h) @ error 路径**（try 返回 E）（N1 扩展：现状连 catch 都跳过） | ✓(E) | ✓(E) | ✓ | ✓ | panic(P_h) | **修复**（现状：catch 跳过 + finally 跳过） | 非门禁 |
| R9 | **OnFinally panic(P_h) @ 成功路径**（N2 主场景） | ✓(nil) | ✗ | ✓(panic 被 guard) | ✓（**N2 修复核心**） | panic(P_h) | **修复**（现状：finally 跳过） | 非门禁 |
| R10 | OnFinally panic(P_h) @ error 路径（E≠nil，catch 正常） | ✓(E) | ✓(E) | ✓(guard) | ✓ | panic(P_h)（E 已送达 catch） | **修复**（现状：finally 跳过、panic(P_h)） | 非门禁 |
| R11 | OnFinally panic(P_h) @ panic 路径（try panic T） | ✓(panic T) | ✓(T') | ✓(guard) | ✓ | panic(P_h) | **修复** | 非门禁 |
| R12 | OnFinally panic(P_h) @ ctx-cancel 路径 | ✗ | ✗ | ✓(guard) | ✓ | panic(P_h) | **修复**（现状：finally 跳过） | 非门禁 |

**第三部分：用户回调 panic（既有范式 + F1 锁定）**

| # | 场景 | try | catch | OnF | fin | Do() 结果 | 兼容 | 性能路径 |
|---|---|---|---|---|---|---|---|---|
| R13 | 用户 catch panic(P_c)（error 或 panic 路径） | ✓ | ✓→panic P_c 被 catchGuard | ✓ | ✓（先于重抛） | panic(P_c)（原值，finally 后重抛） | 维持（既有承诺，本次**首次以 PanicsWithValue 锁定传播值**——N5 修复） | 非门禁（Do_Panic 的 catch 不 panic） |
| R14 | 用户 finally panic(P_f)（无其他 pending） | ✓ | 视路径 | ✓ | ✓(中途 panic=已调用) | panic(P_f)（原生传播） | 维持（现有测试 399/415 行场景，升级为精确值断言） | 非门禁 |
| R15 | **catch panic(P_c) + finally panic(P_f)**（N4） | ✓ | ✓→P_c 被 guard | ✓ | ✓(中途 panic) | **panic(P_f)**——F1 遮蔽：finally 活体 panic 胜出，P_c 重抛被跳过；规则文档化（README:200 扩写） | **语义锁定**（现状行为相同但未定义未锁定；不改造，DP3） | 非门禁 |

**第四部分：复合优先级（DP4 规则锁定）**

| # | 场景 | try | catch | OnF | fin | Do() 结果 | 兼容 | 性能路径 |
|---|---|---|---|---|---|---|---|---|
| R16 | hook panic(P_h，任一记录点) + catch panic(P_c) | 视路径 | ✓→P_c | ✓ | ✓ | **panic(P_c)**——catch 覆盖 hook（承诺优先） | 新定义（现状该组合下行为随 hook 位置漂移/跳过，无契约） | 非门禁 |
| R16b | hook panic ×2（如 OnTryEnd P1 + OnFinally P2） | 视路径 | 视路径 | ✓(guard) | ✓ | **panic(P1)**——时序首个胜出，P2 被抑制（文档化：多 hook 缺陷仅传播首个） | 新定义 | 非门禁 |
| R16c | hook panic(P_h) 或 catch panic(P_c) pending + finally panic(P_f) | 视路径 | 视路径 | ✓ | ✓(中途) | **panic(P_f)**——F1 覆盖一切 pending 重抛 | 新定义（F1 推论） | 非门禁 |

**第五部分：泛型路径（DP7：零代码变更，语义同构锁定）**

| # | 场景 | fn | catch | fin | 结果 | 兼容 | 备注 |
|---|---|---|---|---|---|---|---|
| R17 | TryCatchR：catch panic(P_c) | ✓ | ✓→P_c guard | ✓ | panic(P_c) | 维持（现有测试 244 行升级为精确值断言） | 与 R13 同构 |
| R18 | TryCatchR：catch panic(P_c) + finally panic(P_f) | ✓ | ✓→P_c | ✓(中途) | **panic(P_f)**——F1 | **语义锁定**（走读结论转实测锁定，grill §6.3 义务） | 与 R15 同构 |
| R19 | TryWithResultAndFinally：fn panic 后 finally panic(P_f) | ✓(panic→err 已转换) | n/a | ✓(中途) | panic(P_f)（转换 err 被遮蔽） | **语义锁定**（F1 同族） | TryWithResult 无 finally，无此行 |

**第六部分：特殊边界**

| # | 场景 | 行为定义 | 兼容 |
|---|---|---|---|
| R20 | try 与 tryCtx 均未设置（nil-try） | 立即 return nil 进 defer：OnTryStart/try/OnTryEnd/OnCatch/catch 全跳过；OnFinally（guard）+ finally 执行；若 OnFinally panic → 重抛 | 维持（Do_NilTry **门禁**零增量）+ R12 修复覆盖 |
| R21 | panic(nil)（go1.21 PanicNilError） | runtime 转 `*runtime.PanicNilError`（非 nil）→ case error 直通 → 与 R1c 同路径；guard 的"recover()≠nil 即 panic"判据与 catchGuard 现状一致，GODEBUG=panicnil=1 兼容模式下 recover 返回 nil = 无 panic（维持现状判据，不新增处理） | 维持（I7-② 类型断言锁定，C2 纪律：文本只允许实测值 "panic called with nil argument"） |

**矩阵完备性声明**：Do() 全部回调调用点（body：OnTryStart/try/OnTryEnd；defer：OnCatch×2/catch/OnFinally/finally）× 基础路径参照行（R1-R1d）+ 单一 panic 源全枚举（R2-R15）+ 复合源优先级全枚举（R16/16b/16c）+ 泛型（R17-R19）+ 特殊边界（R20/R21）= **26 行，每行每格有确定行为定义，无"未定义"占位**。

**非 panic 面的既有语义备注（维持现状，不入矩阵行——P-5）**：error 路径下 OnCatch 仅在配置了 catch 时被调用（trycatch.go:111 的 `returnedErr != nil && tc.catch != nil` 耦合）；panic 路径下 OnCatch 无论 catch 是否存在均被调用（trycatch.go:101-103）。该不对称是已发布行为且无实测缺陷，本次不修不改，由存量测试 + 本备注覆盖。

> **矩阵行数自检**：本矩阵行标签 = R1, R1b, R1c, R1d（4）+ R2…R12（11）+ R13, R14, R15（3）+ R16, R16b, R16c（3）+ R17, R18, R19（3）+ R20, R21（2）= **26 行**。

### 6.5 实现形态（pseudocode 级，L4 消费；不写完整代码）

[来源: 收敛报告 §2.5，逐字转写]

```text
// ── 私有 guard（trycatch.go，catchGuard 泛化更名 + 新增同构体）──
// 建议名（L4 可微调，语义不变）：
guardErr(fn func(error), err error) (panicVal any):
    defer { panicVal = recover() }        // 与现 catchGuard 逐字同构
    fn(err)
guardVoid(fn func()) (panicVal any):
    defer { panicVal = recover() }
    fn()

// ── Do() 改造（仅示变更点；未列出语句 = 原样保留）──
Do() (err error):
    var ctxCancelled, catchCalled bool
    var returnedErr error
    var pendingPanic any                  // 原 catchPanicErr 更名，语义扩展：
                                          //   首个 hook panic 或 catch panic（catch 优先，DP4）
    defer {
        r := recover()                    // 顶层 recover 不变（trycatch.go:87-88）
        if r != nil:                      // panic 分支（含 OnTryStart panic 流入，DP6）
            panicErr = switchConvert(r)   // 现有 switch 三分支不变（93-100）
            if hooks.OnCatch != nil:
                p := guardErr(hooks.OnCatch, panicErr)
                if p != nil && pendingPanic == nil: pendingPanic = p     // hook：首个胜出
            if catch != nil && !catchCalled:
                p := guardErr(catch, panicErr)
                if p != nil: pendingPanic = p                            // catch：无条件覆盖（DP4）
            returnedErr = panicErr; err = panicErr                       // 107-108 不变（此路径无 pending try error，无损）
        else if !ctxCancelled:            // error/成功分支
            if returnedErr != nil && catch != nil:
                catchCalled = true
                if hooks.OnCatch != nil:
                    p := guardErr(hooks.OnCatch, returnedErr)
                    if p != nil && pendingPanic == nil: pendingPanic = p
                p := guardErr(catch, returnedErr)
                if p != nil: pendingPanic = p
            err = returnedErr
        // 共享尾部（顺序不可变）：
        if hooks.OnFinally != nil:
            p := guardVoid(hooks.OnFinally)
            if p != nil && pendingPanic == nil: pendingPanic = p
        if finally != nil: finally()      // 不 guard（DP3-F1：原生传播，遮蔽一切 pending）
        if pendingPanic != nil: panic(pendingPanic)   // 既有重抛点（130-131），语义扩展
    }
    // body：nil-try 早退 / ctx 检查 / OnTryStart（不 guard，DP6）/ try 执行——全部原样
    if hooks.OnTryEnd != nil:
        p := guardErr(hooks.OnTryEnd, returnedErr)    // call-site guard（DP2）
        if p != nil && pendingPanic == nil: pendingPanic = p   // 此刻 pendingPanic 必为 nil（无更早记录点）
    return
```

**结构影响汇总**：

- `trycatch.go`：guard 泛化（catchGuard→guardErr + 新增 guardVoid）+ Do() 调用点改造（**以 §6.5 pseudocode 为唯一依据逐点核对**：新增 guard 隔离 4 处——OnTryEnd（body）、OnCatch@panic 分支、OnCatch@error 分支、OnFinally（尾部）；catch@panic 分支与 catch@error 分支 2 处为 catchGuard→guardErr 更名 + DP4 赋值纪律调整；重抛点 130-131 复用既有语句、语义扩展）+ G1 注释 ×2（27/58 行）+ 121 行注释更新。
- `trycatch_generics.go`：仅 catchGuard→guardErr 更名 1 处（TryCatchR:62），零行为差异。
- `options.go`：仅 Hooks godoc 增补 panic 语义声明，零代码。
- **导出面零变更**（P2 承诺保持：21 导出标识符不增不减不改签名）。

### 6.6 热路径零成本论证

[来源: 收敛报告 §2.5 热路径零成本论证]

1. **无 hooks 时（M9' 判定集全部 benchmark：Do_NoError/Do_Error/Do_ErrorWithFinally/Do_Panic/Do_ContextCancelled/Do_NilTry/TryWithResult*/TryCatchR*/PoolReuse——经 benchmark_test.go 逐项实核，以上 benchmark 均未配置 hooks）**：3 个新 guard 调用全部位于**既有的** `if tc.hooks.OnXxx != nil` 块内 → hooks 为零值时一次都不执行；defer 尾部零新增分支（pendingPanic 重抛检查 = 现有 trycatch.go:130 行）；零新增 defer 注册；零新增闭包（guard 直接传函数值）。**新增指令仅 = error/panic 路径上 catchGuard 返回值处理从无条件 store 改为 cmp+条件 store（±1 条指令）**。Do() 局部变量数不变（catchPanicErr→pendingPanic 更名复用），defer 闭包捕获集不变 → 逃逸/分配特征不变。
2. **allocs 预判**：门禁路径 allocs 增量恒为 **0**（结构性：guard 不执行 + 唯一改动是赋值纪律）。guard 形态自身的 0-alloc 已有存在性证明——现 catchGuard 同构体在 Do_Panic（1 alloc/16B，全部来自 stringError 转换）与 TryCatchR_Panic（1 alloc/16B）中零贡献。
3. **有 hooks 时（非门禁：Do_Full、BenchmarkHotpath_Loop）**：Do_Full（4 hooks 全配）+3 次 guard 函数调用（OnTryEnd/OnCatch/OnFinally；OnTryStart 不 guard），每次 = 直接调用 + open-coded defer + recover 检查，预判 +几 ns 量级、allocs +0（非逃逸闭包）。Do_Full 不在 README 门禁表内，但 L4 仍须同机 A/B 如实记录量级（§6.9）；若实测 allocs 增加 → 说明 guard 闭包逃逸，属实现错误须修正（guard 形态已有 0-alloc 先例，预期不发生）。BenchmarkHotpath_Loop（配置 OnTryStart/OnTryEnd，benchmark_test.go:296-311，评审阶段实核）同属有 hooks 非门禁面，不在 M9' 采集正则范围内，修复后新增 +1 次 guardErr 调用（OnTryEnd 处；OnTryStart 按 DP6 不 guard），不涉门禁判定——上游收敛报告曾误将本项列入"无 hooks"枚举，属描述性事实笔误，不影响门禁结构性零影响结论（判定集内 benchmark 经实核全部无 hooks），详见 docs/review-notes.md RN-06。
4. **ns/op 判定纪律**：README 基线机为 i5-12400F，本机 darwin/arm64 数据不与 README 绝对值比较（§10.2 / C4）；本次修复的门禁判定采用**同机 A/B**（基线 commit vs 修复 commit，同机同 GOTOOLCHAIN，`-count≥5` 取中位数，±5%）——见 §6.9 与 §8 M9'。

### 6.7 兼容性注记（B1-B4 — 有意行为偏离清单）

> **⚠️ 签署门（MUST-HUMAN，Full-Auto 不降级）**：本节 B1 是与"API 100% 向后兼容（P2）"承诺相关的**唯一有意行为偏离**，对应 decision-log 风险登记 **RK4**。**B1 必须经用户在 L2→L3 规格签署门显式签署确认后方可进入 L3/L4。** 若用户否决 B1，则按 decision-log RK4 缓解预案回退（改采"维持现状路由"变体，需 tryCompleted 标志，热路径 +1 写）。B2-B4 属 Q1=A 授权修复范围内或纯文档，不单独阻塞签署，但一并列此供用户知情。

| # | 偏离 | 现状行为 | 修复后行为 | 正当性 | 风险评级 |
|---|---|---|---|---|---|
| **B1** ⚠️须签署 | OnTryEnd panic 且 try 成功（矩阵 R6） | Do() 返回 P'（转换 error）且 catch(P') 被调用 | Do() panic(P 原值)，catch 不调用 | hook 缺陷不伪装成 try 失败（P-3 推论）；与 catchGuard"隔离→重抛原值"范式统一（P-2）；dispatch 建议的"同等待遇"的直接落实 | 低：依赖"hook panic 被转成 error 返回"的下游属病态依赖（hook panic 本身是 bug）；3 modules 下游 0 issues 无此类信号 |
| B2 | OnTryEnd panic 且 try 返回 E（矩阵 R5） | Do() 返回 P'，E 丢弃，catch(P') | Do() panic(P)，E 保全送达 catch(E) | N3 缺陷修复本体（Q1=A 授权范围） | 低：同上；E 从"丢失"变为"送达 catch"，信息只增不减 |
| B3 | README:200 承诺句扩写 | "If catch itself panics, finally still runs before the panic propagates"（未覆盖 hook panic 与双 panic 遮蔽） | 扩写为三条：hook panic 隔离后 finally 仍执行且 panic 随后传播；catch 与 hook 同 panic 时 catch 胜出；finally 自身 panic 时该 panic 传播（原生语义） | 文档与修复后语义一致（黑板 L2 强制项 10） | 零：承诺范围只增强不收缩 |
| B4 | hook panic 传播值形态统一为**原始值**（OnTryEnd/OnCatch/OnFinally 路径） | OnCatch/OnFinally panic 传播原始值（偶然，因无 recover）；OnTryEnd panic 传播被中断（返回 P'） | 三者统一：finally 后重抛原始值 | 与 catchGuard 重抛 catch 原始值一致（P-2）；保留 panic 值类型信息（如 runtime.Error）供上层 recover 方消费 | 低 |

**不构成偏离的确认**：API 导出面（零变更）；OnTryStart 路由（维持）；nil-try/ctx-cancel/panic(nil)/成功/error/try-panic/catch-panic 各基础路径（维持，R1-R1d/R13/R20/R21）；泛型三函数（零行为变更）；finally 遮蔽语义（现状即 F1，本次仅锁定）。**结论：全部偏离集中在"hook panic ×（try 成功/error 路径）"两个缺陷象限内，属 Q1=A 授权修复范围；不存在与 P2 兼容承诺或 P3 门禁的不可调和冲突（rollback_condition 不触发）。** [来源: 收敛报告 §2.6 / §7.3]

### 6.8 测试举证要求（I7 矩阵化，Q4=A）

[来源: 收敛报告 §2.7]

**载体**：新建 `boundary_test.go`（I6 栈可见性 + I7 语义矩阵 + 4 探针改写同文件；命名建议 `TestHookPanic_*` / `TestFinallyPanic_*` / `TestSemantics_*` 前缀，行→测试映射表进 spec 供 M16 判定）；存量测试文件仅做断言升级（下 (c)）。

**(a) 4 探针改写映射（grill 附录 A → 修复后断言；C2 纪律：panic 值断言用 PanicsWithValue 精确锁定，error 断言用 errors.Is/类型断言）**：

| 探针 | 改写后测试（建议名） | 修复后断言要点（对应矩阵行） |
|---|---|---|
| P1（OnCatch panic 跳过 finally） | TestHookPanic_OnCatch_PanicPath_FinallyStillRuns | R7：finallyCalled ∧ onFinallyCalled 均 true；PanicsWithValue("boom-in-oncatch")；catch 收到 T'（捕获参数 errors.Is/Equal 断言） |
| P2（OnFinally panic 跳过用户 finally） | TestHookPanic_OnFinally_UserFinallyStillRuns | R9：finallyCalled true；PanicsWithValue 精确值 |
| P3（OnTryEnd 吞 try error） | TestHookPanic_OnTryEnd_PreservesTryError | R5：**断言形态按本设计更新**——catch 捕获的 error 满足 errors.Is(err, sentinel)（原探针断言 Do() 返回值，修复后 Do() 以 panic 结束，断言对象改为 catch 实参 + PanicsWithValue(hook 原值)）；附 R6 子用例（try 成功：catch 不调用 + PanicsWithValue） |
| P4（finally 遮蔽 catch panic） | TestFinallyPanic_MasksCatchPanic_NativeSemantics | R15：PanicsWithValue("panic in finally")——F1 语义从"未锁"变"锁定"（测试名与注释注明这是文档化契约而非缺陷） |

**(b) 矩阵扩展用例（Q4=A 分支覆盖，对应矩阵行号）**：R2（OnTryStart 路由：try 不执行、catch 收 P'、返回 P'）；R3（OnTryStart panic + catch panic → 重抛 P_c，R16 族子用例，评审补列以防 M16 行映射遗漏）；R4（OnTryStart+OnCatch 双 panic）；R8（OnCatch@error 路径：catch 仍被调用——现状连 catch 都跳过的未探针缺陷）；R10/R11/R12（OnFinally × error/panic/ctx-cancel 三路径）；R16（catch+hook 双 panic → catch 值胜出）；R16b（双 hook → 首个胜出）；R16c（pending + finally panic → finally 胜出）；R17/R18/R19（泛型三行，走读结论转实测）；R20（nil-try hooks 跳过面）；R21（panic(nil) 类型断言 `*runtime.PanicNilError`，文本仅可用实测值）+ I7 既有四项（双设优先级/panic(int)/panic(struct) default 文本/Do 重复调用）。合计约 **18-22 个测试函数**（增量全部来自矩阵行枚举的机械展开，每行锁定一条已定义语义，无臆造断言——符合 grill Q4 反例校准判据）。

**(c) 存量断言升级（N5 修复：6 处裸 assert.Panics → 精确值锁定）**：trycatch_test.go:175（→ catch panic 原值）、399/415（→ "panic in finally"）、432（→ "panic in finally"，即 F1/R15 的存量锁定点）；trycatch_generics_test.go:244/264（→ "panic in catch"）。升级后 `assert.Panics(t,` 裸形态全仓计数 = 0（M15 判定）。

**(d) 双工具链纪律**：全部新增/升级测试在 GOTOOLCHAIN=go1.21.13（CI 最低版）与本地工具链各跑一次（V1 同款纪律）；I6 栈断言宽松包含式（C2）；Example Output 不含路径/帧名/时间戳（C2/M10）。

### 6.9 Benchmark 举证方案（性能门禁验证，Q1=A）

[来源: 收敛报告 §2.8]

```text
1. 基线锚定：git worktree add <tmp>/gtc-base <修复前 commit>（或 stash 修复）；两目录同机、同 GOTOOLCHAIN（主证 go1.21.13，次证本地）
2. 采集：两侧各跑
   go test -run='^$' -bench='BenchmarkDo_|BenchmarkTryWithResult|BenchmarkTryCatchR|BenchmarkPoolReuse|BenchmarkNew' -benchmem -count=10
   （-count=10 ≥ dispatch 要求的 5；benchstat 或脚本取中位数）
3. 判定（机器可执行，= M9' 判定逻辑）：
   ① allocs/op：M9' 判定集 7 行（Do_NoError=0/Do_Error=1/Do_ErrorWithFinally=1/Do_Panic=1/Do_ContextCancelled=1/Do_NilTry=0/PoolReuse=0）+ TryWithResult*/TryCatchR* 逐项与基线整数严格相等
   ② B/op：全部 benchmark fix ≤ base（不增）
   ③ ns/op：同机中位数差 |Δ| ≤ 5%（门禁行硬性；Do_Full 记录在案不设阈值——非门禁，但 allocs 必须 =base）
   ④ README 绝对值仅当运行机 = i5-12400F 时参与 ns/op 判定（C4 分支逻辑）
4. 失败处置：任一门禁行 ①/② 违反 → 修复形态存在实现错误（guard 逃逸等），修正后重测；③ 违反且确因 guard 指令开销 → 上报用户（预期不发生：门禁路径 guard 不执行）
5. 新增基线：BenchmarkDo_PanicTyped（I8）首次运行即基线（M12，无对比阈值）
```

---

## 7. 范围冻结（10 文件级变更项）

> **L4 变更文件集 ⊆ 本清单（M13 围栏）**。每项标注变更性质与 in-scope 依据。[来源: 收敛报告 §5.1]

| # | 文件 | 性质 | 变更内容 | in-scope 依据 | out-of-scope 排除项 |
|---|---|---|---|---|---|
| 1 | `trycatch.go` | **修复** + 文档（注释） | guard 泛化（catchGuard→guardErr + 新增 guardVoid）；Do() 调用点改造（以 §6.5 pseudocode 逐点为准：新增 guard 隔离 4 处——OnTryEnd/OnCatch×2/OnFinally；catch×2 处更名 + DP4 赋值纪律；重抛点语义扩展）；G1 注释措辞 ×2（27/58 行）；121 行注释同步 | Q1=A；G1（D2）；黑板强制项 1/3/10 | Do() 其余逻辑（nil-try/ctx/switch 转换/catchCalled）不动——P-5 |
| 2 | `trycatch_generics.go` | 修复伴随（机械） | catchGuard→guardErr 更名 1 处（TryCatchR:62），零行为变更 | DP7 | 泛型函数体逻辑零改动 |
| 3 | `options.go` | 文档（注释） | Hooks 类型 godoc 增补 panic 语义声明（隔离/重抛/优先级，与矩阵同源）；OnCatch godoc 栈捕获指引（G2）；WithName 注释补"调用方闭包捕获"用法（Q5） | G2/Q5/矩阵文档化 | Hooks 结构体字段零变更（Q5 裁定） |
| 4 | `doc.go` | **新建**（文档） | 包级 godoc（D4 内容规格 ①-⑤，见 decision-log D4） | I14/D4 | 不搬移既有符号注释 |
| 5 | `README.md` | 文档 | G1 语义说明；G2 Observability 节（栈捕获示例 + E13 四档成本表 + debug.Stack 43x 警示）；I15 badge 修链（law→go-trycatch）；I1 Limitations 增补（G3 三件套之一 + traigo/go_throwable 教训并叙）；README:200 Key guarantee 扩写（B3 三条）；Execution Flow 图修正（N15：ctx-cancel 路径 + hook panic 行为）；Options 表 WithName 行扩写；Performance 表脚注（复现命令 + B/op 出处说明，M14 产物） | 黑板强制项 10；I1/I15/G14/M14 | 性能表数值不改（异机不可比，C4）；不新增中文章节（P4） |
| 6 | `boundary_test.go` | **新建**（测试） | I6 栈可见性（宽松包含断言）+ I7 语义矩阵 ~18-22 测试（§6.8 (a)(b)，行→测试映射表注释内置供 M16） | Q4=A；Q1=A 补测试 | 不覆盖矩阵外的臆造断言（grill Q4 反例校准） |
| 7 | `trycatch_test.go` / `trycatch_generics_test.go` | 测试（存量升级） | 6 处裸 assert.Panics → PanicsWithValue（§6.8 (c)） | N5 修复 | 其余存量测试不动 |
| 8 | `example_test.go` | **新建**（测试/文档） | 3 个 Example（D5 规格，含 slog 确定性 Output 陷阱处置，见 decision-log D5） | I5+I13/D5 | examples/ 目录不新增（D5） |
| 9 | `benchmark_test.go` | 测试（补充） | 新增 BenchmarkDo_PanicTyped（I8）；**不新增** hook panic 路径 benchmark（HC5：bug 路径无性能意义，行为由矩阵锁定） | I8/F3 门禁盲区 | CI 不加 benchmark 门禁（I12 已淘汰） |
| 10 | `.github/workflows/test.yaml` | CI | +1 行 `go vet ./...`（I9） | I9/F5 | staticcheck 不加（D3）；触发分支不改（§3 非目标 7 / decision-log D6，R7 走 L3 任务顺序缓解） |

**冻结的 out-of-scope（继承验证报告 §5.2 并经本轮修订）**：go.mod/go.sum（基线与依赖冻结）；API 导出面（21 标识符零增删改——私有符号更名除外）；examples/ 现有 2 demo；新功能域（HC1）；G4-G13 已拒项；I10（follow-up）；I11/I12（已淘汰）；G11（观察项）；workflow 触发分支；验证报告 §5.2 原第 1 条"库源码行为代码不动"**按 Q1=A 废止**（补充调研 O2 修订：方案二"库源码零行为变更"承诺作废），替换为本表 #1/#2 的冻结粒度。

---

## 8. 验收标准（M1-M16，全部机器可判定）

> 每条附判定命令（可程序化断言）。阶段标注：L2 已自证 / L3 / L4 / 全程。[来源: 收敛报告 §5.2；M9'/M14/M15/M16 为 Q6/Q1 修订新增]
> **运行约定（评审补注）**：全部判定命令在仓库根目录执行；表中三件套文档名解析为 `docs/spec.md`、`docs/decision-log.md`、`docs/open-questions.md`；`rg -c` 类计数断言中"= 0"以 rg 无输出（exit 1）判定；标注 L4 的命令其语法已于评审阶段核验，实际执行归 L4/L5。

| # | 指标 | 判定命令 | 阈值/断言 | 阶段 |
|---|---|---|---|---|
| M1 | 9 项要求裁定完备 | `rg -c '^[\|] [①②③④⑤⑥⑦⑧⑨] [\|]' docs/spec.md` = 9 ∧ `rg '^[\|] [①②③④⑤⑥⑦⑧⑨] [\|]' docs/spec.md \| rg -c '实现方案\|已由现有机制满足\|拒绝'` = 9〔转写说明：收敛报告原命令含节占位"本报告§5.3"，rg 无法解析为路径而不可判定；按 OQ-9 同款原则改写为等价可判定形式（锚定 §9 裁定表行）；命令中竖线以 Markdown 转义形态书写，渲染后为字面竖线，取原文或渲染文执行 rg 结果等价；评审阶段实测 9/9〕 | 9/9 | L2 已自证（§9） |
| M2 | 决策裁定完备 | `rg -c '^### DP[1-7] ' docs/decision-log.md` = 7；`rg -c '裁定结论：D[1-6] =' docs/decision-log.md` = 6；`rg -c '裁定结论：Q[56] =' docs/decision-log.md` = 2（转写说明：原命令判定对象为收敛报告 §3，三件套中判定对象解析为 docs/decision-log.md；DP1-DP7 标题计数为三件套起草阶段新增的完备性检查，收敛报告 M2 原无此子项，判定对象 = decision-log 第一部分；评审阶段实测 7/6/2 全过） | 7/7 + 6/6 + 2/2 | L2 已自证（decision-log） |
| M3 | G3 终裁行 + 理由链 | `rg '维持拒绝 G3' docs/decision-log.md` ≥1 且该节含 R1-R5 全部标记；反向核查：不复现补充调研 O4 所废止的原 I4 旧表述——核查短语以补充调研 §5.2 引号内的原文引用为准，本行依收敛报告 M3 同款纪律**不复现原文短语**（避免自引用误报，评审核验时亦不得将本行或禁止条款的自我引用计为命中），以此短语 rg 三件套文档（docs/spec.md、docs/decision-log.md、docs/open-questions.md），期望 = 0；自引豁免：spec §10.3.3 与 decision-log D1-R4 禁止条款中以"零成本推迟"字样自我引用的表述不计为违规命中；评审阶段实测正向 1、反向 0 | 存在 + 反向 0 | L2 已自证 |
| M4 | HC5 覆盖率 | decision-log 第五部分 HC5 总表逐项含"不做会怎样"格 + 档位标注；`sed -n '/^## 第五部分/,/^## 第六部分/p' docs/decision-log.md \| grep -c '^[\|] '` = 22（表头 1 + 数据 21 = 增量项数 21；竖线转义说明同 M1）〔转写说明：收敛报告原命令 `rg -c 'HC5' §6` 因表行不含 HC5 字样而不可判定（open-questions OQ-9），且原命令的节占位符不可执行；按原判定意图改写为 sed 节提取 + 行计数形式，评审阶段实测 = 22，转写核验通过〕 | 100% | L2 已自证 |
| M5 | L3 原子任务验证命令完备 | L3 任务包每任务块 grep `verification_command` + 期望 exit code | 100% | L3 |
| M6 | go1.21 全套件绿 | `GOTOOLCHAIN=go1.21.13 go test ./...` | exit 0（含全部新增测试） | L4 |
| M7 | vet 零告警 | `go vet ./... \| wc -l` 且 exit code | =0 ∧ exit 0（双工具链） | L4 |
| M8 | CI 矩阵全绿 | `gh run view --json conclusion`（合入 dev 后） | =success 全 15 格 | L4 合入后 |
| **M9'** | 性能门禁（修订版，Q6 裁定） | §6.9 流程：同机 worktree A/B，`go test -run='^$' -bench=... -benchmem -count=10` 双侧 + benchstat/脚本 | ① M9' 判定集 7 行 + TryWithResult*/TryCatchR* allocs/op 整数严格相等；② 全部 B/op fix≤base；③ 门禁行 ns/op 同机中位数差 ≤±5%；④ Do_Full 记录在案且 allocs =base；⑤ README 绝对值仅 i5-12400F 机参与 ns/op 判定 | L4 |
| M10 | Example 全绿 + Output 确定 | `go test -run 'Example' -v ./...` exit 0；`rg -n 'time=\|/Users\|\.go:[0-9]' example_test.go`——判定域 = 命中行中位于 `// Output:` 注释块内者（代码与非 Output 注释区的命中不计违规，但须列入验证输出备查）〔转写说明：原命令尾注"Output 块"是范围限定词而非路径参数，原样执行会因文件不存在报错；改写为可执行命令 + 显式判定规则〕 | exit 0 ∧ Output 块内违规串命中 = 0 | L4 |
| M11 | I6 栈可见性双端绿 | `go test -run 'TestOnCatch\|TestHookPanic_Stack' -v .`（GOTOOLCHAIN=go1.21.13 与 local 各一次） | 双端 exit 0 ∧ 每端输出含 ≥1 行 `--- PASS`（防 -run 空匹配假阳性：go test 对零匹配同样 exit 0；boundary_test.go 中 I6 测试命名须与该模式有交集，建议 `TestHookPanic_Stack*` 前缀，与 §6.8 命名建议一致） | L4 |
| M12 | default 分支基线建立 | `go test -run='^$' -bench=BenchmarkDo_PanicTyped -benchmem` 输出解析 | ns/op、B/op、allocs/op 三数值存在并记录（首跑即基线） | L4 |
| M13 | 仓库围栏 | `git status --porcelain` | L1-L3：除 `.agent-work-b652f803/` 与 `docs/`（均为 git 未跟踪的文档产物目录：三件套、评审产物、L3 任务包）外 0 条目；L4：变更文件集 ⊆ §7 清单〔转写说明：收敛报告成文时三件套落盘目录未定，其白名单仅含 `.agent-work-b652f803/`；本评审按 L2 实际落盘路径 `docs/` 增补，git 跟踪文件只读围栏不变〕 | 全程 |
| **M14** | README 图文一致性核查（新增，Q6） | L3 任务包内 checklist 文件：`rg -c '结论: PASS\|结论: FAIL'` 行数 ≥ 6（对应 decision-log Q6 节六项核查清单；勘误：收敛报告原文指向其 §3.8 即 Q6 节，起草阶段误写为"D6 节"，评审修正）∧ `rg -c '结论: FAIL'` = 0；N15 项（Execution Flow ctx 路径）附 README diff 引用 | 全 PASS | L3 建单/L4 执行 |
| **M15** | Q1 探针测试 + 裸断言清零（新增） | `go test -run 'TestHookPanic_\|TestFinallyPanic_' -v .` 双工具链；`rg -c 'assert\.Panics\(t,' *_test.go` | 前者双端 exit 0 且 PASS ≥ 4（4 探针改写全绿）；后者 = 0（6 处全部升级） | L4 |
| **M16** | 矩阵完备性（新增） | boundary_test.go 内"矩阵行→测试名"映射表注释：对 §6.4 矩阵全部行（R1-R21 含子行，共 26 行）逐行 grep 对应测试函数名存在；逐名 `go test -run <名>` exit 0 | 映射覆盖率 = 100%（矩阵每行 ≥1 测试；R1-R1d/R20 允许映射到存量测试） | L4 |

**M9' 判定命令全文（L3 任务包模板直接消费）**：见 §6.9 pseudocode 块步骤 3 ①-④ + 步骤 2 采集命令；allocs/op 基线整数（M9' 判定集 7 行）= Do_NoError:0 / Do_Error:1 / Do_ErrorWithFinally:1 / Do_Panic:1 / Do_ContextCancelled:1 / Do_NilTry:0 / PoolReuse:0。

---

## 9. 用户 9 项要求逐项裁定表（9/9）

> Q2=A：6 项 no-op（①③⑥⑦⑧⑨）逐项含理由 + 复议入口；②④⑤ 为实质增量项。三选一关键词：实现方案 / 已由现有机制满足 / 拒绝。[来源: 收敛报告 §5.3]

| # | 要求 | 裁定（三选一） | 本轮动作/理由 | 复议入口（no-op 项必填） |
|---|---|---|---|---|
| ① | 设计模式架构 | **no-op（已由现有机制满足，维持）**：链式 Builder + functional Options + Pool（Reset+sync.Pool）+ 泛型 API 形态经 L1 双路径检验为约束下最优 | Q1 修复反而**增强**模式一致性：guard 范式从 catch 单点推广为全回调统一（DP5），模式更纯粹而非新增模式 | 出现现有四模式无法承载的新交互形态需求（如中间件组合/嵌套块协议）→ issue 触发重评 |
| ② | 优雅错误处理 | **部分采纳（实现方案）**：本轮核心增量 | Q1 修复（N1-N4 四缺陷 + 矩阵 26 行语义锁定）+ G1 契约措辞（D2）+ G3 拒绝三件套的文档指引（I1） | — |
| ③ | 高性能处理大量任务 | **no-op（已由现有机制满足，维持）**：热路径 0 allocs/8ns 已近 runtime 地板；"性能无需优化是合法结论"（§3 非目标 1） | 本轮增量 = 测量完备性而非优化：I8 补 default 分支盲区 + M9' 修订门禁判定形态 + Q1 修复的 A/B 举证义务（§6.9） | 下游 perf issue / 新热点证据（如 ctx 路径成为高频路径，G11 观察项升级）→ 按 M9' 纪律重开 |
| ④ | 良好可测试性 | **采纳（实现方案）** | I7 语义矩阵（18-22 测试）+ 4 探针入库 + 6 处裸断言升级（M15）+ I6 栈可见性（M11）+ I9 vet（M7）+ I8 benchmark 基线（M12） | — |
| ⑤ | 良好文档注释 | **采纳（实现方案）** | doc.go 包级 godoc（D4）+ G1/G2 双落点 + README 六处修订（§7 #5）+ Example ×3（D5）+ M14 图文一致性核查 | — |
| ⑥ | 日志记录 | **no-op（已由现有机制满足，维持 P1 裁定）**：Hooks = 机制/策略分离的观测接入点，库零日志能力（P1'/HC4，用户已明确拒绝 slog 桥接 Option，不重开） | 可发现性增量（非库能力增量）：G2 栈捕获指引 + ExampleHooks_OnCatch 用户侧 slog 集成示范 + Q1 修复保证 hook panic 不再破坏生命周期 | 用户否决 P1；或下游出现"库侧日志便利"普遍诉求（≥2 独立 issue）→ 重开 HC4 评估 |
| ⑦ | 配置管理 | **no-op（已由现有机制满足，维持 P1 裁定）**：functional Options（WithContext/WithHooks/WithName + ApplyOptions/NewWithOptions）= Go 生态公认的库级构造期配置最佳实践；配置文件/热更新属应用层，引入即越界 | Q5 裁定补齐 WithName 语义文档（消除"死字段"批评面）；配置面零新增（I3 开关类点子已淘汰） | 同 ⑥（P1 否决通道）；Hooks 上下文增强随 v0.2.0 窗口（Q5 复议入口） |
| ⑧ | 安全性 | **no-op（已由现有机制满足，维持）**：MIT 延续；零运行时依赖未破（go.mod 仅 testify 测试用）；Reset() 闭包敏感数据注释已有（trycatch.go:41）；本轮新增物无安全面；Example 纪律 = 禁止打印真实敏感值 | Q1 修复的安全性外溢收益（非新增动作）：finally 清理逻辑在 hook panic 下被保证执行 = 资源泄漏/清理遗漏防护面增强（P-1 定理化推论） | 安全类 issue（如 panic 值含敏感信息经重抛外泄的场景报告）→ 评估重抛值脱敏需求（当前无信号，不预置） |
| ⑨ | 可扩展性 | **no-op（已由现有机制满足，维持）**：Hooks 4 回调 = 扩展点（品类唯一）；泛型 API 已覆盖值返回扩展；G3 拒绝但设计留档（I2）保证未来 minor 版本可零重新设计地扩展 | 内部扩展性增强：guard 泛化后新增回调形态可直接复用隔离范式（DP5 结构性收益） | D1 三触发器（T1 下游诉求/T2 品类信号/T3 v0.2.0 窗口）即 ⑨ 的复议入口 |

**核对行：9/9 无遗漏；no-op 六项（①③⑥⑦⑧⑨）逐项含理由 + 复议入口（Q2=A 要求满足）；②④⑤ 为实质增量项。**

---

## 10. 约束与纪律

### 10.1 放行条件 C1-C5（对 L3/L4 有约束力）

[来源: 验证报告 §7；收敛报告 §1]

| 编号 | 条件 | 约束内容 |
|---|---|---|
| C1 | 证据闭环保持 | I6 栈可见性测试必须保留在最终方案中作为 G2 的持续证据；若 L3 裁剪 I6，则 G2 文档措辞必须降级为"已在 go1.21.13/go1.26.11 × darwin-arm64 实测，其余平台/版本未持续验证"。 |
| C2 | 断言纪律（实测教训） | panic(nil) 断言优先用类型 `*runtime.PanicNilError`，文本断言只允许实测值 `"panic called with nil argument"`；栈断言一律宽松包含式（帧名 contains），禁止逐帧/逐行比对；Example Output 禁止包含路径、帧名、时间戳等平台相关内容。 |
| C3 | D3 前置条件保持 | staticcheck 入 CI 以"本地预跑零阻塞"为前提（B6 未验证）；预跑有存量告警 → 降级为独立 follow-up，不并入本次交付（D3 已裁暂缓，预跑义务保留于 follow-up）。 |
| C4 | 测量纪律入指标 | M9' 的 ns/op ±5% 对比仅在与 README 基线同机（i5-12400F）运行时有效；异机运行只判 allocs/B，L3 任务包须显式写明该分支逻辑。 |
| C5 | 残余风险登记 | V1 实测范围 = darwin-arm64 × {go1.21.13, go1.26.11}；windows/linux × go1.22–1.25 由 I6 入库后的 CI 矩阵承接持续验证；任一格 FAIL → 触发 D6（G2 措辞按实测限定），不整体撤销 G2。 |

### 10.2 实测纪律（硬约束）

1. **panic(nil) 文本** = `"panic called with nil argument"`（实测值，禁止凭记忆写 "nil value"；类型断言优先）。[来源: 验证报告 §2.4]
2. **ns/op 仅同机可比**：本机 darwin/arm64 数据禁止与 README 绝对值（i5-12400F 基线机）直接比较；跨机只判 allocs/op（确定性指标）与 B/op（fix≤base）。
3. **CI 触发口径** = `push: [dev]` + `pull_request: [main]`（其他分支 push / 直接 push main 不触发）；L3 任务顺序须据此安排（§10.4）。[来源: grill N13]
4. **双工具链**：全部新增/升级测试在 GOTOOLCHAIN=go1.21.13 与本地工具链各跑一次。

### 10.3 采用度与计数纪律

1. **采用度数字必须附成分分解**（补充调研 C2 修订）：引用 imported-by 数字时须注明其中独立第三方 vs 生态自引用的构成，未分解的数字不得作为需求信号。
2. **导出符号计数统一口径**（补充调研 C3）：21 个导出标识符 / 11 个顶层声明（3 泛型函数 + Hooks/Option/TryCatchBlock 3 类型 + WithContext/WithHooks/WithName 3 Option 构造器 + New/NewWithOptions 2 构造器；方法 10）。禁止复现旧"12 个/15 个"不精确计数。
3. **禁止使用的旧表述**：不得出现"零成本推迟"类（补充调研 O4 废止）；不得消费 Brainstorm §6.1 第一推荐理由"证据完整性是唯一硬缺口"（补充调研 O5 废止，V1=PASS 已超越）。

### 10.4 任务顺序约束（进 L3 依赖图）

[来源: 收敛报告 §8.5；验证报告 §8"先测试后文档"]

1. **先测试后文档**：I6/I7 测试任务 → G1/G2 文档任务（验证报告 §8 实证：先导测试先暴露了 PanicNilError 文本认知错误，若先写文档错误文本会进 README）。
2. **红-绿纪律**：探针改写测试（M15）先于/伴随修复实现（build-tdd-module）。
3. **benchmark A/B（M9'）在修复 commit 后立即执行**。
4. **README/doc.go 措辞最后**（消费矩阵定稿文本，避免三处漂移 RK6）。
5. **合入 dev 后观察 CI 矩阵**（RK5/D6）再关闭 D6 观察期、定 G2 最终措辞。

---

## 11. G3 拒绝操作化三件套（D1 关联，范围 #5）

D1 维持拒绝 G3（类型化 catch / 原值保留），执行拒绝操作化三件套（本套是 §3 非目标 3 的落地动作，全部在范围冻结清单内）：

1. **I1 文档指引**（README Limitations，范围 #5）：非 error/string panic 值文本化说明 + "panic(error) 或抛出前自行包装"workaround，并叙 traigo/go_throwable 反面教训（零新增工作量）。
2. **I7-③ 行为锁测试**（boundary_test.go，范围 #6）：panic(int)/panic(struct) → Error() 文本精确断言（矩阵 R21 族），作为复议入口的显式触发器与兼容基线。
3. **设计留档**（Brainstorm §5 之 I2 PanicError 惰性设计档，复议时直接消费免重新设计）。

**复议触发器（满足任一即重启 G3 评估，详见 §13 与 decision-log D1）**：T1 任一独立下游提出类型化 catch/非 error panic 值消费诉求；T2 品类出现语义组合相近且独立采用 ≥ 本库、或 stars ≥ 1000 的库；T3 本库大版本窗口（v0.2.0+）API 演进评估时随窗重审。

---

## 12. Deferred / Follow-up 清单

> 以下项**不在本轮范围**，登记为独立 follow-up（进 L3 任务拆解包 deferred 清单）。[来源: 收敛报告 §3.3 / §3.7 / §5.1]

| # | 项 | 处置 | 触发/前置条件 |
|---|---|---|---|
| FU1 | staticcheck（I10） | D3 暂缓，登记独立 follow-up（C3 预跑义务保留） | 本地预跑 staticcheck：零告警 → 评估独立 job 入 CI；有存量告警 → 维持暂缓并记录告警清单 |
| FU2 | CI 触发分支扩展（→ feature 分支） | 本轮不做（属 L4 范围变更，需用户另行同意）；以 L3 任务顺序"合入 dev 后立即观察矩阵"缓解 RK5/R7 | 用户同意扩 workflow 触发分支 |
| FU3 | OnTryStart/OnTryEnd hook panic 语义不对称（DP6 vs DP2） | 本轮维持不对称（"最小干预的化石记录"，矩阵 R2 行显式文档化） | v0.2.0 复议窗口：统一 hook panic 语义议题（Q5 同款机制） |
| FU4 | G3 类型化 catch（D1） | 维持拒绝 + 三件套操作化（§11） | T1/T2/T3 任一复议触发器（§11） |
| FU5 | WithName 接通执行路径（Q5） | 维持现状（不接通 Do()/Hooks）+ 文档落点（README:94 + doc.go） | 下游诉求出现；或 v0.2.0 窗口与 G3 同批评估"Hooks 上下文增强" |
| FU6 | G1 Try/TryCtx 双设显式报错变体（D2） | 本轮纯文档措辞，行为变更变体正式否决关闭 | v0.2.0 大版本窗口；或下游 issue 报告因双设静默忽略受损 |
| FU7 | G11 ctx 路径逃逸诊断 | 观察项不立项（低频路径 96B，门禁范围外） | ctx 路径成为高频路径的证据（要求③复议入口） |

---

## 13. 复议入口汇总（Q2=A 要求，spec 附录）

[来源: 收敛报告 §8.4]

| 决策 | 复议入口 |
|---|---|
| D1（G3 拒绝） | T1 下游诉求 / T2 品类信号（独立采用 ≥ 本库或 stars ≥ 1000）/ T3 v0.2.0 窗口 |
| D2（G1 纯文档） | v0.2.0 窗口（与 D1-T3 同窗）；或下游 issue 报告双设静默忽略受损 |
| Q5（WithName 维持现状） | 下游诉求出现；或 v0.2.0 窗口"Hooks 上下文增强"评估 |
| DP6（OnTryStart 不 guard） | v0.2.0 统一 hook panic 语义议题 |
| 要求⑥⑦（日志/配置 no-op） | P1 否决通道（用户否决）；⑥ 另有 ≥2 独立 issue 触发 HC4 重评 |
| 要求⑧（安全 no-op） | 安全类 issue（如 panic 值含敏感信息经重抛外泄场景）→ 评估重抛值脱敏 |
| 要求①③⑨（架构/性能/扩展 no-op） | ① 新交互形态需求 issue；③ 下游 perf issue / 新热点证据；⑨ = D1 三触发器 |

---

## 附录 A：completion_criteria 自检对照（本 spec 起草）

| criteria | 满足位置 |
|---|---|
| 三文件落盘 | docs/spec.md（本文件）+ docs/decision-log.md + docs/open-questions.md |
| 26 行语义矩阵全量收录且逐行一致 | §6.4（6 部分表格，行标签计数 = 26，见 §6.4 末自检行） |
| M1-M16 全收录且每条附判定命令 | §8（16 行表 + M9' 判定命令全文） |
| 9 项要求裁定 9/9 | §9（①-⑨，no-op 六项含理由+复议入口） |
| D1-D6+Q5/Q6 决策 8/8 入 decision-log | decision-log.md（§D1-§D6 + §Q5 + §Q6） |
| B1/RK4 显著位置标注"须用户签署确认" | §6.7 签署门警示框 + B1 行"⚠️须签署" |
| 术语与规范任务单 §3 一致 | §4 术语表（抽查对照见 Task Result） |
| 仓库洁净 | §8 M13；verification_command 输出见 Task Result |
