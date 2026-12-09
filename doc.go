// Package gotrycatch 为 Go 提供熟悉的 try-catch-finally 错误处理模式。
//
// 本库把 panic 还原为 error：try 中的 panic 被 recover 并转换为 error，
// catch 处理该 error，finally 负责清理，Do() 最终返回标准的 Go error。
// 零第三方依赖，仅使用标准库。
//
// # 库定位：何时用，何时不该用
//
// 本库不是 if err != nil 的替代品。常规的错误传播路径请按 Go 惯用法直接
// 处理；本库的价值在于需要统一表达"panic 兜底 + 清理保证 + 错误收敛"的
// 场景，例如不可信插件的隔离执行、批量任务与请求处理的边界防御。
//
// 每次 Do() 存在 defer/recover 的固定开销，性能敏感的热路径请评估该成本
// 后再决定是否使用（基准数据见 README 的 Performance 表）。
//
// # 快速上手
//
// 示例统一使用 import 别名 gtc（即 `import gtc "github.com/shengyanli1982/go-trycatch"`，与 README 同款）：
//
//	err := gtc.New().
//	    Try(func() error {
//	        return errors.New("something went wrong")
//	    }).
//	    Catch(func(err error) {
//	        fmt.Println("caught:", err)
//	    }).
//	    Finally(func() {
//	        fmt.Println("cleanup")
//	    }).
//	    Do()
//	// err 为 try 返回的 error（或 panic 转换成的 error）；
//	// Catch 已处理该错误，Finally 已执行。
//
// # 核心不变量
//
// 以下不变量在全部执行路径上成立（由测试逐行锁定）：
//
//   - finally 必达：无论 try 成功、返回 error、发生 panic 还是 context
//     已取消，Finally 与 Hooks.OnFinally 在每次 Do() 中都恰好执行一次；
//     存在待重抛的 panic 时，finally 先执行、panic 后重抛。
//   - hook panic 隔离：OnTryEnd、OnCatch、OnFinally 内部的 panic 被库
//     隔离，Do() 的生命周期不中断——catch 与 finally 照常执行，finally
//     结束后以 hook panic 的原始值重抛（Do() 以 panic 结束而非返回
//     error）。多个 hook 相继 panic 时，仅时序第一个传播，其余被抑制。
//     OnTryStart 例外：其 panic 不被隔离，而是转换为 error 路由给
//     OnCatch 与 catch（此时 try 尚未执行）。
//   - 重抛优先级：catch 与 hook 同时 panic 时，catch 的 panic 胜出并
//     被重抛（错误处理承诺优先于观测回调）。
//   - finally 原生遮蔽：用户 finally 自身不被隔离，其中的 panic 按 Go
//     原生 defer 语义传播，遮蔽一切待重抛的 panic 与返回值——与手写
//     defer finally() 的行为一致。
//
// # 并发安全与对象池
//
// TryCatchBlock 非 goroutine-safe（by design）：实例状态（回调指针、
// hooks、名称、context）无同步保护，同一实例不可被多个 goroutine 并发
// 使用。并发场景的两种惯用法：
//
//   - 每个 goroutine 独立调用 New()（构造成本极低）；或
//   - 使用 sync.Pool 复用实例：Get 之后按需配置并 Do()，Put 归还之前
//     调用 Reset()。Reset 清空全部函数指针、hooks、名称与 context；
//     若闭包捕获了敏感数据，需由调用方确保不泄露（库不追踪闭包捕获
//     的对象）。
//
// # WithName 的用途
//
// WithName 为块赋予名称标识，但库的执行路径（Do() 与 Hooks 回调）不
// 消费该名称，Name() 仅供调用方自查。需要在回调中携带块身份（例如多个
// 块共享同一个 logger）时，请用闭包捕获名称：
//
//	name := "checkout"
//	gtc.NewWithOptions(gtc.WithName(name)).
//	    ApplyOptions(gtc.WithHooks(gtc.Hooks{
//	        OnCatch: func(err error) { log.Printf("[%s] caught: %v", name, err) },
//	    }))
package gotrycatch
