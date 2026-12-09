# go-trycatch 完善项目 — L2 规格评审 Notes（docs-spec-review）

> **文档性质**：本文件是 L2 规格评审（docs-spec-review skill）的产物，记录对 `docs/spec.md` / `docs/decision-log.md` / `docs/open-questions.md` 三件套的消歧评审结论、修订清单与核验证据。
> **评审基准**：`.agent-work-b652f803/reports/2026-12-08-design-converge.md`（设计事实权威）、`2026-12-08-normalized-task.md` §3（术语）、`2026-12-08-validation-report.md`（C1-C5/断言纪律）、`2026-12-08-grill-questions.md` 附录 A（4 探针）、仓库源码只读实核。
> **评审纪律**：不发明新需求、不新增设计决策、不重开用户已裁事项（Q1-Q4=A、P1'-P5、8 硬约束、HC5）；语义矩阵保持 26 行、M 指标保持 16 条，仅澄清措辞与修正命令可判定性。
> **日期**：2026-12-08　**评审轮次**：1 轮（≤5 轮约束满足）　**评审人**：tech-writer（L2 Worker）

---

## 1. 总体结论与最终判定

**最终判定：PASS-WITH-NOTES（可进签署门，无阻塞项）**

- 三件套与收敛报告**无设计级矛盾**：语义矩阵 26 行与收敛报告 §2.4 逐行逐字节一致（diff 核验）；§6.5 pseudocode 与收敛报告 §2.5 逐字一致；矩阵 ↔ pseudocode 推演互证全部通过（§3 逐行检查表）；B1-B4、范围冻结 10 项、M1-M16、9 项裁定表均为忠实转写（差异仅节号重映射与授权增强）。rollback_condition 未触发。
- 评审共产出 **22 条修订**（spec.md 21 处 + open-questions.md 1 组状态更新），分类：模糊/口径摆动 6（RN-02/03/05/08/09/10）、内部矛盾/引用错误 3（RN-01/04/07）、转写偏差/上游事实笔误 6（RN-06/11/14/19/20/21）、命令不可判定 6（RN-12/13/15/16/17/18）、开放项状态同步 1（RN-22）。**decision-log.md 零修订**（未发现需改动项）。
- NOTES（须随签署门材料一并知会用户/Orchestrator，均不阻塞）：
  1. **上游收敛报告存在 2 处描述性事实笔误**，已按"pseudocode/源码为准"在 spec 内修正（上游报告作为历史记录不改）：① BenchmarkHotpath_Loop 被误列入"无 hooks"枚举（实测配置 OnTryStart/OnTryEnd，见 RN-06）；② "Do() 5 处调用点改造"计数与 pseudocode 枚举不符（实际 6 个回调调用点 + 重抛点，见 RN-11）。两处均不影响门禁结构性零影响结论与任何行为定义。
  2. **遗留至签署门事项**：OQ-1（B1 有意行为偏离，MUST-HUMAN 签署）+ OQ-8（版本归属，评审已标注"待签署门"，建议随 B1 一并确认）。
- Top 问题（按影响排序，均已修复）：M14 判定引用错节（D6→Q6，RN-20）；M13 白名单与三件套实际落盘目录矛盾（RN-19）；§6.8(b) 测试枚举漏 R3 行导致 M16 映射缺口（RN-07）；"门禁 7 行"两套成员口径摆动（OQ-2 落地，RN-02/03/06/08/09/10）；M1/M4/M10 判定命令含不可执行占位符（RN-13/16/17）。

---

## 2. 修订清单（22 条：位置 / 问题类型 / 问题 → 影响 → 修订 → 依据）

> 类型代码：【模糊】二义/口径摆动；【矛盾】内部不一致；【转写】与上游/源码不符的笔误；【命令】判定命令不可执行/可假阳性。修订均为干净修订（不在 spec 正文留评审标记），M 表命令类修订按既有惯例附〔转写说明〕。

### A. OQ-2 处置（门禁口径统一，6 条）

| RN | 位置 | 类型 | 问题 → 修订 → 依据 |
|---|---|---|---|
| RN-02 | spec §4 术语表"门禁 benchmark" | 【模糊】 | 原定义"README Performance 表列出的 7 行（Do_NoError/…/Do_ContextCancelled/Do_NilTry/PoolReuse）"自相矛盾：README 表实际 7 行 = Do_NoError/Do_Error/Do_ErrorWithFinally/Do_Panic/**TryWithResult/TryCatchR**/PoolReuse（README:206-214 实核），枚举却是 M9' 判定集成员 → 重定义术语为"**M9' 判定集（门禁 benchmark；门禁行 = 判定集内的行）**"，以 §8 M9'-① 枚举为唯一判定口径，README 表 7 行降为"公开基线数值出处"并显式注明两集合成员不重合。依据：OQ-2 处置建议（dispatch 授权采纳）；README 实核。 |
| RN-03 | spec §6.4 列语义"性能路径" | 【模糊】 | "门禁=README 表 7 行"与矩阵行内标注（R1d Do_ContextCancelled、R20 Do_NilTry 标"门禁"）矛盾 → 改为"门禁=M9' 判定集（§4/§8）"。依据：同上；矩阵行标注保持不变（26 行零增删）。 |
| RN-06 | spec §6.6 第 1/3 点 | 【转写】 | **事实错误**：第 1 点把 Hotpath 列入"无 hooks 门禁 benchmark"枚举——实测 benchmark_test.go:296-311 中 BenchmarkHotpath_Loop 配置 OnTryStart/OnTryEnd hooks（全仓仅 Do_Full:58 与 Hotpath_Loop:301 两处配 hooks）→ 第 1 点枚举移除 Hotpath、改为"M9' 判定集全部 benchmark（经逐项实核均未配置 hooks）"；第 3 点将 BenchmarkHotpath_Loop 归入"有 hooks 非门禁面"，如实注明修复后 +1 次 guardErr 调用（OnTryEnd 处）、不在 M9' 采集正则范围、不涉门禁判定，并标注上游笔误性质。依据：benchmark_test.go 源码实核；M9' 采集正则不含 Hotpath（§6.9 步骤 2）。**门禁结论不受影响**：判定集内全部 benchmark 实核无 hooks，"结构性零影响"论证成立。 |
| RN-08 | spec §6.9 步骤 3① | 【模糊】 | "门禁 7 行（…）"裸词 → "M9' 判定集 7 行（…）"，枚举与整数值不变。 |
| RN-09 | spec §8 M9' 阈值① | 【模糊】 | 同上口径替换。 |
| RN-10 | spec §8 M9' 判定命令全文段 | 【模糊】 | "allocs/op 基线整数（门禁 7 行）" → "（M9' 判定集 7 行）"。 |

### B. 内部矛盾 / 引用错误（5 条）

| RN | 位置 | 类型 | 问题 → 修订 → 依据 |
|---|---|---|---|
| RN-01 | spec §3 非目标 3 | 【矛盾】 | 交叉引用错误："拒绝操作化三件套（**§6.7 关联**、decision-log D1）"——§6.7 是兼容性注记（B1-B4），三件套实际在 **§11** → 改为"（详见 §11、decision-log D1）"。依据：spec §11 标题即"G3 拒绝操作化三件套（D1 关联）"。 |
| RN-04 | spec §6.4 列语义"兼容" | 【矛盾】 | 图例只定义 维持/修复/偏离 三值，但矩阵行实际使用五值（R15/R18/R19="语义锁定"、R16/R16b/R16c="新定义"）→ 图例补全两个合法值的定义（语义锁定=现状行为不变首次显式定义并测试锁定；新定义=现状无契约本设计确立）。行为定义零变更。依据：矩阵行原文 + 收敛报告 §7.2-4（新定义行为的诚实标注）。 |
| RN-05 | spec §6.4 列语义 + 约定行 | 【模糊】 | ① R16b 使用符号 P1/P2 指两个 hook panic 原值，与 §6.8 探针编号 P1-P4、§6.2 原则编号 P-1~P-5 三套符号冲突且未入图例 → 列语义补定义并声明符号复用互不相关；② 约定行仅声明"Hooks 已配置"，未声明 catch 列标 ✓ 的行隐含"catch 已配置"前提（R2/R3/R4/R7 等行未显式写"catch 存在"）→ 补前提及未配置时的读法（该列 ✗、其余格不变）。依据：trycatch.go:101-108（panic 路径 OnCatch 与尾部不受 catch 存在性影响）；decision-log DP6 对 R2 的展开（catch(P') ✓ 以配置为前提）。 |
| RN-07 | spec §6.8(b) | 【矛盾】 | 测试枚举漏 **R3**（OnTryStart panic + catch panic）：(a)(b)(c) 三处枚举均无 R3 用例，而 M16 要求矩阵 26 行映射覆盖率 100% 且 R3 不在"允许映射存量测试"白名单（仅 R1-R1d/R20）→ 存量测试无一覆盖 hook panic（grill 实证），R3 将无测试可映射。修订：(b) 枚举在 R2 后补"R3（OnTryStart panic + catch panic → 重抛 P_c，R16 族子用例）"。上游收敛报告 §2.7(b) 同漏（一并上报）。依据：M16 判定规则；矩阵 R3 行；pseudocode panic 分支推演（catch guard 无条件覆盖 → panic(P_c)）。 |
| RN-21 | spec §6.4 R1d 兼容格 | 【转写】 | 证据引用超出实测："trycatch_test.go:490 已锁 OnFinally 执行、OnTryStart/OnTryEnd/OnCatch/catch 跳过"——实核该测试（TestTryCatchBlock_Do_ContextCancelled_FinallyExecutes）仅断言 err=ctx.Err()、OnFinally/finally 执行、catch 跳过；OnTryStart/OnTryEnd/OnCatch 未配置亦未断言，try 未执行亦未断言 → 改为如实列举已锁格，并注明"M16 映射到存量测试时须补这几格断言"。行为定义格（✗/✗/✓/✓/返回 ctx.Err()）零变更，与源码 139-148 行推演一致。依据：trycatch_test.go:490-518 实核。 |

### C. 转写偏差 / 上游笔误（4 条）

| RN | 位置 | 类型 | 问题 → 修订 → 依据 |
|---|---|---|---|
| RN-11 | spec §6.5 结构影响汇总 + §7 #1 行 | 【转写】 | "Do() **5 处**调用点改造"与 §6.5 pseudocode 枚举不符：实际变更 = 新增 guard 隔离 4 处（OnTryEnd、OnCatch@panic 分支、OnCatch@error 分支、OnFinally）+ catch×2 处更名与 DP4 赋值纪律调整 + 重抛点（130-131）语义扩展。上游收敛报告两处均写"5 处"且未给计数口径 → 去掉裸计数，改为按 pseudocode 的完整枚举（pseudocode 自身声明"仅示变更点；未列出语句 = 原样保留"，为唯一权威）。**非设计矛盾**：矩阵 ↔ pseudocode 推演一致，仅摘要计数与 pseudocode 不符。依据：trycatch.go 现状（102/105/114/116/123/168 六个回调调用点 + 130-131 重抛点）与 pseudocode 逐点比对。 |
| RN-14 | spec §8 M2 | 【转写】 | 转写说明不完整：M2 相对收敛报告新增了 DP1-DP7 标题计数子项（收敛报告 M2 仅 D1-D6 + Q5/Q6），原转写说明只解释了判定对象文件变更 → 补全说明（DP 计数为三件套起草新增的完备性检查，判定对象 = decision-log 第一部分），路径统一为 docs/ 前缀。评审核验：新增子项与 spec §2 目标 4"DP1-DP7 全部裁定入 decision-log"自洽，实测 7/6/2 全过。 |
| RN-19 | spec §8 M13 | 【转写】 | 白名单与三件套实际落盘矛盾：M13 阈值"L1-L3：除 `.agent-work-b652f803/` 外 0 条目"，但 L2 三件套与评审产物落盘 `docs/`（git 未跟踪）→ 按字面执行 L2 起草完成即 FAIL。修订：白名单增补 `docs/`（注明均为 git 未跟踪文档产物目录；git 跟踪文件只读围栏不变），附〔转写说明〕声明收敛报告成文时落盘目录未定。依据：本评审 dispatch completion_criteria 6（`git status --porcelain` 仅 `?? .agent-work-b652f803/` 与 `?? docs/`）。 |
| RN-20 | spec §8 M14 | 【转写】 | 引用错节："行数 ≥ 6（**D6 节**六项）"——六项核查清单在 decision-log **Q6** 节（收敛报告原文指其 §3.8 = Q6 节；D6 是"I6 FAIL 时 G2 措辞回退预案"，无六项清单）→ 改为"（对应 decision-log Q6 节六项核查清单）"并附勘误说明。依据：decision-log Q6 节实核（"核查项至少含（六项，供 M14 判定 ≥6）：①-⑥"）。 |

### D. 命令不可判定 / 可假阳性（6 条）

| RN | 位置 | 类型 | 问题 → 修订 → 依据 |
|---|---|---|---|
| RN-12 | spec §8 前言 | 【命令】 | 判定命令缺运行约定（工作目录、文档路径解析、rg 计数为 0 的判定形态）→ 增补"运行约定"注：仓库根目录执行；三件套名解析为 docs/ 前缀；`rg -c` 断言"= 0"以无输出（exit 1）判定；L4 命令语法已核验、实际执行归 L4/L5。 |
| RN-13 | spec §8 M1 | 【命令】 | 原命令 `rg -c '①\|…' spec.md §9`——"spec.md §9"两个 token 会被 rg 当作两个文件路径（§9 不存在 → exit 2），不可执行 → 改写为锚定 §9 裁定表行的等价形式（`rg -c '^[\|] [①-⑨] [\|]' docs/spec.md` = 9 ∧ 逐行三选一关键词计数 = 9），附〔转写说明〕。评审实测 9/9（原文与渲染文两种复制形态等价可执行）。依据：OQ-9 确立的"按原意图改写为等价可判定形式"原则。 |
| RN-15 | spec §8 M3 | 【命令】 | 反向核查"以补充调研 §5.2 原文短语 rg 三件套"存在两处不可判定风险：① 短语未锚定（执行者若误取"零成本推迟"变体，将命中 spec §10.3.3 / decision-log D1-R4 的禁止条款自引 → 假阳性）；② 收敛报告原文的"本行不复现原文以避免自引用误报"防护注记在转写时丢失。修订：核查短语锚定到补充调研 §5.2 引号内原文引用 + 恢复"不复现原文短语"纪律（评审过程中曾试写短语族入 M3 行，复跑反向核查立即在 spec.md 自命中 = 1，实证了该纪律的必要性后回改）+ 显式自引豁免规则 + 限定三件套文件清单；修订后实测正向 1、反向 0。依据：补充调研 §5.2 实核；收敛报告 M3 原注；评审复跑证据。注：本 review-notes 非 M3 判定对象（M3 范围 = 三件套），故本文件可留档短语证据。 |
| RN-16 | spec §8 M4（OQ-9 处置） | 【命令】 | 转写核验：M4 转写意图（HC5 总表数据行 = 21 增量项）与收敛报告 §6 原意一致 ✓；但转写命令仍含不可执行占位符 `<decision-log.md 第五部分>` → 改写为 `sed -n '/^## 第五部分/,/^## 第六部分/p' docs/decision-log.md \| grep -c '^[\|] '` = 22（表头 1 + 数据 21），附〔转写说明〕。评审实测 = 22。依据：dispatch 评审重点 4（OQ-9 转写正确性核验）。 |
| RN-17 | spec §8 M10 | 【命令】 | `rg '…' example_test.go Output 块`——"Output 块"会被当作第二个文件路径，不可执行 → 改为可执行命令 + 显式判定域规则（命中行中位于 `// Output:` 注释块内者计违规；代码/非 Output 注释区命中不计违规但须记录备查），附〔转写说明〕。 |
| RN-18 | spec §8 M11 | 【命令】 | `go test -run` 对零匹配同样 exit 0 → "双端 exit 0"可被空跑假阳性满足（仓库存量无任何 TestOnCatch* 测试，实核）→ 阈值增补"每端输出含 ≥1 行 `--- PASS`"并要求 boundary_test.go 的 I6 测试命名与 -run 模式有交集（建议 TestHookPanic_Stack*，与 §6.8 命名建议一致）。 |

### E. open-questions.md 状态更新（1 组）

| RN | 位置 | 类型 | 修订 |
|---|---|---|---|
| RN-22 | open-questions OQ-2 / OQ-8 / OQ-9 + 汇总表 C | 状态同步 | OQ-2 增"处置状态：已闭环（评审阶段吸收，spec 已修正，列明修订落点 RN-02/03/06/08/09/10）"；OQ-8 增"状态：**待签署门**（随 OQ-1/B1 一并提请用户确认，spec 不发明版本号）"；OQ-9 增"处置状态：转写已核验 + 命令已可执行化（RN-16），L5 按修订命令执行"；汇总表 C 三行闭环阶段同步更新。其余 OQ-1/3/4/5/6/7 不动（收录纪律与级别判定经复核成立）。 |

---

## 3. 语义矩阵 26 行逐行可测试化检查（评审重点 1）

**方法**：每行按 §6.5 pseudocode 推演执行路径，核对每格可否直接翻译为 testify 断言（PanicsWithValue / errors.Is / 布尔标志 / 返回值断言）；复合优先级行（R5-R6/R7-R8/R9-R12/R16 系）逐分支推演赋值纪律。

| 行 | 可直接测试化 | 备注 |
|---|---|---|
| R1/R1b/R1c | ✓ | 存量测试可映射（M16 白名单）；性能路径标注与 M9' 判定集一致 |
| R1d | ✓ | 证据引用已修正（RN-21）；映射存量测试时须补 try/hook 跳过格断言 |
| R2 | ✓ | catch 列前提经 RN-05 显式化；pseudocode panic 分支推演一致（返回 P'，非 panic） |
| R3 | ✓ | 测试枚举缺口已补（RN-07）；推演：catch guard 无条件覆盖 → panic(P_c) ✓ |
| R4 | ✓ | 推演：OnCatch guard 首记录 P_h → catch(P') → 尾部 panic(P_h)，err=P' 被覆盖 ✓ |
| R5 | ✓ | 与 §6.8(a) P3 改写断言（catch 实参 errors.Is + PanicsWithValue）互证一致；B2 对应 |
| R6 | ✓ | B1 签署门标注一致；推演：else-if 分支 returnedErr=nil → catch 不调用 ✓ |
| R7 | ✓ | P1 探针映射（boom-in-oncatch 值与 grill 附录 A 实测输出一致） |
| R8 | ✓ | 现状描述"连 catch 都跳过"与源码 114→116 推演一致 |
| R9/R10/R11/R12 | ✓ | 尾部 guardVoid 推演一致；R12 ctx-cancel 分支（else-if 被 ctxCancelled 短路）✓ |
| R13/R14 | ✓ | (c) 存量断言升级点（175/399/415/244/264）实核存在且值吻合 |
| R15 | ✓ | P4 探针映射（"panic in finally" 与 grill 实测一致）；"语义锁定"已入图例（RN-04） |
| R16 | ✓ | "任一记录点"消歧核验：OnTryEnd（body 记录→error 分支 catch 覆盖）、OnCatch（同分支先行→catch 覆盖）、OnFinally（catch 之后→首记录保护不覆盖）三处推演均 catch 胜出，与 DP4 赋值纪律自洽 |
| R16b | ✓ | P1/P2 符号已消歧（RN-05）；首个胜出 = `pendingPanic == nil` 条件保护，推演一致 |
| R16c | ✓ | finally 不 guard → 原生传播跳过重抛行，F1 推论成立 |
| R17/R18 | ✓ | trycatch_generics.go:61-69 实核同构；R17↔存量 244 升级、R18 新测试 |
| R19 | ✓ | trycatch_generics.go:27-41 实核：finally panic 时转换 err 被遮蔽 ✓ |
| R20 | ✓ | trycatch.go:135-137 实核；OnFinally panic 面由尾部共享 guard 覆盖（R12 族） |
| R21 | ✓ | 文本 "panic called with nil argument" 与验证报告 §2.4 双端实测一致；GODEBUG 分支判据 = 现状 `r != nil`，无新增处理 |

**结论**：26 行全部可翻译为测试断言；行数保持 26（`grep -c '^| R' docs/spec.md` = 26，评审前后一致）；无"未定义"占位；矩阵 ↔ pseudocode 无矛盾。

---

## 4. 一致性核验记录（评审重点 2/3）

### 4.1 spec ↔ 收敛报告（机械 diff + 逐项比对）

| 区块 | 方法 | 结论 |
|---|---|---|
| 语义矩阵（§6.4 ↔ 收敛 §2.4） | 逐行 diff | **26 数据行逐字节一致**；差异仅格式加粗、§2.6→§6.7 引用重映射、"spec 备注"→"本备注"、新增行数自检行（增强，非偏离） |
| pseudocode（§6.5 ↔ 收敛 §2.5） | 逐字 diff | **零差异（逐字一致）** |
| B1-B4（§6.7 ↔ 收敛 §2.6） | diff | 一致；spec 增 B1"⚠️须签署"标注与 MUST-HUMAN 警示框（dispatch 授权的签署门增强） |
| 范围冻结（§7 ↔ 收敛 §5.1） | diff | 一致；差异仅节号/文档名重映射（§2.5→§6.5、§3.4→decision-log D4 等）；"5 处调用点"问题见 RN-11 |
| 测试举证（§6.8 ↔ 收敛 §2.7） | diff | 一致；spec 删去历史注"略超 Q4=A 预估的 6-10+4"（无语义损失）；R3 枚举缺口为上游同源（RN-07） |
| Benchmark 方案（§6.9 ↔ 收敛 §2.8） | diff | 一致（仅加粗格式差异）；采集正则语法有效，BenchmarkDo_PanicTyped 匹配 `BenchmarkDo_` 前缀、首跑即基线与 M12 互证 |
| 热路径论证（§6.6 ↔ 收敛 §2.5 末） | diff | 除 RN-06 处置的 Hotpath 笔误外一致；spec 补 trycatch.go: 行号前缀（增强） |
| M1-M16（§8 ↔ 收敛 §5.2） | diff | 16 条零增删；M2 扩展 DP 计数（RN-14）、M9' 全文段为收敛报告 §8 移交要点 3 的落实；其余差异为路径重映射与本次命令修正 |
| 9 项裁定表（§9 ↔ 收敛 §5.3） | 逐行比对 | 一致（三选一关键词、no-op 六项理由 + 复议入口全数保留） |
| HC5 总表 / RK1-RK6 / 双路径（decision-log ↔ 收敛 §6/§7.1/§4） | 逐项比对 | 一致；21 项 × 档位齐全；rollback_condition 评估声明完整转写 |

### 4.2 源码只读实核（全部引用行号逐一验证）

- **trycatch.go**：16-22（catchGuard）✓；27/58（"互斥"注释）✓；41（Reset 敏感数据注释）✓；49（Reset 清 name）✓；82（catchPanicErr）✓；86-133（defer 单一函数）✓；87（recover 顶层注释）✓；93-100（switch 三分支）✓；101-103（OnCatch@panic）✓；105/116（catchGuard 调用点）✓；107-108（覆盖赋值）✓；111（`returnedErr != nil && tc.catch != nil`）✓；114（OnCatch@error）✓；121-126（OnFinally/finally 调用）✓；130-131（重抛点）✓；150-153（OnTryStart）✓；157（try 调用）✓；167-169（OnTryEnd）✓。
- **trycatch_generics.go**：TryCatchR = 47-73 ✓、catchGuard 调用 = 62 ✓（注：grill 附录 A 写 44-70 为上游笔误，spec 从收敛报告 47-73 = 与源码一致，无需修订）。
- **测试**：裸 `assert.Panics(t,` 全仓 = **6 处**（trycatch_test.go:175/399/415/432 + trycatch_generics_test.go:244/264），与 §6.8(c) 清单及 M15"6 处全部升级"完全吻合；432 行确为 F1/R15 存量锁定点（catch panic "panic in catch" + finally panic "panic in finally"）；490 行 = TestTryCatchBlock_Do_ContextCancelled_FinallyExecutes ✓（断言面见 RN-21）。
- **README.md**：62（finally guarantee 卖点行）✓；94（WithName "Assigns an identifier"）✓；197（"re-panic after finally"）✓；200（Key guarantee 承诺句）✓；Performance 表 = 206-214 ✓，成员 7 行实核（OQ-2 事实基础成立）。
- **benchmark_test.go**：24 个 benchmark ✓；hooks 配置仅 Do_Full（58）与 Hotpath_Loop（301）✓；M9' 判定集全部 benchmark 无 hooks ✓；BenchmarkNew/BenchmarkPoolReuse/BenchmarkDo_Full 存在 ✓。
- **导出面**：顶层 11（TryWithResult/TryWithResultAndFinally/TryCatchR + Hooks/Option/TryCatchBlock + WithContext/WithHooks/WithName + New/NewWithOptions）+ 方法 10（Reset/Try/TryCtx/Catch/Finally/Do/ApplyOptions/Context/Name/Hooks）= 21 ✓，与 §10.3.2 口径一致（stringError.Error 为私有类型方法不计）。
- **.github/workflows/test.yaml**：`push:[dev]` + `pull_request:[main]` ✓；矩阵 1.21.x-1.25.x × 3 OS = 15 格（M8）✓；现状无 vet（范围 #10 增补前提成立）✓。
- **go.mod**：`go 1.21` ✓；直接依赖仅 testify（测试用）✓。

### 4.3 M1-M16 判定命令核验（语法层，16/16）

| # | 核验结论 | 评审处置 |
|---|---|---|
| M1 | 原命令不可执行（"spec.md §9"路径占位）| 改写，**实测 9/9**（RN-13）|
| M2 | 可执行，**实测 7/6/2** | 转写说明补全（RN-14）|
| M3 | 可执行，**实测正向 1、反向 0** | 短语锚定补充调研 §5.2 + "不复现原文短语"纪律恢复 + 自引豁免（RN-15）|
| M4 | 转写意图正确；占位符不可执行 | 改写，**实测 22**（RN-16，OQ-9）|
| M5 | L3 阶段描述性程序，语义完整 | 不动 |
| M6/M7/M8 | 语法有效（L4/合入后执行）| 不动（M8 15 格与 workflow 实核一致）|
| M9' | §6.9 流程 + bench 正则语法有效；判定集口径统一 | RN-09/10 |
| M10 | "Output 块"为范围限定词非路径，原样执行报错 | 改写为命令 + 判定域规则（RN-17）|
| M11 | 语法有效但可空跑假阳性（存量无 TestOnCatch*）| 增 ≥1 PASS 行断言 + 命名交集要求（RN-18）|
| M12 | 语法有效；PanicTyped 匹配 M9' 采集正则、首跑即基线逻辑自洽 | 不动 |
| M13 | 语法有效；白名单与 docs/ 落盘矛盾 | 增补 docs/（RN-19）|
| M14 | 引用错节（D6→Q6）| 勘误（RN-20）|
| M15 | 语法有效；裸断言现状实测 = 6（与 §6.8(c) 吻合）；"=0"判定语义由 §8 前言约定（RN-12）| 不动 |
| M16 | 描述性程序可判定（映射表逐行 grep + 逐名 go test）；R3 缺口经 RN-07 闭合后 26 行全部有测试来源 | 不动 |

---

## 5. 模糊词扫描判定（评审重点 5）

黑名单（review-rules-v1：应该/可能/大概/适当/尽量/最好/一般/较高/较低/显著/明显/部分/很多/少量/快速/稳定 + dispatch 追加：合理/等/若干）全文扫描三件套，逐命中判定：

| 命中 | 位置 | 判定 | 处置 |
|---|---|---|---|
| "适当/合理/尽量/应该/可能" | spec §0.1 | 纪律声明自引 | **豁免**（dispatch 明文） |
| "可能 panic" | spec §6.1（catchGuard 设计意图引述）| 事实性描述（回调 panic 的可能性），非行为要求句 | 保留（与收敛报告 §2.1 逐字一致） |
| "部分采纳（实现方案）" | spec §9 ② | 裁定标签（三选一关键词"实现方案"已在同行满足 M1）| 保留（上游固定标签） |
| "第一/二/…部分"、"显著位置" | spec 节标题 / 附录 A | 结构标签 / 起草 dispatch 验收原文引述（满足位置已机器可查：§6.7 警示框 + ⚠️标注） | 保留 |
| "不可能场景" | spec §4（HC5 元约束定义） | 规范任务单 §3 术语映射原文 | 保留（术语基线） |
| "CI 稳定性代价"、"快速上手"、"跨平台稳定"、"合理性" | decision-log D3/D4/RK3/第六部分 | 决策理由叙述 / doc.go 节名（Quick Start 惯用译名）/ 概念提及（引号内）——均非行为定义 | 保留（收敛报告同源文本，改动即偏离转写忠实性） |
| "若干"、枚举性"等" | 三件套 | **零命中** | — |

**结论**：行为定义层面模糊词零残留；全部命中均属纪律自引、术语基线、裁定标签、上游理由叙述或非行为描述，逐条判定如上。spec §0.1 的"行为定义均落到矩阵确定格值或机器判定命令"自我声明经矩阵逐行检查（§3）与 M 命令核验（§4.3）证实成立。

---

## 6. 内部一致性互证结论（评审重点 3）

1. **§6.4 矩阵 ↔ §6.5 pseudocode**：26 行全量推演一致（§3 表）；赋值纪律（hook 首记录 / catch 无条件覆盖）在 R3/R4/R7/R8/R13/R16/R16b/R16c 各行结果中自洽；共享尾部顺序（OnFinally→finally→重抛）与 F1 遮蔽行为（R14/R15/R16c/R18/R19）一致。
2. **§6.4 矩阵 ↔ §6.8 测试举证**：(a) 4 探针 ↔ R7/R9/R5+R6/R15 映射一致，断言值（boom-in-oncatch / boom-in-onfinally / panic in finally / sentinel）与 grill 附录 A 实测输出逐字吻合；(b)(c) 枚举 + M16 白名单合并后 26 行全覆盖（R3 缺口已补，RN-07）；(c) 6 处升级点与源码实核一致。
3. **M 指标 ↔ §7 范围冻结**：M15（裸断言清零）↔ #7（仅两个存量测试文件含裸断言，实核 6 处全在其中，无越界文件）；M10↔#8；M12↔#9；M16↔#6；M14 核查产物 ↔ "不入仓库常驻文件"（Q6 载体裁定）与 M13 围栏不冲突；M11 命名要求 ↔ #6 命名建议前缀一致。
4. **§6.9 ↔ M9' ↔ §10.2/C4**：同机 A/B 定义（§4 术语）、-count=10 ≥ 5、allocs 整数集、README 绝对值分支逻辑三处口径一致（OQ-2 修正后）。
5. **签署门链路**：§5.1-5（P2 唯一例外）→ §6.7 警示框 + B1 行 → decision-log RK4 → open-questions OQ-1 → 附录 A 自检行，五处指向一致，无断链。

---

## 7. L3 可消费性评估（评审重点 6）

| 消费面 | 判定 | 依据 |
|---|---|---|
| 任务拆解无歧义 | ✓ | §7 十项均含性质/内容/in-scope 依据/out-of-scope 排除项；#1 变更点经 RN-11 枚举化后与 pseudocode 一一对应；#4/#8 内容规格在 decision-log D4/D5 可直接消费 |
| 每任务验证命令 | ✓ | M1-M16 全部语法可执行或判定规则显式（§4.3）；M5 要求 L3 逐任务块带 verification_command，M9' 全文段可整体粘入任务包模板 |
| 依赖图可构造 | ✓ | §10.4 五条顺序约束（先测试后文档 / 红-绿 / A-B 紧随修复 commit / 文档措辞最后 / 合入 dev 后观察矩阵）均为可排序的偏序关系，且与 RK5/D6/FU2 互证 |
| 测试清单可枚举 | ✓ | §6.8 (a)(b)(c)(d) + M16 映射规则 + OQ-7（数量不作验收）闭合；R3 补列后无缺口 |
| 裁定/复议可追溯 | ✓ | §9 复议入口 → §13 汇总 → decision-log 各条复议入口三向一致 |
| 围栏可判定 | ✓ | M13 白名单修正后与 L2/L3 实际产物目录一致 |

---

## 8. 遗留至签署门的事项清单（L2→L3 Gate，MUST-HUMAN）

| # | 事项 | 材料位置 | 性质 |
|---|---|---|---|
| 1 | **B1 有意行为偏离签署**（OnTryEnd panic + try 成功：返回 P' → panic(P)，catch 不调用）| spec §6.7（警示框 + B1 行）、decision-log RK4、open-questions OQ-1 | 用户裁定（同意 → 进 L3；否决 → RK4 回退预案：tryCompleted 标志变体，重跑 M9'）|
| 2 | **版本归属确认**（B1 若签署，semver 语义下 patch vs minor；CHANGELOG 载体）| open-questions OQ-8（评审已标注"待签署门"）| 用户裁定（可延至 L6，但建议随 B1 一并确认）|
| 3 | **上游收敛报告 2 处描述性笔误知会**（Hotpath hooks 配置、"5 处调用点"计数）| 本文件 RN-06 / RN-11；spec 已按 pseudocode 与源码修正 | 知情项（不影响设计结论与签署效力；上游报告作为历史记录不回改）|

**非阻塞遗留（无需签署门动作）**：OQ-3（L4 命名自由度）、OQ-4（4 假设 L4 实测闭环）、OQ-5（D6 观察期）、OQ-6（imported-by 可选核验）、OQ-7（测试数量 L3 定稿）。

---

## 9. 保留不改的上游文本（评审判定说明，防"漏改"质疑）

1. **§2 目标 1 "消除 4 个实测缺陷（N1-N4）"**：N4 的"消除"形态 = 语义锁定（DP3：零代码改造 + 测试锁定），§6.4 R15 与 decision-log DP3 已精确展开，摘要句与详情互引无歧义，不改（改动即偏离收敛报告 §0.1 摘要口径）。
2. **C1 条件"L3 裁剪 I6"（验证报告原文为"L2 裁剪"）**：L2 已裁定保留 I6（范围 #6），裁剪决策点实际后移至 L3，spec 的阶段重锚定正确，不改。
3. **"约 18-22 个测试函数"**：区间预估由 OQ-7 显式豁免（验收以 M16 覆盖率判定，不以数量判定），不改。
4. **grill 附录 A "TryCatchR（44-70）"**：上游笔误，但 spec/decision-log 从收敛报告（47-73）且与源码一致，三件套无需修订，仅在此留档。
5. **decision-log 全部文本**：未发现需修订项（模糊词命中均为理由叙述/节名/概念提及，见 §5 判定表）。

---

## 10. 验收自检（对照本评审 dispatch completion_criteria）

| criteria | 状态 | 证据 |
|---|---|---|
| 1. 评审版 spec 三件套 + review-notes 落盘 docs/ | ✓ | spec.md 21 处修订（干净修订 + M 表〔转写说明〕惯例）；open-questions.md 状态更新；本文件落盘 |
| 2. 修订清单每条含位置/类型/内容 | ✓ | §2（RN-01~RN-22，四类标注）|
| 3. OQ-2/OQ-9 spec 内修正；OQ-8 待签署门标注 | ✓ | OQ-2：RN-02/03/06/08/09/10；OQ-9：RN-16（转写核验 + 命令可执行化）；OQ-8：open-questions 状态行"待签署门" |
| 4. 矩阵 26 行不变；M 16 条不变 + 命令核验 | ✓ | `grep -c '^| R' docs/spec.md` = 26（修订前后一致）；M 表 16 行零增删；命令核验记录 §4.3（L2 阶段命令全部实测，L4 命令语法层核验）|
| 5. 最终判定行 | ✓ | §1：PASS-WITH-NOTES（可进签署门）|
| 6. `git status --porcelain` 仅 `?? .agent-work-b652f803/` 与 `?? docs/` | ✓ | verification_command 输出见 Task Result |
