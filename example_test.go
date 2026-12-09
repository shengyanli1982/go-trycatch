package gotrycatch

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"runtime"
)

// ExampleTryCatchBlock_Do 演示基础链式用法：Try 返回错误，Catch 处理错误，
// Finally 执行清理，Do() 返回该错误。try 中的 panic 也会被转换为 error
// 并走同一条 Catch/Finally 路径。
func ExampleTryCatchBlock_Do() {
	err := New().
		Try(func() error {
			return errors.New("something went wrong")
		}).
		Catch(func(err error) {
			fmt.Printf("caught: %v\n", err)
		}).
		Finally(func() {
			fmt.Println("cleanup")
		}).
		Do()

	fmt.Printf("returned: %v\n", err)
	// Output:
	// caught: something went wrong
	// cleanup
	// returned: something went wrong
}

// ExampleHooks_OnCatch 演示用户侧可观测性集成：在 OnCatch 钩子中用 slog
// 记录错误，并用 runtime.Stack（建议预分配 64KB 缓冲）捕获 panic 发生点
// 的调用栈。库本身零日志能力，日志与栈上报均由用户侧在钩子内自行完成。
//
// Output 确定性说明：slog.TextHandler 默认在每行输出时间戳字段，会破坏
// Example Output 的逐字节一致性，这里用 HandlerOptions.ReplaceAttr 去除
// 时间戳属性；栈内容随平台与版本变化，禁止进入 Output——只打印 n > 0
// 这样的确定性布尔值。
func ExampleHooks_OnCatch() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey && len(groups) == 0 {
				return slog.Attr{} // 去除时间戳字段，保证 Output 确定性
			}
			return a
		},
	}))

	var stackCaptured bool
	err := New().
		ApplyOptions(WithHooks(Hooks{
			OnCatch: func(err error) {
				buf := make([]byte, 64*1024)
				n := runtime.Stack(buf, false)
				stackCaptured = n > 0
				logger.Error("panic recovered", "err", err, "stack_captured", stackCaptured)
			},
		})).
		Try(func() error {
			panic("boom")
		}).
		Do()

	fmt.Println("returned:", err)
	fmt.Println("stack captured:", stackCaptured)
	// Output:
	// level=ERROR msg="panic recovered" err=boom stack_captured=true
	// returned: boom
	// stack captured: true
}

// ExampleTryWithResult 演示泛型 API：带返回值的函数照常执行并透传结果，
// panic 被捕获转换为 error（此时返回值为类型零值）。
func ExampleTryWithResult() {
	result, err := TryWithResult(func() (int, error) {
		return 42, nil
	})
	fmt.Println("result:", result, "err:", err)

	result, err = TryWithResult(func() (int, error) {
		panic("unexpected")
	})
	fmt.Println("result:", result, "err:", err)
	// Output:
	// result: 42 err: <nil>
	// result: 0 err: unexpected
}
