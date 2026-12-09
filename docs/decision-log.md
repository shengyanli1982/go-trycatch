# go-trycatch 完善项目 — 决策记录（Decision Log / ADR）

> **文档性质**：本文件记录 go-trycatch 完善项目 L2 层全部关键设计决策，采用 ADR（Architecture Decision Record）形态。每条含：**决策（Decision）/ 背景与理由（Context & Rationale）/ 被否选项（Alternatives Considered）/ 证据引用（Evidence）/ 复议入口（Reconsideration，如适用）**。
> **配套文档**：`docs/spec.md`（行为规格 SSOT）、`docs/open-questions.md`（非阻塞开放项）。
> **设计权威来源**：`.agent-work-b652f803/reports/2026-12-08-design-converge.md`。本文件为其决策要素的无歧义转写，不新增设计决策。
> **日期**：2026-12-08

---

## 目录

- [第一部分：Q1 修复设计决策（DP1-DP7）](#第一部分q1-修复设计决策dp1-dp7)
- [第二部分：D1-D6 终裁 + Q5/Q6 默认裁定](#第二部分d1-d6-终裁--q5q6-默认裁定)
- [第三部分：双路径对比结论（类比惯例 vs 第一性原理）](#第三部分双路径对比结论类比惯例-vs-第一性原理)
- [第四部分：风险登记（RK1-RK6）](#第四部分风险登记rk1-rk6)
- [第五部分：HC5 审查总表](#第五部分hc5-审查总表不过度设计逐项检验)
- [第六部分：假设与未验证项（诚实标注）](#第六部分假设与未验证项诚实标注)

---

## 第一部分：Q1 修复设计决策（DP1-DP7）

> 裁决依据 = 设计原则 P-1 至 P-5（见 spec.md §6.2）。DP1-DP7 在 spec.md §6.3 有规格摘要，本部分为完整决策记录。

### DP1 — Hook panic 的处置语义：隔离后是否传播？

- **决策**：隔离后传播——hook panic 与用户 catch panic 同等待遇（P-2）。guard 捕获原始 panic 值（`any`）→ 记录入 pendingPanic → Do() 生命周期继续（后续 hooks、catch、finally 照常执行）→ finally 之后经既有重抛点重抛**原值**。Do() 以 panic 结束（而非返回 error）。
- **背景与理由**：① 与 catchGuard 已发布范式逐字同构（隔离→finally→重抛原值），库内只有一种"回调 panic 语义"，教学面最小；② 保持现状的"传播类"可观察结果（现状 hook panic 同样以 panic 传出 Do()，本修复只补上被跳过的 finally/catch，不改变结果类型），向后偏离最小；③ 静默吞掉 hook panic 违反 P-4（hook panic 是用户代码缺陷，吞掉 = 掩盖 bug）。
- **OnTryStart 边界论证（dispatch 点名）**：OnTryStart panic 时 try 尚未执行——维持现状路由（见 DP6）。与 DP2 的不对称是"最小干预的化石记录"，在语义矩阵 R2 行显式文档化，留 v0.2.0 复议入口。
- **被否选项**：
  - **转 error 返回**（hook panic 转换为 error 从 Do() 返回）——否决：与 catchGuard 范式分裂（catch panic 传播、hook panic 返回 error，两套语义）；且对 OnCatch@panic 路径会与 try 自身的 panicErr 竞争返回值（谁覆盖谁 = 重新引入 N3 类问题）。
  - **静默吞掉 + 仅记录**——否决：违反 P-4，库无日志能力（P1'）连记录通道都没有，吞掉即信息湮灭。
- **证据引用**：收敛报告 §2.3-DP1；grill Q1 钢人论证②；trycatch.go:16-22,130-131（catchGuard 范式）。
- **复议入口**：v0.2.0 统一 hook panic 语义议题（DP6 同款，见 FU3）。

### DP2 — OnTryEnd panic 时 try 原始 error 的保全策略

- **决策**：call-site guard（在 Do body 调用点隔离，不让 panic 流入 defer 的 recover）。OnTryEnd(returnedErr) 的 panic 被 guard 捕获记入 pendingPanic，Do body 正常 return → defer 以 r=nil 走正常/error 分支 → returnedErr（try 原始 error）原样保全：error 路径下 OnCatch(E) 与 catch(E) 收到真实 E（P-3，N3 修复），finally 照常，之后重抛 hook panic 原值。
- **背景与理由（分场景，对应矩阵 R5/R6）**：
  - try 返回 E≠nil + OnTryEnd panic(P)：catch 收到 **E**（现状收到 P'，缺陷）；Do() 以 panic(P) 结束，E 不再作为返回值——但 E 已经送达错误处理通道（OnCatch/catch），信息未丢失；与"catch panic 时 Do() 也不返回 E"的既有形态对称。
  - try 成功（E=nil）+ OnTryEnd panic(P)：catch 不调用（try 没有失败，hook 缺陷不伪装成 try 失败进入用户错误处理逻辑）；Do() 以 panic(P) 结束。**此处与现状偏离 → 兼容性注记 B1（spec.md §6.7，须用户签署）**。
- **被否选项**：
  - **defer 内加 tryCompleted 标志区分 panic 来源**——否决：标志写入落在热路径（每次 Do 都执行），违反"无 hooks 时零新增"目标；panic 分支复杂化（嵌套分支判断来源）。
  - **errors.Join(E, P') 聚合返回**——否决：G7 已裁拒绝（功能域扩张），且改变返回 error 的语义类型。
  - **返回 E 并吞掉 P**——否决：违反 P-4。
  - **维持 panic 分支覆盖（现状）**——即缺陷本身（N3）。
- **证据引用**：收敛报告 §2.3-DP2；grill 附录 A 探针 P3；trycatch.go:107,167-169。
- **复议入口**：B1 若被用户否决 → 回退本决策改采"维持现状路由"变体（见 RK4 缓解预案）。

### DP3 — finally panic 遮蔽 catch panic：定义 + 文档化，还是改造？

- **决策**：维持原生 Go defer 语义（F1：finally 的活体 panic 遮蔽此前被捕获的一切重抛与返回值），文档化 + 测试锁定，不改造。
- **背景与理由（HC5"不做会怎样"双向）**：① F1 与用户手写 `defer finally()` 的行为完全一致（原生 Go 中最后活跃的 panic 传播、先前被 recover 的值不再可见）——最小惊讶原则；② README:200 的既有承诺"If catch itself panics, finally still runs before the panic propagates"在 F1 下不被违反：finally 确实先运行了（执行=被调用），只是它自己也 panic 时，传播者变为 finally 的 panic——承诺句需扩写澄清（B3，已列 README 修订项）；③ N4 的正确定性是"未锁语义"而非"不变量漏洞"：修复动作 = 把遮蔽规则写成显式契约 + 用 PanicsWithValue 锁定传播值（N5 缺口的修复），零代码改造；④ finally 不加 guard 的推论：其 panic 天然作为 defer 体内最后活跃 panic 传出，OnFinally hook 在其之前已执行（观测完整）。
- **被否选项**：
  - **guard 用户 finally 后优先重抛 catch panic（F2）**——否决：偏离原生 Go（手写 defer 时 finally panic 胜出）；且 finally 中途 panic 时其余语句已跳过，F2 只是换成"catch panic 遮蔽 finally panic"，对称困境无净收益。
  - **复合 panic 值（聚合两者）**——否决：需新导出类型或 panic 值结构约定 = 永久 API 面 + 无需求信号（HC5，与 G3 拒绝同标尺）。
- **证据引用**：收敛报告 §2.3-DP3；grill 附录 A 探针 P4；README:200；黑板 SUMMARY L1-2e。
- **复议入口**：无（F1 = 原生语义，维持不涉复议）。

### DP4 — 重抛优先级规则（复合 panic 场景）

- **决策**：`catch panic > 时序首个 hook panic`；用户 finally 活体 panic（F1）覆盖一切。实现 = 赋值纪律（DP5 pseudocode）：hook guard 记录用 `if p != nil && pendingPanic == nil`（首个 hook 胜出）；catch guard 记录用 `if p != nil`（无条件覆盖）。时序保证规则自洽：两个分支中 OnCatch guard 都先于 catch guard 执行 → catch panic 恒覆盖在前的 hook panic；OnFinally guard 在 catch 之后 → 其 panic 不覆盖 catch panic。
- **背景与理由**：① "catch panic 必传播"是已发布承诺（README:197 re-panic after finally），hook panic 传播在现状中无承诺（属未定义行为的偶然产物）——承诺优先；② catch 是错误处理逻辑，其失败对程序正确性的信息量高于观测回调失败；③ 首个 hook panic 胜出 = 时间上更接近根因，且单变量即可表达（最小状态）。
- **被否选项**：
  - **最后 panic 胜出**——否决：破坏 catch panic 传播承诺（OnFinally panic 会吞掉 catch panic 的重抛，重演 N4 类遮蔽且发生在库自己引入的 guard 层，不可辩护）。
  - **hook 优先**——否决：承诺层级倒置。
  - **多 panic 聚合**——否决：见 DP3（永久 API 面 + 无需求信号）。
- **证据引用**：收敛报告 §2.3-DP4；README:197；矩阵 R16/R16b/R16c。
- **复议入口**：无（承诺层级论证为终态）。

### DP5 — guard 结构与变量复用（实现形态决策）

- **决策**：泛化 catchGuard 为一对私有 guard 函数 + 复用现有 `catchPanicErr` 局部变量（更名 `pendingPanic`，语义扩展）与既有重抛点（trycatch.go:130-131）：
  - `guardErr(fn func(error), err error) (panicVal any)`：现 catchGuard 更名泛化，服务 catch、OnCatch、OnTryEnd 三个 `func(error)` 形态调用点；
  - `guardVoid(fn func()) (panicVal any)`：新增同构体，服务 OnFinally（`func()` 形态）；
  - 均为私有符号，零 API 导出面影响；直接传函数值（非闭包包裹），杜绝闭包构造分配（catchGuard 已证此形态 0 allocs）。
- **背景与理由**：① 复用 pendingPanic + 既有重抛点 → defer 尾部热路径零新增分支（重抛检查 `if pendingPanic != nil` 今天就存在）；② 一份隔离范式两个形状，避免三份同构 defer+recover 漂移；③ 私有符号更名零兼容面（编译期机械替换 3 个调用点）。
- **被否选项**：
  - **保留 catchGuard 名 + 另增 hookGuard/hookGuardVoid 两个同构函数**——否决：同文件三份相同 4 行形态，范式碎片化、未来修改漂移风险（HC5 反向：多写两份的"节省"是假节省）。
  - **新增独立 hookPanic 变量**——否决：defer 闭包多捕获一个槽 + 尾部多一个重抛分支（热路径 +1 branch），且需要额外定义 hookPanic 与 catchPanicErr 的双变量优先级合成逻辑——DP4 的赋值纪律在单变量下即是全部实现。
- **证据引用**：收敛报告 §2.3-DP5；trycatch.go:16-22,82,130-131；Do_Panic/TryCatchR_Panic benchmark（1 alloc/16B 全来自 stringError）。
- **复议入口**：无（私有实现细节，完全可逆）。

### DP6 — OnTryStart 处置

- **决策**：不加 guard、不改变现有路由（论证已并入 DP1 边界段）。矩阵 R2 行锁定其行为：try ✗ / OnTryEnd ✗ / OnCatch(P') ✓ / catch(P') ✓（guard 隔离）/ OnFinally ✓ / finally ✓ / Do() 返回 P'。
- **背景与理由**：(a) 该路径 finally 恒执行、无实测缺陷（不在 4 探针内），改它违反 P-5 与围栏"不顺手重构未定位代码"；(b) 语义可辩护：块已进入执行期并在 try 前遭遇 panic，统一 panic 分支给用户提供单一规则"块生命周期内任何 panic 都到达 catch"；(c) 该路径无 pending 的 try 结果，不存在 N3 类覆盖问题（returnedErr 尚为 nil，107 行赋值无损）。
- **被否选项**：
  - **同等 guard（范式机械化推广：所有 hook panic 都 guard）**——否决：OnTryStart 路径无实测缺陷，改它属过度推广（双路径对比中"路径甲"的过度泛化，由 P-5/HC5 元规则裁决为不动，见第三部分）。
- **证据引用**：收敛报告 §2.3-DP6；矩阵 R2/R3/R4；trycatch.go:150-153（OnTryStart 调用点，不在 defer 内）。
- **复议入口**：v0.2.0 统一 hook panic 语义议题（FU3）。

### DP7 — 泛型路径（TryWithResult / TryWithResultAndFinally / TryCatchR）

- **决策**：零代码变更（唯一触及 = catchGuard 更名在 TryCatchR:62 的机械替换，零行为差异）。F1 同构语义以测试实测锁定（不再停留走读级）：矩阵 R17/R18/R19 行，对应 3 个新测试；TryWithResultAndFinally 的 fn panic 转换 err 在 finally panic 时被遮蔽（F1 同族），锁定 1 个测试。
- **背景与理由**：三个泛型函数无 Hooks → N1/N2/N3 缺陷面不存在；TryCatchR（trycatch_generics.go:47-73）与 Do() 同构，finally panic 遮蔽 catch panic（F1）同样成立，catchGuard 隔离 + 重抛范式已就位。grill §6.3 如实标注为走读级，本层升级为设计锁定 + 探针验证义务。
- **被否选项**：
  - **改动泛型函数体**——否决：无缺陷面引入回归风险（P-5）；不改的残余 = F1 走读结论未实测 → 以 R17-R19 测试补足（转实测锁定）。
- **证据引用**：收敛报告 §2.3-DP7；grill §6.3；trycatch_generics.go:47-73（TryCatchR），62（catchGuard 调用）。
- **复议入口**：无（零代码变更，测试锁定语义）。

---

## 第二部分：D1-D6 终裁 + Q5/Q6 默认裁定

> 格式：每项含"裁定结论：D# = …"行（M2/M3 可 grep）+ 理由 + 被否选项 + 证据 + 复议入口。

### D1 — G3（类型化 catch / 原值保留）终裁

- **裁定结论：D1 = 维持拒绝 G3（不新增 PanicError/TryCatch[E] 类导出面），执行拒绝操作化三件套，本层签署为终裁。**
- **理由链（采纳补充调研 §5.4 重写版，替代 Brainstorm §5 原四联链）**：
  - **R1 需求信号缺失（可核验）**：品类独立第三方采用 = 0（成分分解证据 补充调研 §2/§5.1）；本库唯一可确证独立下游（aldian78，4 处 import）0 issues 无诉求。
  - **R2 语义代价（源码级）**：类型过滤"不匹配重抛"与本库"catch 必被调用 + finally exactly-once"两条已对外承诺冲突；重抛毁栈品类内无解（nice 源码自认）。
  - **R3 不可逆性纪律**：新增导出面永久不可收回；需求证据 = 0 时选择不可逆方向的决策支配关系不成立。
  - **R4 修正后的可推迟性**：锁定成本低且显式——I7-③ 行为锁 + I1 文档 = 复议的显式触发器与兼容基线（原 I4 表述已按补充调研 O4 修订改写，不再作为承重腿；禁止复现"零成本推迟"旧表述）。
  - **R5 辅助**：非 error 文本化非本库独有缺陷（ego 独立同构）；HC3 门禁下原值保留须重新举证（gomlx 自认 slow 即放弃举证的先例）。
- **三件套操作化（spec.md §11）**：① I1 文档指引（README Limitations）；② I7-③ 行为锁测试（panic(int)/panic(struct) → Error() 文本精确断言，矩阵 R21 族）；③ 设计留档（Brainstorm §5 之 I2 PanicError 惰性设计档）。
- **被否选项**：
  - **采纳 G3（PanicError{Value any} 保留原值 或 TryCatch[E] 类型过滤）**——否决：R1-R5 理由链；且翻转方无一条理由达到"可核验现状缺口"及以上证据档位（补充调研 §5.3 红队双向攻击后维持拒绝三条承重腿 R1/R2/R3 全部存活）。
- **复议触发器（写入 spec.md §11/§13，满足任一即重启 G3 评估）**：T1 任一独立下游提出类型化 catch/非 error panic 值消费诉求（issue/discussion/PR）；T2 品类出现语义组合相近且独立采用 ≥ 本库、或 stars ≥ 1000 的库；T3 本库大版本窗口（v0.2.0+）API 演进评估时随窗重审。
- **证据引用**：补充调研 §2/§4/§5（2026-12-08 快照 + 附录 A 复核路径）；grill Q3/N9/N10（经补充调研 C1/C2 修正后消费）；验证报告 §8-D1；用户裁定 Q3=A。

### D2 — G1（Try/TryCtx"互斥"注释矛盾）修复形态

- **裁定结论：D2 = 纯文档措辞（trycatch.go:27,58 注释 + README 同步改为"同时设置时 Try 优先，tryCtx 被忽略"），"Do() 对双设显式报错"行为变更变体正式否决关闭。**
- **理由**：① P2 兼容承诺（3 modules 下游，行为变更须 v0.2.0 语义变更公告流程，收益无证据支撑）；② 现状语义已被 TestV1_TryTryCtxBothSet 锁定（验证报告 实验 6 PASS）+ I7-① 入矩阵后双重锁定，未来变更必触发显式评审；③ 0 open issues 无用户受损信号（三档判据第 3 档，不足以支付行为变更代价）；④ grill Q8 对 D2 的中间态挑战（Validate()/DoStrict()）一并否决——新增 API 面与 D1 拒绝 G3 的 R3 纪律同标尺冲突，且"静默忽略"经文档化 + 测试锁后风险已可管理。
- **被否选项**：
  - **Do() 对双设显式报错（行为变更）**——否决：触 P2 兼容承诺，有 3 下游 importer，无必要性证据。
  - **新增 Validate()/DoStrict()（中间态）**——否决：新增 API 面与 D1 的 R3 纪律（API 面纪律）标准冲突。
- **复议入口**：v0.2.0 大版本窗口（与 D1-T3 同窗）；或下游 issue 报告因双设静默忽略受损。
- **证据引用**：grill Q8/N11/N12；验证报告 §8-D2；补充调研 §3.6（traigo variadic 同族教训并入 I1 文案）；trycatch.go:27,58。

### D3 — staticcheck（I10）取舍

- **裁定结论：D3 = 暂缓，不入本次 CI 变更；登记为独立 follow-up（预跑义务保留）。**
- **理由**：① 用户裁定 Q4=A 明文暂缓；② 前置条件 B6 是验证报告 13 项假设中唯一"未验证+风险"项，未经预跑直接入 CI = 引入阻塞风险；③ 三档判据第 3 档（假设性收益）不支付 CI 稳定性代价。
- **被否选项**：
  - **直接入 CI**——否决：B6 未验证，存量告警会阻塞 CI。
  - **全量照做（含 I10）**——grill Q4 选项 B：须先执行 B6 本地预跑，有存量告警即自动降级为 follow-up。
- **follow-up 登记（spec.md §12 FU1）**：本地预跑 staticcheck（C3 纪律）；零告警 → 评估独立 job 入 CI；有存量告警 → 维持暂缓并记录告警清单。
- **证据引用**：验证报告 §3-B6/§7-C3；grill CL3/Q4。

### D4 — 包级 godoc 载体

- **裁定结论：D4 = 新增 doc.go 承载包级 godoc（中文，P4 裁定维持；每个导出符号 doc comment 现状已满足，不动）。**
- **内容规格（L4 消费）**：① 首段库定位 + "何时不该用"（对标 gomlx Overview：不是 if err != nil 的替代品、性能敏感路径的适用性声明）；② 快速上手；③ **核心不变量声明**（finally exactly-once + hook panic 隔离语义 + catch/hook 重抛优先级 + finally 原生遮蔽，与 spec.md §6.4 矩阵一致，措辞与 README:200 扩写版同源）；④ 非 goroutine-safe by design + Pool 模式指引；⑤ WithName 用途说明（Q5 裁定落点：块标识由调用方闭包捕获，库执行路径不消费）。
- **理由**：职责单一、不扰动 trycatch.go 修复 diff 的评审面（修复与文档分离在不同文件，L5 校准清晰）；CL4 已证两选项成本等价 → 取惯例形态（stdlib 高星库 doc.go 惯例）。
- **被否选项**：
  - **trycatch.go 顶部承载包级 godoc**——否决：与 Q1 修复 diff 混在同一文件，污染评审面（CL4：两选项成本等价，取惯例形态）。
- **复议入口**：无必要（完全可逆的实施细节）。
- **证据引用**：收敛报告 §3.4；grill CL4/N11；补充调研 §3.1（gomlx Overview 姿势）。

### D5 — Example 载体边界

- **裁定结论：D5 = 仅 godoc Example（新建 example_test.go ×3），examples/ 目录维持现状 2 个 demo 不新增，避免双载体漂移。**
- **三个 Example 规格（L4 消费）**：
  - `ExampleTryCatchBlock_Do`（基础链式，Output 确定性字符串）；
  - `ExampleHooks_OnCatch`（**用户侧 slog + runtime.Stack 64KB buf 集成示范**——用户侧示例不触 HC4/P1'；**C2 陷阱预警**：slog TextHandler 默认输出 time= 字段破坏 Output 确定性，须用 ReplaceAttr 去除 time 键或改用无时间戳 handler；栈内容禁止进 Output，只允许打印确定性布尔如 `n > 0`）；
  - `ExampleTryWithResult`（泛型）。
- **理由**：品类渲染 Example 实况最高仅 2 个（补充调研 C1 修正后：dogo 2、nice 1、gomlx 0）→ 3 个落地即品类第一（O5 修订版第三理由"品类门面竞争"）。
- **被否选项**：
  - **examples/ 目录新增 demo**——否决：与 godoc Example 双载体漂移（验证报告 §8-D5）。
- **flaky 兜底（B3 缓解）**：任一 Example Output 在 CI 矩阵出现平台相关漂移 → 降级为无 Output 块的编译型示例（保编译腐烂防御，弃输出断言）。
- **复议入口**：CI 矩阵实测数据（D6 同款机制）。
- **证据引用**：收敛报告 §3.5；补充调研 §2/§3.1（C1 修正）；grill CL5/N10（经 C1 修正后消费）。

### D6 — I6 FAIL 时 G2 措辞回退预案

- **裁定结论：D6 = 未触发（V1 = PASS），预案保留为跨平台兜底：I6 入库后 CI 矩阵（1.21.x-1.25.x × 3 OS）任一格 FAIL → G2 文档措辞按实测限定适用平台/版本（预写条件句进风险登记），不整体撤销 G2。**
- **理由**：C5 残余风险登记（darwin-arm64 × 双工具链已实测，windows/linux × go1.22-1.25 由 CI 矩阵承接）；I6 保留本身是 C1 条件约束（裁 I6 则 G2 措辞强制降级——Q4=A 已裁保留，条件自洽）。
- **L3 顺序义务**：先测试后文档（验证报告 §8 实证支持）；且按 N13 口径，CI 矩阵仅在 dev push/main PR 触发 → L3 任务顺序 = 合入 dev 后立即观察矩阵结果，再定 G2 最终措辞（R7 缓解；**不改 workflow 触发分支**——属 L4 范围变更需用户另行同意，本轮默认不做，见 spec.md §12 FU2）。
- **被否选项**：
  - **整体撤销 G2**——否决：V1=PASS 主缺口已闭合，残余仅跨平台面，撤销过度。
  - **扩 workflow 触发到 feature 分支**——否决：属 L4 范围变更，需用户另行同意（本轮不做）。
- **复议入口**：CI 矩阵任一格 FAIL 触发条件句。
- **证据引用**：收敛报告 §3.6；验证报告 §2.5/§7-C5；grill N13/R7。

### Q5 — WithName 死字段处置（默认裁定）

- **裁定结论：Q5 = 维持现状（WithName/Name() 不接通 Do()/Hooks 执行路径），doc.go + README Options 表写明"块标识需调用方闭包捕获，Name() 仅供调用方自查"。**
- **理由**：① 接通（Hooks 回调携带块身份 / Hooks 增字段）= 行为变更 + Hooks 结构体布局变更 → 触 B/op 举证义务（且 M9 基线正在修正中，不叠加第二个变更面）；② 本轮 Q1 修复已触及全部 Hooks 调用路径，叠加第二个行为变更会污染 A/B 归因（修复的 benchmark 举证要求单一变量）；③ 闭包捕获 name 是 Go 惯用法一行解（grill Q5 反向钢人②）；④ 0 issues 无下游诉求（三档判据第 3 档）；⑤ HC4 已裁不重开 slog 桥接，"多块共享 logger 需块身份"的最强场景已属用户侧可解。
- **文档落点（本轮必做，消除"API 面装饰"批评）**：README:94 "Assigns an identifier" 行扩写 + doc.go §⑤（D4）。
- **被否选项**：
  - **接通 WithName 到 Hooks 执行路径**——否决：布局变更 + 双变更面污染 A/B 归因（见理由①②）。
- **复议入口**：下游诉求出现；或 v0.2.0 窗口与 G3（D1-T3）同批评估"Hooks 上下文增强"（届时按 P2 增量规则：Hooks 加新字段 keyed-struct 兼容）。
- **证据引用**：收敛报告 §3.7；grill Q5/N12；trycatch.go:49（Reset 清空 name）、options.go WithName/Name()。

### Q6 — M9 出处修正 + M14 新增（默认裁定）

- **裁定结论：Q6 = M9 修订为"同机 A/B 判定形态"（spec.md §8 M9' 全文），新增 M14 README 图文一致性核查（一次性核查任务，产物入 L3 任务包/L4 变更记录，不在仓库新增常驻 checklist 文件）。**
- **M9 修订理由**：README Performance 表仅 ns/op + allocs/op 两列（grill N14），原 M9 的 B/op 阈值（0B/24B/16B）实为 Research 附录 A 的 darwin/arm64 本机值——出处混用致异机场景不可判定（补充调研 O7）。修订后判定逻辑三层：allocs/op 对 README 列整数严格相等（确定性指标，跨机可判）；B/op 与 ns/op 仅同机 A/B（基线 commit vs 修复 commit，中位数，±5%/不增）；README ns/op 绝对值仅当运行机 = i5-12400F 参与判定（C4）。
- **M14 理由**：README 是最大文档主张载体（8 代码块 + 1 流程图 + 1 性能表），Example 只覆盖其中 3 个 API，其余永久在 CI 外（grill Q6 钢人②）；N15 已给出漏网实例（Execution Flow 图缺 ctx-cancel 路径的 hook/catch 跳过与 OnFinally 仍调用）。核查项至少含（六项，供 M14 判定 ≥6）：① Execution Flow 图 ↔ 矩阵 R1d/R20（本轮修图）；② README:200 Key guarantee ↔ 矩阵 R13/R15/R16（本轮扩写，B3）；③ Performance 表 ↔ M9' 基线锚定说明（补 B/op 出处脚注或维持两列 + 注明复现命令）；④ Features 表 "finally guarantee" 行 ↔ 修复后语义；⑤ badge 链接（I15 修链后全量点验）；⑥ 8 个代码块 API 拼写 ↔ go doc 导出面。
- **载体裁定（HC5）**：常驻 checklist 文件 = 文档官僚主义（grill Q6 反向钢人①，采纳）——一次性核查即可，README 后续变更由 review 流程承接。
- **被否选项**：
  - **M9 按原字面执行（B/op 阈值对 README）**——否决：README 无 B/op 列，异机不可判定（违反"全部可程序化断言"）。
  - **M14 常驻 checklist 文件**——否决：文档官僚主义，无人维护的清单腐烂更快。
- **复议入口**：无（指标可执行性修正）。
- **证据引用**：收敛报告 §3.8；grill Q6/N14/N15；补充调研 §7-O7；验证报告 §4-M9。

### Q9 回应 — HC5 对称性（三档证据判据显式采纳）

- **裁定结论：显式采纳三档证据强度判据作为 HC5 的统一操作化**——第 1 档已发生事故 > 第 2 档可核验现状缺口 > 第 3 档假设性未来风险；功能增量与文档/测试增量同尺。
- **背景**：grill Q9（P2）指出 HC5 对功能严格/对文档宽松的证据标准不对称。按三档判据重验本轮全部增量项（见第五部分 HC5 总表档位标注）：Q4=A 裁定结果与三档判据重排结果一致（I8 为唯一"档位低于裁定"项，已诚实标注并由用户裁定背书）；不存在需要重排的取舍，Q9 关闭。
- **声明**：文档/测试增量的准入不再享受宽松标尺——每项均标注档位（第五部分）。
- **证据引用**：收敛报告 §3.9；grill Q9。

---

## 第三部分：双路径对比结论（类比惯例 vs 第一性原理）

> 对象：Q1 修复形态 + 整体范围。路径甲 = 类比惯例驱动（catchGuard 既有范式 / gin CustomRecovery / k8s HandleCrash-PanicHandlers 的 recover 姿势）；路径乙 = 第一性原理/约束驱动（从 finally exactly-once 承诺的逻辑闭包 + P-3/P-4 原则推导，不参照任何既有实现）。[来源: 收敛报告 §4]

| 决策点 | 路径甲（类比）会给出 | 路径乙（第一性）会给出 | 收敛/分歧 | 本设计采纳 |
|---|---|---|---|---|
| hook panic 是否隔离 | 隔离：catchGuard 先例；k8s HandleCrash 逐个 recover；gin 中间件 recover 包裹 | 隔离：承诺 P-1 要求 finally 调用点之前的一切回调 panic 不得未捕获传播，否则 ∃路径 count(finally)=0，承诺为假——隔离是承诺成为定理的充要修补 | **收敛** | 隔离（DP1） |
| 隔离后是否传播 | 传播：catchGuard 重抛先例；k8s ReallyCrash=true 默认"记录后重抛" | 承诺本身不涉传播；由 P-4（静默禁止）独立推出必须传播；传播形态由 P-2 一致性推出原值 | **收敛**（甲靠先例、乙靠原则，终点相同） | 重抛原值（DP1/DP4） |
| OnTryEnd 吞 error 的修法 | 类比不直接给出（gin/k8s 无对应物）→ 需外推 | **P-3 信息保全直接推出 call-site guard**：观测层 panic 不得进入会覆盖 returnedErr 的通道（路径甲覆盖不到的盲区） | **分歧→乙补甲** | call-site guard（DP2），双路径合成 |
| OnTryStart 是否同样 guard | 同等对待（范式机械化推广） | P-1 已满足 + P-5 最小干预 → 不动 | **分歧**，裁决元规则 = P-5 + 围栏（只修实测缺陷） | 不 guard（DP6） |
| finally 遮蔽处置 | 类比原生 Go defer（手写样板即 F1）；k8s/gin 无 finally 概念 | F1 = 承诺 P-1 的"执行=被调用"定义下无矛盾；改造需新抽象违反 HC5 | **收敛**（甲的类比对象此处是语言本身） | F1 维持+锁定（DP3） |
| 重抛优先级 | 先例缺位（catchGuard 场景无竞争者）→ 类比沉默 | 承诺层级推出 catch > hook；因果时序推出 hook 间首个胜出 | **乙独有** | DP4 赋值纪律 |
| 整体范围（修多少） | 类比倾向"把 gin/k8s 的 handler 隔离全套搬来"→ 范围膨胀 | 承诺闭包精确圈定：仅 4 探针缺陷 + 承诺锁定必需的语义定义（矩阵 26 行）+ 零 API 面变更 | **分歧**，乙胜出（HC1/HC5 边界） | spec.md §7 冻结清单 |

**结论行**：双路径在"隔离 + finally 后重抛 + F1 维持"三个主干上收敛；在 OnTryStart（甲过度推广）、整体范围（甲膨胀）两处分歧，均由 P-5/HC5 元规则裁决为乙方案；OnTryEnd 修法与重抛优先级两处为路径乙独有产出（甲沉默区），证明第一性路径对本问题的必要性与互补性。收敛为主、分歧已裁决并留档。

---

## 第四部分：风险登记（RK1-RK6）

> L3/L4 消费。[来源: 收敛报告 §7.1]

| # | 风险 | 等级 | 缓解 |
|---|---|---|---|
| RK1 | guard 闭包逃逸导致 allocs 增加（预判不发生：catchGuard 同构体已证 0-alloc） | 低 | M9'-① allocs 整数严格相等即拦截；实现纪律：guard 直接传函数值，禁止调用点闭包包裹 |
| RK2 | ExampleHooks_OnCatch 的 slog Output 非确定（time= 字段）→ M10 FAIL | 中 | D5 预写陷阱处置（ReplaceAttr 去 time / 无 Output 降级兜底 B3） |
| RK3 | 矩阵测试在 windows 平台行为差异（panic 值字符串化路径差异） | 低 | 断言全部用精确 panic 原值（PanicsWithValue 对 string 值跨平台稳定）；CI 矩阵承接（C5），FAIL → D6 同款措辞限定机制 |
| **RK4** | **用户对 B1 偏离（OnTryEnd+try 成功 → panic 而非 error 返回）不认可** | **中** | **spec.md §6.7 兼容性注记显式提交 L2→L3 签署门（MUST-HUMAN，Full-Auto 不降级）；否决则回退本层改采"维持现状路由"变体（DP2 被否选项之一，需 tryCompleted 标志，热路径 +1 写）** |
| RK5 | L4 在 feature 分支开发期 CI 不触发（N13） | 低-中 | L3 任务顺序：合入 dev 后立即观察矩阵（D6/R7 处置）；本地双工具链跑 M6/M15 前置 |
| RK6 | README:200 扩写措辞与 doc.go/矩阵三处漂移 | 低 | 单一来源纪律：三处措辞同源于 spec.md §6.4 矩阵，M14 核查项覆盖 |

**rollback_condition 评估声明**：dispatch 条件「若 Q1 修复与"API 100% 向后兼容"或性能门禁存在不可调和冲突（任何修复形态都必然破坏其一），停止并 FAIL 上报」——**评估结论：未触发**。① API 兼容：修复形态零导出面变更（私有 guard + 局部变量更名），语义偏离全部集中于 4 个实测缺陷象限 + B1 一处有意偏离（spec.md §6.7），属 Q1=A 授权修复范围，非"任何修复形态都必然破坏兼容"的不可调和冲突；② 性能门禁：门禁 benchmark 全部无 hooks → guard 结构性不执行，allocs 增量恒 0、ns/op 增量 = ±1 比较指令（spec.md §6.6），不存在不可调和冲突。唯一残余性能面（Do_Full，非门禁）有 A/B 记录义务与 RK1 拦截。[来源: 收敛报告 §7.3]

---

## 第五部分：HC5 审查总表（不过度设计逐项检验）

> 每个设计决策过"不做会怎样"+ 三档判据（Q9 裁定的 HC5 统一操作化）。档位：1=已发生事故 / 2=可核验现状缺口 / 3=假设性未来风险。[来源: 收敛报告 §6]

| 决策/增量 | 不做会怎样（具体失败模式） | 档位 | 判定 |
|---|---|---|---|
| DP1 隔离+重抛 | README:200 承诺继续为假；3 modules 下游可踩"finally 不执行"（资源泄漏/状态不一致）；L5 按 README 校准必 FAIL | 1-2 | 做 |
| DP2 OnTryEnd call-site guard | try 原始 error 继续被观测层缺陷吞掉（数据丢失类，探针实测）；catch 收到错误对象做错误决策 | 1-2 | 做 |
| DP3 F1 不改造 | 不改造无失败（=原生 Go 语义）；改造的失败面 = 新抽象 + 偏离手写直觉 → 改造方过不了 HC5 | 3（改造侧） | 不改造，锁定 |
| DP4 优先级规则 | 复合 panic 行为由实现细节偶然决定，不可测试不可文档化，未来重构静默漂移 | 2 | 做（成本=赋值纪律，零新增状态） |
| DP5 泛化 guard+变量复用 | 不做泛化 = 三份同构 defer+recover 漂移风险；不复用变量 = 热路径 +1 分支 + 双变量合成逻辑 | 2 | 做 |
| DP6 OnTryStart 不动 | 动了 = 无缺陷面偏离（B 类风险）+ 违背围栏"不顺手重构" | — | 不动 |
| DP7 泛型零代码变更 | 改了 = 无缺陷面引入回归风险；不改的残余 = F1 走读结论未实测 → 以 R17-R19 测试补足 | 2（测试侧） | 不改码，补测试 |
| D1 拒绝 G3 | 做了 = 永久 API 面 + 语义子系统重设计，需求信号 0；不做 = 文本化 workaround 一行，I7-③ 锁定现状 | 3（做侧） | 拒绝 |
| D2 纯文档 | 不改注释 = 用户按"互斥"误解静默走错分支（真实缺陷源 E16）；改行为 = 兼容成本无证据支撑 | 2（文档侧） | 纯文档 |
| D3 staticcheck 暂缓 | 入了且存量告警 = CI 阻塞；不入的失败面 = lint 缺口（vet 已覆盖官方底线） | 3 | 暂缓 |
| D4 doc.go | pkg.go.dev 无 Overview（N11 公开门面可见），Go Report Card 标注，要求⑤缺口 | 2 | 做 |
| D5 Example ×3 | 全库 0 可执行示例（F2），README 代码块腐烂不可检测；品类渲染 Example 最高 2 个，补齐即第一 | 2 | 做 |
| D6 预案保留 | 无预案 = I6 平台 FAIL 时 G2 措辞临时争议；预案成本 = 一条条件句 | 3（低成本兜底） | 保留 |
| Q5 维持现状 | 接通 = 布局变更 + 双变更面污染 A/B 归因；不接通 = WithName 用途文档缺失（本轮补文档即闭合） | 3（接通侧） | 维持+文档 |
| Q6 M9'+M14 | 不修 M9 = L5 按字面执行不可判定（O7）；不做 M14 = N15 类图文漂移无核查 | 2 | 做 |
| I6 栈可见性 | G2 主张退回单次实验背书，违调研附录 B 纪律；C1 条件绑定 | 2-3 | 做（Q4=A） |
| I7 矩阵 | 核心承诺（finally 恒一次/catch panic 必传播）继续无测试锁（N5），重构可静默破坏 | 2 | 做（Q4=A） |
| I8 PanicTyped | default 分支门禁永久失明（F3），门禁覆盖声明与测量现实不符 | 3（诚实标注） | 做（Q4=A 裁定背书） |
| I9 vet | Go 官方最低质量线在任何环节都不执行（F5） | 2 | 做（Q4=A） |
| M14 载体=一次性核查 | 常驻 checklist = 文档官僚主义；一次性的失败面 = 未来 README 变更无自动核查 → 由 review 流程承接 | 3（常驻侧） | 一次性 |
| hook panic benchmark 不新增 | bug 路径无性能意义（不为不可能场景设门禁）；行为已由矩阵测试锁定 | — | 不做 |

---

## 第六部分：假设与未验证项（诚实标注）

> 本部分如实登记设计所依赖但尚未实测闭环的假设，全部有 L4 验证义务或测试锁定路径，不豁免举证。[来源: 收敛报告 §7.2]

1. **guard 形态 0-alloc 预判**基于 catchGuard 存在性证明（同构体已在门禁 benchmark 中零贡献），**修复后实现须以 M9' 实测确认**，预判不豁免举证（C1' 纪律同款）。→ 闭环路径：M9'-① allocs 整数严格相等。
2. **Do_Full ns/op 增量量级**（预判 +几 ns，非门禁）未实测——闭环路径：L4 A/B 记录在案（M9'-④）。
3. **泛型路径 F1 结论仍为走读级**（grill §6.3 同款标注）——闭环路径：R17-R19 测试入库后转实测锁定（M16 覆盖）。
4. **矩阵 R4/R16/R16b/R16c 的复合场景为本设计新定义行为**（现状无契约），其"合理性"依据 = DP4 承诺层级论证，非实测现状——闭环路径：测试将其锁定为契约后即为可验证语义（M16）。

---

## 附：决策记录完整性自检

| 项 | 数量 | 位置 |
|---|---|---|
| DP1-DP7（Q1 修复决策） | 7/7 | 第一部分 |
| D1-D6（终裁） | 6/6 | 第二部分 |
| Q5/Q6（默认裁定） | 2/2 | 第二部分 |
| Q9（HC5 对称性裁定） | 1/1 | 第二部分 |
| 双路径对比结论 | 7 决策点 + 结论行 | 第三部分 |
| 风险登记 RK1-RK6 | 6/6 | 第四部分 |
| HC5 审查总表 | 21 项 × 档位 | 第五部分 |
| 假设与未验证项 | 4 项 | 第六部分 |

每条决策含：决策 / 理由 / 被否选项 / 证据引用（DP1-DP7、D1-D6、Q5/Q6 另含复议入口）。

---

## 第七部分：签署后勘误与裁定记录（L4 执行期，追加不改写前文）

### ERR-1 — M9' 判定③ 口径裁定：双向字面阈值 → 单向回归门禁（2026-12-08，用户裁定）

- **背景**：T06 同机 A/B 实测中，判定③（ns/op ±5% 双侧字面阈值）被两条统计显著的**加速**行触发字面 FAIL：主证轮（go1.21.13）Do_NilTry -5.48%、次证轮（go1.26.11）TryCatchR_NoError -8.53%。绝对差均亚纳秒级（-0.56ns/-0.50ns），分布零重叠（benchstat p=0.000），基线三明治自校验稳定（漂移 ≤1.07%~4.01%）。
- **事实依据**：① allocs/op 判定集全线逐位相等、B/op 逐项不增（硬指标零回归）；② 两条超阈行均为无 hooks 路径，guard 结构性不可达（spec §6.6 论证成立）；③ 跨轮超阈行不一致 = 编译器内联/布局副产物特征，非库层面系统性变化；④ spec §6.9 步骤 4 预设的"guard 指令开销"成因与事实（加速）不符，属 spec 起草期缺口。
- **裁定**：M9' 判定③ 的解释口径 = **单向回归门禁**（fix 中位数 ≤ base 中位数 ×1.05），显著加速不构成 FAIL。P3 原始意图"无回归门禁"为意图权威，±5% 双侧字面表述为起草期操作化偏差。**M9' 总结论按裁定后口径 = PASS**。
- **裁定人**：用户（2026-12-08，L4 执行期结构化质询确认）。
- **审计链处置**：原字面 FAIL 判定行保留于 `.agent-work-b652f803/reports/2026-12-08-perf-ab.md` 不改写；按本裁定追加"裁定后结论"段落；裁定记录全文见 `.agent-work-b652f803/reports/2026-12-08-m9-ruling.md`。spec.md 正文不回改（勘误以本记录为准）。
- **复议入口**：若后续轮次出现**回归方向**超阈（fix > base×1.05），本裁定不适用，按 spec §6.9 处置分支回退评估。
