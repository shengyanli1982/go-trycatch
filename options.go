package gotrycatch

import (
	"context"
)

// Option 定义 TryCatchBlock 的配置选项
type Option func(*TryCatchBlock)

// WithContext 添加 context 支持，用于取消和超时控制
func WithContext(ctx context.Context) Option {
	return func(tc *TryCatchBlock) {
		tc.ctx = ctx
	}
}

// Hooks 定义用于监控 TryCatchBlock 执行的回调。
//
// hook 的 panic 语义（与包文档"核心不变量"一致）：
//   - OnTryEnd、OnCatch、OnFinally 内部的 panic 被库隔离：Do() 生命周期
//     不中断，catch 与 finally 照常执行，finally 结束后以 hook panic 的
//     原始值重抛；多个 hook 相继 panic 时，仅时序第一个传播，其余被抑制。
//   - catch 与 hook 同时 panic 时，catch 的 panic 胜出并被重抛。
//   - 用户 finally 自身不被隔离：其中的 panic 原生传播，遮蔽一切待重抛
//     的 panic 与返回值。
//
// OnTryStart 例外：其 panic 不被隔离，而是转换为 error 路由给 OnCatch 与
// catch（此时 try 尚未执行）。
type Hooks struct {
	OnTryStart func()      // 在 try 执行前调用
	OnTryEnd   func(error) // 在 try 执行后调用，传入错误结果
	OnCatch    func(error) // 在 catch 执行时调用。栈捕获指引：回调内可用 runtime.Stack（建议预分配 64KB 缓冲）或 debug.Stack() 捕获 panic 发生点的调用栈，用于日志上报；该能力已在 go1.21.13 与 go1.26.11 × darwin/arm64 经测试实证；CI 矩阵持续验证范围为 go1.21–go1.25 × linux/macos/windows
	OnFinally  func()      // 在 finally 执行时调用
}

// WithHooks 添加监控执行的钩子
func WithHooks(hooks Hooks) Option {
	return func(tc *TryCatchBlock) {
		tc.hooks = hooks
	}
}

// WithName 为 try-catch 块添加名称标识符。
//
// 块标识由调用方闭包捕获：库的执行路径（Do() 与 Hooks 回调）不消费该
// 名称，Name() 仅供调用方自查。需要在回调中携带块身份（例如多个块共享
// 同一个 logger）时，请用闭包捕获名称：
//
//	name := "checkout"
//	gtc.NewWithOptions(gtc.WithName(name)).
//	    ApplyOptions(gtc.WithHooks(gtc.Hooks{
//	        OnCatch: func(err error) { log.Printf("[%s] caught: %v", name, err) },
//	    }))
func WithName(name string) Option {
	return func(tc *TryCatchBlock) {
		tc.name = name
	}
}

// Context 返回与 TryCatchBlock 关联的 context
func (tc *TryCatchBlock) Context() context.Context {
	return tc.ctx
}

// Name 返回与 TryCatchBlock 关联的名称
func (tc *TryCatchBlock) Name() string {
	return tc.name
}

// Hooks 返回与 TryCatchBlock 关联的钩子
func (tc *TryCatchBlock) Hooks() Hooks {
	return tc.hooks
}

// ApplyOptions 将提供的选项应用到 TryCatchBlock
func (tc *TryCatchBlock) ApplyOptions(opts ...Option) *TryCatchBlock {
	for _, opt := range opts {
		opt(tc)
	}
	return tc
}

// NewWithOptions 创建一个 TryCatchBlock 实例并应用提供的选项
func NewWithOptions(opts ...Option) *TryCatchBlock {
	tc := &TryCatchBlock{}
	for _, opt := range opts {
		opt(tc)
	}
	return tc
}
