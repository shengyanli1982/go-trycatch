package gotrycatch

// boundary_test.go — spec §6.4 语义矩阵（26 行）测试锁定载体 + I6 栈可见性 + I7 边界语义。
//
// 矩阵行 → 测试名映射表（M16 判定载体；spec §6.4 全 26 行，行标签格式固定 | R<n> |；
// R1-R1d/R20 允许映射到存量测试名，其余行由本文件测试承载）:
//
// | R1   | TestTryCatchBlock_Do（存量, trycatch_test.go） |
// | R1b  | TestTryCatchBlock_Do（存量, trycatch_test.go） |
// | R1c  | TestTryCatchBlock_Do_PanicReturnsError（存量, trycatch_test.go） |
// | R1d  | TestSemantics_CtxCancelled_FullSkipFace |
// | R2   | TestSemantics_OnTryStartPanic_RoutesToCatch |
// | R3   | TestSemantics_OnTryStartPanic_CatchPanic_RethrowsCatchValue |
// | R4   | TestSemantics_OnTryStartPanic_OnCatchPanic_Isolated |
// | R5   | TestHookPanic_OnTryEnd_PreservesTryError（主用例） |
// | R6   | TestHookPanic_OnTryEnd_PreservesTryError（B1 已签署子用例） |
// | R7   | TestHookPanic_OnCatch_PanicPath_FinallyStillRuns |
// | R8   | TestSemantics_OnCatchPanic_ErrorPath_CatchStillCalled |
// | R9   | TestHookPanic_OnFinally_UserFinallyStillRuns |
// | R10  | TestSemantics_OnFinallyPanic_ErrorPath |
// | R11  | TestSemantics_OnFinallyPanic_PanicPath |
// | R12  | TestSemantics_OnFinallyPanic_CtxCancelPath |
// | R13  | TestSemantics_CatchPanic_RethrowsAfterFinally |
// | R14  | TestSemantics_FinallyPanic_NativePropagation |
// | R15  | TestFinallyPanic_MasksCatchPanic_NativeSemantics |
// | R16  | TestSemantics_HookAndCatchPanic_CatchWins |
// | R16b | TestSemantics_TwoHookPanics_FirstWins |
// | R16c | TestSemantics_PendingPanic_FinallyPanicWins |
// | R17  | TestSemantics_TryCatchR_CatchPanic_RethrowsAfterFinally |
// | R18  | TestSemantics_TryCatchR_CatchPanic_FinallyPanic_FinallyWins |
// | R19  | TestSemantics_TryWithResultAndFinally_FnPanic_FinallyPanic_Masks |
// | R20  | TestSemantics_NilTry_HooksSkipFace |
// | R21  | TestSemantics_PanicNil_ConvertedToPanicNilError / TestSemantics_PanicInt_DefaultConversionText / TestSemantics_PanicStruct_DefaultConversionText（R21 族, §11 I7-③） |
//
// 非矩阵行存量语义资产（任务卡 T02 (b) I7 既有四项 + I6）:
//   - I7-① Try/TryCtx 双设优先级: TestSemantics_TryAndTryCtxBothSet_TryWins（D2/G1，行为不变仅文档化）
//   - I7-② panic(int) default 文本: TestSemantics_PanicInt_DefaultConversionText（R21 族）
//   - I7-③ panic(struct) default 文本: TestSemantics_PanicStruct_DefaultConversionText（R21 族）
//   - I7-④ Do 重复调用: TestSemantics_DoCalledTwice_Reexecutes
//   - I6 栈可见性: TestHookPanic_StackVisibility（M11 命名契约 TestHookPanic_Stack* 前缀）
//
// 交付态（TDD RED，T04 翻转）: 修复行 R4-R12 与新定义行 R16/R16b/R16c 对应测试在修复前代码上
// FAIL（RED 为预期交付态，禁止改断言迁就现状）；维持/锁定行 R1d/R2/R3/R13/R14/R15/R17-R21 +
// I6 + I7 四项 PASS。
// 最终态（T04/dc059f6 修复后）: 全部矩阵行 GREEN，上述"交付态"为 TDD RED 阶段的历史描述；
// 文中"修复前缺陷"措辞均为对修复后行为的回归锁。
//
// 断言纪律（C2）: panic 值一律 assert.PanicsWithValue 精确锁定（期望值均为本文件内实测构造值
// 或 2026-12-08 双工具链实测锚定值）；栈断言宽松包含式；禁止裸 assert.Panics。

import (
	"context"
	"errors"
	"runtime"
	"runtime/debug"
	"testing"

	"github.com/stretchr/testify/assert"
)

// ════════════════════════════════════════════════════════════════════════
// 分区 A: 4 探针改写（spec §6.8(a)，命名契约 TestHookPanic_* / TestFinallyPanic_*）
// ════════════════════════════════════════════════════════════════════════

// TestHookPanic_OnCatch_PanicPath_FinallyStillRuns 锁定矩阵 R7（N1 主场景，修复行 → RED）。
// R7: try panic(T) + OnCatch panic(P_h)
// → try ✓(panic T) / catch ✓(T') / OnF ✓ / fin ✓ / Do() panic(P_h)。
// 修复前缺陷（已修复，本测试为回归锁）: OnCatch 在 defer 体内未隔离，其 panic 使 catch/OnFinally/finally 全部跳过。
func TestHookPanic_OnCatch_PanicPath_FinallyStillRuns(t *testing.T) {
	var caught error
	finallyCalled := false
	onFinallyCalled := false
	assert.PanicsWithValue(t, "boom-in-oncatch", func() {
		New().ApplyOptions(WithHooks(Hooks{
			OnCatch:   func(error) { panic("boom-in-oncatch") },
			OnFinally: func() { onFinallyCalled = true },
		})).
			Try(func() error { panic("boom-in-try") }).
			Catch(func(e error) { caught = e }).
			Finally(func() { finallyCalled = true }).
			Do()
	})
	// T' = stringError{原字符串}（Do() panic 转换 switch 的 case string 分支实读）；修复前 caught=nil（catch 被跳过，现已修复）
	assert.EqualError(t, caught, "boom-in-try", "R7: catch must receive converted try panic T'")
	assert.True(t, finallyCalled, "R7: user finally must still run when OnCatch panics")
	assert.True(t, onFinallyCalled, "R7: OnFinally must still run when OnCatch panics")
}

// TestHookPanic_OnFinally_UserFinallyStillRuns 锁定矩阵 R9（N2 主场景，修复行 → RED）。
// R9: OnFinally panic(P_h) @ 成功路径
// → try ✓(nil) / catch ✗ / OnF ✓(panic 被 guard) / fin ✓ / Do() panic(P_h)。
// 修复前缺陷（已修复，本测试为回归锁）: OnFinally 未隔离，其 panic 使用户 finally 被跳过。
func TestHookPanic_OnFinally_UserFinallyStillRuns(t *testing.T) {
	finallyCalled := false
	catchCalled := false
	assert.PanicsWithValue(t, "boom-in-onfinally", func() {
		New().ApplyOptions(WithHooks(Hooks{
			OnFinally: func() { panic("boom-in-onfinally") },
		})).
			Try(func() error { return nil }).
			Catch(func(error) { catchCalled = true }).
			Finally(func() { finallyCalled = true }).
			Do()
	})
	assert.True(t, finallyCalled, "R9: user finally must still run when OnFinally panics")
	assert.False(t, catchCalled, "R9: success path must not invoke catch")
}

// TestHookPanic_OnTryEnd_PreservesTryError 锁定矩阵 R5（N3 主场景）+ R6（B1 已签署偏离），修复行 → RED。
// 断言形态按 spec §6.8(a) P3 更新: catch 实参 errors.Is(sentinel) + PanicsWithValue(hook 原值)，
// 不再断言 Do() 返回值（修复后 Do() 以 panic 结束）。
// 修复前缺陷（已修复，本测试为回归锁）: OnTryEnd panic 流入 defer panic 分支，try 原始 error 被 P' 覆盖丢弃，Do() 返回 P'。
func TestHookPanic_OnTryEnd_PreservesTryError(t *testing.T) {
	t.Run("R5_TryErrorDeliveredToCatch", func(t *testing.T) {
		// R5: OnTryEnd panic(P)，try 已返回 E≠nil，catch 存在
		// → try ✓(E) / catch ✓(E 原始保全, P-3) / OnF ✓ / fin ✓ / Do() panic(P)
		sentinel := errors.New("original try error")
		var caught error
		finallyCalled := false
		onFinallyCalled := false
		assert.PanicsWithValue(t, "boom-in-ontryend", func() {
			New().ApplyOptions(WithHooks(Hooks{
				OnTryEnd:  func(error) { panic("boom-in-ontryend") },
				OnFinally: func() { onFinallyCalled = true },
			})).
				Try(func() error { return sentinel }).
				Catch(func(e error) { caught = e }).
				Finally(func() { finallyCalled = true }).
				Do()
		})
		assert.True(t, errors.Is(caught, sentinel), "R5: original try error must reach catch intact, not the hook panic conversion")
		assert.True(t, finallyCalled, "R5: user finally must run before hook panic re-throw")
		assert.True(t, onFinallyCalled, "R5: OnFinally must run before hook panic re-throw")
	})
	t.Run("R6_TrySuccess_B1Signed", func(t *testing.T) {
		// R6（偏离 B1，用户已签署 2026-12-08）: OnTryEnd panic(P)，try 成功（E=nil）
		// → try ✓(nil) / catch ✗（hook 缺陷不路由给 catch）/ OnF ✓ / fin ✓ / Do() panic(P 原值)
		catchCalled := false
		finallyCalled := false
		assert.PanicsWithValue(t, "boom-in-ontryend-r6", func() {
			New().ApplyOptions(WithHooks(Hooks{
				OnTryEnd: func(error) { panic("boom-in-ontryend-r6") },
			})).
				Try(func() error { return nil }).
				Catch(func(error) { catchCalled = true }).
				Finally(func() { finallyCalled = true }).
				Do()
		})
		assert.False(t, catchCalled, "R6 (B1): a defective hook must not masquerade as a try failure routed to catch")
		assert.True(t, finallyCalled, "R6 (B1): user finally must run before hook panic re-throw")
	})
}

// TestFinallyPanic_MasksCatchPanic_NativeSemantics 锁定矩阵 R15（F1/DP3，语义锁定行 → 交付态 PASS）。
// R15: catch panic(P_c) + finally panic(P_f) → panic(P_f)——finally 活体 panic 按原生 Go 语义
// 遮蔽 pending 的 P_c 重抛。注意: 这是文档化契约而非缺陷（修复前后行为一致，不计入 RED）。
// panic 值 "panic in finally" 与存量锁定点 trycatch_test.go 的 TestTryCatchBlock_FinallyPanic
// /「Finally panic after catch panic」子测试（T01 已升级）互证。
func TestFinallyPanic_MasksCatchPanic_NativeSemantics(t *testing.T) {
	catchCalled := false
	onFinallyCalled := false
	assert.PanicsWithValue(t, "panic in finally", func() {
		New().ApplyOptions(WithHooks(Hooks{
			OnFinally: func() { onFinallyCalled = true },
		})).
			Try(func() error { return errors.New("try err") }).
			Catch(func(error) {
				catchCalled = true
				panic("panic in catch")
			}).
			Finally(func() { panic("panic in finally") }).
			Do()
	})
	assert.True(t, catchCalled, "R15: catch must have been invoked (its panic became the masked pending value)")
	assert.True(t, onFinallyCalled, "R15: OnFinally runs before user finally")
}

// ════════════════════════════════════════════════════════════════════════
// 分区 B: 矩阵扩展（spec §6.4 逐行机械展开，命名契约 TestSemantics_*）
// ════════════════════════════════════════════════════════════════════════

// TestSemantics_CtxCancelled_FullSkipFace 锁定矩阵 R1d 完整五格（维持行 → PASS）。
// R1d: ctx 已取消 → try ✗ / catch ✗ / OnF ✓ / fin ✓ / 返回 ctx.Err()，
// 且 OnTryStart/OnTryEnd/OnCatch 均未执行（存量 TestTryCatchBlock_Do_ContextCancelled_FinallyExecutes
// 只锁返回ctx.Err与 OnFinally/finally/catch 面；本测试按任务卡 R1d 载体裁定补齐全部跳过格，不改存量）。
func TestSemantics_CtxCancelled_FullSkipFace(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	tryCalled := false
	onTryStartCalled := false
	onTryEndCalled := false
	onCatchCalled := false
	catchCalled := false
	onFinallyCalled := false
	finallyCalled := false
	err := New().
		ApplyOptions(
			WithContext(ctx),
			WithHooks(Hooks{
				OnTryStart: func() { onTryStartCalled = true },
				OnTryEnd:   func(error) { onTryEndCalled = true },
				OnCatch:    func(error) { onCatchCalled = true },
				OnFinally:  func() { onFinallyCalled = true },
			}),
		).
		Try(func() error { tryCalled = true; return nil }).
		Catch(func(error) { catchCalled = true }).
		Finally(func() { finallyCalled = true }).
		Do()
	assert.ErrorIs(t, err, context.Canceled, "R1d: Do must return ctx.Err()")
	assert.False(t, tryCalled, "R1d: try must be skipped on cancelled ctx")
	assert.False(t, onTryStartCalled, "R1d: OnTryStart must be skipped on cancelled ctx")
	assert.False(t, onTryEndCalled, "R1d: OnTryEnd must be skipped on cancelled ctx")
	assert.False(t, onCatchCalled, "R1d: OnCatch must be skipped on cancelled ctx")
	assert.False(t, catchCalled, "R1d: catch must be skipped on cancelled ctx")
	assert.True(t, onFinallyCalled, "R1d: OnFinally must run on cancelled ctx")
	assert.True(t, finallyCalled, "R1d: user finally must run on cancelled ctx")
}

// TestSemantics_OnTryStartPanic_RoutesToCatch 锁定矩阵 R2（维持行，DP6 现状路由，FU3 化石记录 → PASS）。
// R2: OnTryStart panic(P) → try ✗ / catch ✓(P') / OnF ✓ / fin ✓ / 返回 P'（error，非 panic）。
// OnTryStart 不加 guard（DP6: 无实测缺陷不动），panic 流入 defer panic 分支按 R1c 同款路由。
func TestSemantics_OnTryStartPanic_RoutesToCatch(t *testing.T) {
	tryCalled := false
	var caught error
	onFinallyCalled := false
	finallyCalled := false
	err := New().
		ApplyOptions(WithHooks(Hooks{
			OnTryStart: func() { panic("boom-in-ontrystart") },
			OnFinally:  func() { onFinallyCalled = true },
		})).
		Try(func() error { tryCalled = true; return nil }).
		Catch(func(e error) { caught = e }).
		Finally(func() { finallyCalled = true }).
		Do()
	assert.EqualError(t, err, "boom-in-ontrystart", "R2: Do must return P' (converted error), not panic")
	assert.False(t, tryCalled, "R2: try must not run when OnTryStart panics")
	assert.EqualError(t, caught, "boom-in-ontrystart", "R2: catch must receive P'")
	assert.True(t, onFinallyCalled, "R2: OnFinally must run")
	assert.True(t, finallyCalled, "R2: user finally must run")
}

// TestSemantics_OnTryStartPanic_CatchPanic_RethrowsCatchValue 锁定矩阵 R3（维持行，评审补列 → PASS）。
// R3: OnTryStart panic(P) + catch panic(P_c)
// → try ✗ / catch ✓(P')→panic P_c 被 guard / OnF ✓ / fin ✓ / panic(P_c)（finally 后重抛原值）。
func TestSemantics_OnTryStartPanic_CatchPanic_RethrowsCatchValue(t *testing.T) {
	tryCalled := false
	onFinallyCalled := false
	finallyCalled := false
	assert.PanicsWithValue(t, "boom-in-catch-r3", func() {
		New().ApplyOptions(WithHooks(Hooks{
			OnTryStart: func() { panic("boom-in-ontrystart-r3") },
			OnFinally:  func() { onFinallyCalled = true },
		})).
			Try(func() error { tryCalled = true; return nil }).
			Catch(func(error) { panic("boom-in-catch-r3") }).
			Finally(func() { finallyCalled = true }).
			Do()
	})
	assert.False(t, tryCalled, "R3: try must not run when OnTryStart panics")
	assert.True(t, onFinallyCalled, "R3: OnFinally must run before catch panic re-throw")
	assert.True(t, finallyCalled, "R3: user finally must run before catch panic re-throw")
}

// TestSemantics_OnTryStartPanic_OnCatchPanic_Isolated 锁定矩阵 R4（修复行 → RED）。
// R4: OnTryStart panic(P) + OnCatch panic(P_h)
// → try ✗ / catch ✓(P')（P_h 被 guard 记录）/ OnF ✓ / fin ✓ / panic(P_h)（err=P' 被重抛覆盖）。
// 修复前缺陷（已修复，本测试为回归锁）: OnCatch 未隔离，P_h 直接逃逸，catch/OnFinally/finally 全跳过。
func TestSemantics_OnTryStartPanic_OnCatchPanic_Isolated(t *testing.T) {
	tryCalled := false
	var caught error
	onFinallyCalled := false
	finallyCalled := false
	assert.PanicsWithValue(t, "boom-in-oncatch-r4", func() {
		New().ApplyOptions(WithHooks(Hooks{
			OnTryStart: func() { panic("boom-in-ontrystart-r4") },
			OnCatch:    func(error) { panic("boom-in-oncatch-r4") },
			OnFinally:  func() { onFinallyCalled = true },
		})).
			Try(func() error { tryCalled = true; return nil }).
			Catch(func(e error) { caught = e }).
			Finally(func() { finallyCalled = true }).
			Do()
	})
	assert.False(t, tryCalled, "R4: try must not run when OnTryStart panics")
	assert.EqualError(t, caught, "boom-in-ontrystart-r4", "R4: catch must still receive P' when OnCatch panics")
	assert.True(t, onFinallyCalled, "R4: OnFinally must still run when OnCatch panics")
	assert.True(t, finallyCalled, "R4: user finally must still run when OnCatch panics")
}

// TestSemantics_OnCatchPanic_ErrorPath_CatchStillCalled 锁定矩阵 R8（N1 扩展，修复行 → RED）。
// R8: OnCatch panic(P_h) @ error 路径（try 返回 E）
// → try ✓(E) / catch ✓(E) / OnF ✓ / fin ✓ / panic(P_h)。
// 修复前缺陷（已修复，本测试为回归锁）: error 路径 OnCatch（Do() 正常路径分支的 OnCatch guard）未隔离，其 panic 连 catch 都跳过。
func TestSemantics_OnCatchPanic_ErrorPath_CatchStillCalled(t *testing.T) {
	sentinel := errors.New("try error r8")
	var caught error
	onFinallyCalled := false
	finallyCalled := false
	assert.PanicsWithValue(t, "boom-in-oncatch-r8", func() {
		New().ApplyOptions(WithHooks(Hooks{
			OnCatch:   func(error) { panic("boom-in-oncatch-r8") },
			OnFinally: func() { onFinallyCalled = true },
		})).
			Try(func() error { return sentinel }).
			Catch(func(e error) { caught = e }).
			Finally(func() { finallyCalled = true }).
			Do()
	})
	assert.ErrorIs(t, caught, sentinel, "R8: catch must still be called with E when OnCatch panics")
	assert.True(t, onFinallyCalled, "R8: OnFinally must still run when OnCatch panics")
	assert.True(t, finallyCalled, "R8: user finally must still run when OnCatch panics")
}

// TestSemantics_OnFinallyPanic_ErrorPath 锁定矩阵 R10（修复行 → RED）。
// R10: OnFinally panic(P_h) @ error 路径（E≠nil，catch 正常）
// → try ✓(E) / catch ✓(E) / OnF ✓(guard) / fin ✓ / panic(P_h)（E 已送达 catch）。
// 修复前缺陷（已修复，本测试为回归锁）: OnFinally 未隔离，finally 被跳过。
func TestSemantics_OnFinallyPanic_ErrorPath(t *testing.T) {
	sentinel := errors.New("try error r10")
	var caught error
	finallyCalled := false
	assert.PanicsWithValue(t, "boom-in-onfinally-r10", func() {
		New().ApplyOptions(WithHooks(Hooks{
			OnFinally: func() { panic("boom-in-onfinally-r10") },
		})).
			Try(func() error { return sentinel }).
			Catch(func(e error) { caught = e }).
			Finally(func() { finallyCalled = true }).
			Do()
	})
	assert.ErrorIs(t, caught, sentinel, "R10: E must be delivered to catch before OnFinally panics")
	assert.True(t, finallyCalled, "R10: user finally must still run when OnFinally panics")
}

// TestSemantics_OnFinallyPanic_PanicPath 锁定矩阵 R11（修复行 → RED）。
// R11: OnFinally panic(P_h) @ panic 路径（try panic T）
// → try ✓(panic T) / catch ✓(T') / OnF ✓(guard) / fin ✓ / panic(P_h)。
func TestSemantics_OnFinallyPanic_PanicPath(t *testing.T) {
	var caught error
	finallyCalled := false
	assert.PanicsWithValue(t, "boom-in-onfinally-r11", func() {
		New().ApplyOptions(WithHooks(Hooks{
			OnFinally: func() { panic("boom-in-onfinally-r11") },
		})).
			Try(func() error { panic("boom-in-try-r11") }).
			Catch(func(e error) { caught = e }).
			Finally(func() { finallyCalled = true }).
			Do()
	})
	assert.EqualError(t, caught, "boom-in-try-r11", "R11: T' must be delivered to catch before OnFinally panics")
	assert.True(t, finallyCalled, "R11: user finally must still run when OnFinally panics")
}

// TestSemantics_OnFinallyPanic_CtxCancelPath 锁定矩阵 R12（修复行 → RED）。
// R12: OnFinally panic(P_h) @ ctx-cancel 路径
// → try ✗ / catch ✗ / OnF ✓(guard) / fin ✓ / panic(P_h)。
// 修复前缺陷（已修复，本测试为回归锁）: finally 被跳过。
func TestSemantics_OnFinallyPanic_CtxCancelPath(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	catchCalled := false
	finallyCalled := false
	assert.PanicsWithValue(t, "boom-in-onfinally-r12", func() {
		New().
			ApplyOptions(
				WithContext(ctx),
				WithHooks(Hooks{
					OnFinally: func() { panic("boom-in-onfinally-r12") },
				}),
			).
			Try(func() error { return nil }).
			Catch(func(error) { catchCalled = true }).
			Finally(func() { finallyCalled = true }).
			Do()
	})
	assert.False(t, catchCalled, "R12: catch must be skipped on cancelled ctx")
	assert.True(t, finallyCalled, "R12: user finally must still run when OnFinally panics")
}

// TestSemantics_CatchPanic_RethrowsAfterFinally 锁定矩阵 R13（维持行 → PASS）。
// R13: 用户 catch panic(P_c)（error 路径代表用例；panic 路径变体由存量
// TestTryCatchBlock_Do 表内 Nested case 锁定，T01 已升级为精确值断言）
// → catch ✓→P_c 被 catchGuard / OnF ✓ / fin ✓（先于重抛）/ panic(P_c) 原值 finally 后重抛。
func TestSemantics_CatchPanic_RethrowsAfterFinally(t *testing.T) {
	sentinel := errors.New("try error r13")
	var caught error
	onFinallyCalled := false
	finallyCalled := false
	assert.PanicsWithValue(t, "boom-in-catch-r13", func() {
		New().ApplyOptions(WithHooks(Hooks{
			OnFinally: func() { onFinallyCalled = true },
		})).
			Try(func() error { return sentinel }).
			Catch(func(e error) {
				caught = e
				panic("boom-in-catch-r13")
			}).
			Finally(func() { finallyCalled = true }).
			Do()
	})
	assert.ErrorIs(t, caught, sentinel, "R13: catch must receive E before panicking")
	assert.True(t, onFinallyCalled, "R13: OnFinally must run before catch panic re-throw")
	assert.True(t, finallyCalled, "R13: user finally must run before catch panic re-throw")
}

// TestSemantics_FinallyPanic_NativePropagation 锁定矩阵 R14（维持行 → PASS）。
// R14: 用户 finally panic(P_f)（无其他 pending）
// → catch 视路径 / OnF ✓ / fin ✓(中途 panic=已调用) / panic(P_f) 原生传播。
func TestSemantics_FinallyPanic_NativePropagation(t *testing.T) {
	sentinel := errors.New("try error r14")
	var caught error
	onFinallyCalled := false
	assert.PanicsWithValue(t, "boom-in-finally-r14", func() {
		New().ApplyOptions(WithHooks(Hooks{
			OnFinally: func() { onFinallyCalled = true },
		})).
			Try(func() error { return sentinel }).
			Catch(func(e error) { caught = e }).
			Finally(func() { panic("boom-in-finally-r14") }).
			Do()
	})
	assert.ErrorIs(t, caught, sentinel, "R14: E must be delivered to catch before finally panics")
	assert.True(t, onFinallyCalled, "R14: OnFinally must run before user finally")
}

// TestSemantics_HookAndCatchPanic_CatchWins 锁定矩阵 R16（新定义行，DP4 → RED）。
// R16: hook panic(P_h，任一记录点) + catch panic(P_c) → panic(P_c)——catch 覆盖 hook（承诺优先）。
// 赋值纪律（DP4）: hook 记录条件式（pendingPanic==nil 才写），catch 记录无条件式（覆盖）。
// 修复前缺陷（已修复，本测试为回归锁）: OnCatch panic 未隔离直接逃逸，catch 根本不被调用，P_c 无从产生。
func TestSemantics_HookAndCatchPanic_CatchWins(t *testing.T) {
	sentinel := errors.New("try error r16")
	catchCalled := false
	onFinallyCalled := false
	finallyCalled := false
	assert.PanicsWithValue(t, "boom-in-catch-r16", func() {
		New().ApplyOptions(WithHooks(Hooks{
			OnCatch:   func(error) { panic("boom-in-oncatch-r16") },
			OnFinally: func() { onFinallyCalled = true },
		})).
			Try(func() error { return sentinel }).
			Catch(func(e error) {
				catchCalled = true
				panic("boom-in-catch-r16")
			}).
			Finally(func() { finallyCalled = true }).
			Do()
	})
	assert.True(t, catchCalled, "R16: catch must still be invoked after the guarded hook panic")
	assert.True(t, onFinallyCalled, "R16: OnFinally must run before re-throw")
	assert.True(t, finallyCalled, "R16: user finally must run before re-throw")
}

// TestSemantics_TwoHookPanics_FirstWins 锁定矩阵 R16b（新定义行，DP4 → RED）。
// R16b: hook panic ×2（OnTryEnd P1 + OnFinally P2）→ panic(P1)——时序首个胜出，P2 被抑制
// （文档化: 多 hook 缺陷仅传播首个）。本用例路径: try 成功 → catch ✗ / OnF ✓(guard) / fin ✓。
// 修复前缺陷（2026-12-08 实测；已修复，本测试为回归锁）: OnTryEnd P1 流入 defer，OnFinally P2 未隔离直接逃逸（后发者胜出）且 finally 跳过。
func TestSemantics_TwoHookPanics_FirstWins(t *testing.T) {
	onFinallyCalled := false
	finallyCalled := false
	assert.PanicsWithValue(t, "boom-first-r16b", func() {
		New().ApplyOptions(WithHooks(Hooks{
			OnTryEnd: func(error) { panic("boom-first-r16b") },
			OnFinally: func() {
				onFinallyCalled = true
				panic("boom-second-r16b")
			},
		})).
			Try(func() error { return nil }).
			Finally(func() { finallyCalled = true }).
			Do()
	})
	assert.True(t, onFinallyCalled, "R16b: OnFinally must be invoked (its panic P2 is guarded and suppressed)")
	assert.True(t, finallyCalled, "R16b: user finally must run before P1 re-throw")
}

// TestSemantics_PendingPanic_FinallyPanicWins 锁定矩阵 R16c（新定义行，F1 推论 → RED）。
// R16c: hook panic(P_h) pending + finally panic(P_f) → panic(P_f)——F1 覆盖一切 pending 重抛。
// 本用例选 hook pending 变体（catch pending 变体已由 R15 锁定）。
// 修复前缺陷（2026-12-08 实测；已修复，本测试为回归锁）: OnCatch P_h 未隔离直接逃逸，catch 与 finally 均不执行，传播 P_h 而非 P_f。
func TestSemantics_PendingPanic_FinallyPanicWins(t *testing.T) {
	sentinel := errors.New("try error r16c")
	catchCalled := false
	assert.PanicsWithValue(t, "boom-in-finally-r16c", func() {
		New().ApplyOptions(WithHooks(Hooks{
			OnCatch: func(error) { panic("boom-in-oncatch-r16c") },
		})).
			Try(func() error { return sentinel }).
			Catch(func(e error) { catchCalled = true }).
			Finally(func() { panic("boom-in-finally-r16c") }).
			Do()
	})
	assert.True(t, catchCalled, "R16c: catch must still be invoked after the guarded hook panic")
}

// TestSemantics_TryCatchR_CatchPanic_RethrowsAfterFinally 锁定矩阵 R17（维持行，DP7 零代码变更 → PASS）。
// R17: TryCatchR catch panic(P_c) → fin ✓ / panic(P_c)，与 R13 同构（catchGuard 既有范式）。
func TestSemantics_TryCatchR_CatchPanic_RethrowsAfterFinally(t *testing.T) {
	sentinel := errors.New("fn error r17")
	var caught error
	finallyCalled := false
	assert.PanicsWithValue(t, "boom-in-catch-r17", func() {
		TryCatchR[int](
			func() (int, error) { return 0, sentinel },
			func(e error) {
				caught = e
				panic("boom-in-catch-r17")
			},
			func() { finallyCalled = true },
		)
	})
	assert.ErrorIs(t, caught, sentinel, "R17: catch must receive the fn error before panicking")
	assert.True(t, finallyCalled, "R17: finally must run before catch panic re-throw")
}

// TestSemantics_TryCatchR_CatchPanic_FinallyPanic_FinallyWins 锁定矩阵 R18（语义锁定行，走读结论转实测 → PASS）。
// R18: TryCatchR catch panic(P_c) + finally panic(P_f) → panic(P_f)——F1，与 R15 同构。
func TestSemantics_TryCatchR_CatchPanic_FinallyPanic_FinallyWins(t *testing.T) {
	sentinel := errors.New("fn error r18")
	assert.PanicsWithValue(t, "boom-in-finally-r18", func() {
		TryCatchR[int](
			func() (int, error) { return 0, sentinel },
			func(error) { panic("boom-in-catch-r18") },
			func() { panic("boom-in-finally-r18") },
		)
	})
}

// TestSemantics_TryWithResultAndFinally_FnPanic_FinallyPanic_Masks 锁定矩阵 R19（语义锁定行，F1 同族 → PASS）。
// R19: TryWithResultAndFinally fn panic（已转换 err）后 finally panic(P_f) → panic(P_f)，转换 err 被遮蔽。
// （TryWithResult 无 finally 参数，无此行。）
func TestSemantics_TryWithResultAndFinally_FnPanic_FinallyPanic_Masks(t *testing.T) {
	assert.PanicsWithValue(t, "boom-in-finally-r19", func() {
		TryWithResultAndFinally[int](
			func() (int, error) { panic("boom-in-fn-r19") },
			func() { panic("boom-in-finally-r19") },
		)
	})
}

// TestSemantics_NilTry_HooksSkipFace 锁定矩阵 R20（维持行 → PASS）。
// R20: try 与 tryCtx 均未设置（nil-try）→ 立即 return nil 进 defer:
// OnTryStart/try/OnTryEnd/OnCatch/catch 全跳过；OnFinally + finally 执行；返回 nil。
// （该行"OnFinally panic → 重抛"面由 R12 修复覆盖，本测试不断言——维持行交付态须 PASS。）
func TestSemantics_NilTry_HooksSkipFace(t *testing.T) {
	onTryStartCalled := false
	onTryEndCalled := false
	onCatchCalled := false
	catchCalled := false
	onFinallyCalled := false
	finallyCalled := false
	err := New().
		ApplyOptions(WithHooks(Hooks{
			OnTryStart: func() { onTryStartCalled = true },
			OnTryEnd:   func(error) { onTryEndCalled = true },
			OnCatch:    func(error) { onCatchCalled = true },
			OnFinally:  func() { onFinallyCalled = true },
		})).
		Catch(func(error) { catchCalled = true }).
		Finally(func() { finallyCalled = true }).
		Do()
	assert.NoError(t, err, "R20: nil-try must return nil")
	assert.False(t, onTryStartCalled, "R20: OnTryStart must be skipped on nil-try")
	assert.False(t, onTryEndCalled, "R20: OnTryEnd must be skipped on nil-try")
	assert.False(t, onCatchCalled, "R20: OnCatch must be skipped on nil-try")
	assert.False(t, catchCalled, "R20: catch must be skipped on nil-try")
	assert.True(t, onFinallyCalled, "R20: OnFinally must run on nil-try")
	assert.True(t, finallyCalled, "R20: user finally must run on nil-try")
}

// TestSemantics_PanicNil_ConvertedToPanicNilError 锁定矩阵 R21（维持行，I7-② → PASS）。
// R21: panic(nil)（go1.21+）→ runtime 转 *runtime.PanicNilError（非 nil）→ case error 直通，
// 与 R1c 同路径。C2 纪律: 类型断言优先；文本只允许实测值 "panic called with nil argument"
// （go1.21.13/go1.26.11 双端 2026-12-08 实测复核，"nil value" 为流传错误值）。
// GODEBUG=panicnil=1 兼容模式下 recover 返回 nil = 无 panic，维持现状判据不新增处理。
func TestSemantics_PanicNil_ConvertedToPanicNilError(t *testing.T) {
	var caught error
	err := New().
		Try(func() error { panic(nil) }).
		Catch(func(e error) { caught = e }).
		Do()
	var panicNil *runtime.PanicNilError
	assert.ErrorAs(t, err, &panicNil, "R21: panic(nil) must surface as *runtime.PanicNilError")
	assert.ErrorAs(t, caught, &panicNil, "R21: catch must receive the *runtime.PanicNilError")
	assert.EqualError(t, err, "panic called with nil argument", "R21: measured runtime text (C2)")
}

// ════════════════════════════════════════════════════════════════════════
// 分区 C: I7 既有四项（存量语义锁定 → PASS）
// ════════════════════════════════════════════════════════════════════════

// TestSemantics_TryAndTryCtxBothSet_TryWins 锁定 I7-①（D2/G1: 双设时 Try 优先，tryCtx 被忽略 → PASS）。
// 修复仅同步 godoc 措辞（"互斥"→双设优先级），行为不变（2026-12-08 实测锚定）。
func TestSemantics_TryAndTryCtxBothSet_TryWins(t *testing.T) {
	tryErr := errors.New("from try")
	ctxErr := errors.New("from tryctx")
	tryCalled := false
	tryCtxCalled := false
	err := New().
		Try(func() error { tryCalled = true; return tryErr }).
		TryCtx(func(context.Context) error { tryCtxCalled = true; return ctxErr }).
		Do()
	assert.ErrorIs(t, err, tryErr, "I7-1: Try wins when both are set")
	assert.True(t, tryCalled, "I7-1: try must run")
	assert.False(t, tryCtxCalled, "I7-1: tryCtx must be ignored when Try is set")
}

// TestSemantics_PanicInt_DefaultConversionText 锁定 I7-②（R21 族，§11 I7-③ 行为锁 → PASS）。
// panic(int) → default 分支 stringError{fmt.Sprintf("%v", v)}（Do() panic 转换 switch 的 default 分支实读）；
// 期望文本为实测值（2026-12-08 双工具链实测 = "42"）。
func TestSemantics_PanicInt_DefaultConversionText(t *testing.T) {
	var caught error
	err := New().
		Try(func() error { panic(42) }).
		Catch(func(e error) { caught = e }).
		Do()
	assert.EqualError(t, err, "42", "I7-2: measured default-branch conversion text")
	assert.EqualError(t, caught, "42", "I7-2: catch receives the same converted error")
}

// TestSemantics_PanicStruct_DefaultConversionText 锁定 I7-③（R21 族，§11 复议触发器兼容基线 → PASS）。
// panic(struct) → default 分支文本化；期望文本为实测值（2026-12-08 双工具链实测 = "{boom 7}"）。
func TestSemantics_PanicStruct_DefaultConversionText(t *testing.T) {
	type payload struct {
		Name string
		Code int
	}
	var caught error
	err := New().
		Try(func() error { panic(payload{Name: "boom", Code: 7}) }).
		Catch(func(e error) { caught = e }).
		Do()
	assert.EqualError(t, err, "{boom 7}", "I7-3: measured default-branch conversion text")
	assert.EqualError(t, caught, "{boom 7}", "I7-3: catch receives the same converted error")
}

// TestSemantics_DoCalledTwice_Reexecutes 锁定 I7-④（Do 重复调用 → PASS）。
// 同一块重复调用 Do() → 每次重新执行完整流程（全部状态为 Do() 函数局部变量，
// 2026-12-08 实测: 两次调用各自返回 sentinel，try/catch/finally 计数均为 2）。
func TestSemantics_DoCalledTwice_Reexecutes(t *testing.T) {
	sentinel := errors.New("repeat err")
	tryCount := 0
	catchCount := 0
	finallyCount := 0
	block := New().
		Try(func() error { tryCount++; return sentinel }).
		Catch(func(error) { catchCount++ }).
		Finally(func() { finallyCount++ })
	err1 := block.Do()
	err2 := block.Do()
	assert.ErrorIs(t, err1, sentinel, "I7-4: first Do must return E")
	assert.ErrorIs(t, err2, sentinel, "I7-4: second Do must re-execute and return E")
	assert.Equal(t, 2, tryCount, "I7-4: try must run once per Do call")
	assert.Equal(t, 2, catchCount, "I7-4: catch must run once per Do call")
	assert.Equal(t, 2, finallyCount, "I7-4: finally must run once per Do call")
}

// ════════════════════════════════════════════════════════════════════════
// 分区 D: I6 栈可见性（M11 命名契约: TestHookPanic_Stack* 前缀 → PASS）
// ════════════════════════════════════════════════════════════════════════

// TestHookPanic_StackVisibility 锁定 I6: OnCatch hook 内的栈可见性——用户可在 OnCatch 中用
// debug.Stack()/runtime.Stack 捕获 panic 发生点栈（G2 用户侧捕获指引的持续证据，C1）。
// C2 纪律: 栈断言一律宽松包含式（帧名 contains），禁止逐帧/逐行比对。
// 实测锚定（2026-12-08，go1.21.13/go1.26.11 × darwin-arm64）: 栈文本包含本测试函数名
// （panic 发生点 try 闭包帧以 TestHookPanic_StackVisibility.funcN 形态出现）与 Do 帧；
// panic 机器帧名（panic/runtime.gopanic）跨版本渲染有差异，不作为断言对象。
func TestHookPanic_StackVisibility(t *testing.T) {
	var stackText string
	err := New().
		ApplyOptions(WithHooks(Hooks{
			OnCatch: func(error) {
				stackText = string(debug.Stack())
			},
		})).
		Try(func() error { panic("boom-stack-visibility") }).
		Do()
	assert.EqualError(t, err, "boom-stack-visibility", "I6: panic value still converts and returns as usual")
	assert.NotEmpty(t, stackText, "I6: OnCatch must be able to capture a non-empty stack")
	assert.Contains(t, stackText, "TestHookPanic_StackVisibility", "I6: stack must contain the panic origin (try closure frame)")
	assert.Contains(t, stackText, "Do", "I6: stack must contain the Do frame (panic handling runs inside Do's defer)")
}
