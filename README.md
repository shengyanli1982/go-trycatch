<p align="center">
  <img src="assets/logo.png" alt="go-trycatch logo" width="350px">
</p>

<h1 align="center">go-trycatch</h1>

<p align="center"><strong>Try-catch-finally for Go, done right.</strong></p>

<p align="center">
  <a href="https://goreportcard.com/report/github.com/shengyanli1982/go-trycatch"><img alt="Go Report Card" src="https://goreportcard.com/badge/github.com/shengyanli1982/go-trycatch"></a>
  <a href="https://github.com/shengyanli1982/go-trycatch/actions/workflows/test.yaml"><img alt="Build Status" src="https://github.com/shengyanli1982/go-trycatch/actions/workflows/test.yaml/badge.svg"></a>
  <a href="https://pkg.go.dev/github.com/shengyanli1982/go-trycatch"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/shengyanli1982/go-trycatch.svg"></a>
  <a href="https://deepwiki.com/shengyanli1982/go-trycatch"><img alt="Ask DeepWiki" src="https://deepwiki.com/badge.svg"></a>
</p>

go-trycatch adds the familiar try-catch-finally pattern to Go. Panics are recovered and converted to errors, `finally` always runs, and `Do()` returns a proper Go error. No exceptions hierarchy, no surprises, zero dependencies.

## Install

```bash
go get github.com/shengyanli1982/go-trycatch
```

## Quick Start

```go
package main

import (
	"errors"
	"fmt"

	gtc "github.com/shengyanli1982/go-trycatch"
)

func main() {
	err := gtc.New().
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
}
// caught: something went wrong
// cleanup
// returned: something went wrong
```

## Features

| Feature             | Description                                                        |
| ------------------- | ------------------------------------------------------------------ |
| Chainable API       | `Try`, `Catch`, `Finally` compose fluently                         |
| Panic recovery      | Panics in try/catch are captured and converted to `error`          |
| `finally` guarantee | Always executes — even when `catch` or a hook panics               |
| Generic return      | `TryWithResult[T]` and `TryCatchR[T]` for typed results            |
| Context-aware       | `TryCtx` + `WithContext(ctx)` for cancellation and timeouts        |
| Hooks               | `OnTryStart`, `OnTryEnd`, `OnCatch`, `OnFinally` for observability |
| Object pooling      | `Reset()` + `sync.Pool` for zero-allocation reuse                  |
| Zero dependencies   | Standard library only                                              |

## Core API

```go
// Constructor
func New() *TryCatchBlock
func NewWithOptions(opts ...Option) *TryCatchBlock

// Chainable methods
func (tc *TryCatchBlock) Try(fn func() error) *TryCatchBlock
func (tc *TryCatchBlock) TryCtx(fn func(context.Context) error) *TryCatchBlock
func (tc *TryCatchBlock) Catch(fn func(error)) *TryCatchBlock
func (tc *TryCatchBlock) Finally(fn func()) *TryCatchBlock
func (tc *TryCatchBlock) ApplyOptions(opts ...Option) *TryCatchBlock
func (tc *TryCatchBlock) Reset()

// Execute
func (tc *TryCatchBlock) Do() error
```

If both `Try` and `TryCtx` are set, `Try` takes precedence and `tryCtx` is ignored.

### Options

| Option             | Description                                                                                                             |
| ------------------ | ----------------------------------------------------------------------------------------------------------------------- |
| `WithContext(ctx)` | Adds cancellation/timeout support                                                                                       |
| `WithHooks(hooks)` | Registers observability callbacks                                                                                       |
| `WithName(name)`   | Names the block. The library never consumes it — capture the name in your own closures; `Name()` is for self-inspection |

```go
type Hooks struct {
    OnTryStart func()
    OnTryEnd   func(error)
    OnCatch    func(error)
    OnFinally  func()
}
```

## Generic Functions

For operations that return a typed value, use the generic helpers instead of `Do()`:

```go
// Panic-only recovery
result, err := gtc.TryWithResult(func() (int, error) {
    return 42, nil
})

// With finally cleanup
result, err := gtc.TryWithResultAndFinally(
    func() (string, error) { return "hello", nil },
    func() { fmt.Println("cleanup") },
)

// Full try-catch-finally with typed result
result, err := gtc.TryCatchR(
    func() (int, error) { return computeResult() },
    func(err error) { log.Printf("error: %v", err) },
    func() { fmt.Println("always runs") },
)
```

## Usage Patterns

### Panic Recovery

```go
gtc.New().
    Try(func() error {
        panic("unexpected error")
    }).
    Catch(func(err error) {
        fmt.Printf("caught panic: %v\n", err) // caught panic: unexpected error
    }).
    Do()
```

### Context Cancellation

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

err := gtc.New().
    ApplyOptions(gtc.WithContext(ctx)).
    TryCtx(func(ctx context.Context) error {
        // ctx is passed directly into your function
        return doSomething(ctx)
    }).
    Finally(func() { /* always runs */ }).
    Do()
// If ctx is cancelled before execution, returns context.Canceled
```

### Observability with Hooks

```go
gtc.New().
    ApplyOptions(gtc.WithHooks(gtc.Hooks{
        OnTryStart: func()                  { log.Println("try start") },
        OnTryEnd:   func(err error)         { log.Printf("try end: %v", err) },
        OnCatch:    func(err error)         { log.Printf("caught: %v", err) },
        OnFinally:  func()                  { log.Println("finally") },
    })).
    Try(func() error { return riskyOp() }).
    Do()
```

The library itself logs nothing and captures no stack — hooks are the extension point. `OnCatch` runs
while the panic is still unwinding inside `Do()`'s deferred handler, so the goroutine stack at that
moment still contains the panic origin. Capture it yourself when you need it:

```go
gtc.New().
    ApplyOptions(gtc.WithHooks(gtc.Hooks{
        OnCatch: func(err error) {
            buf := make([]byte, 64*1024)   // pre-allocated 64KB buffer
            n := runtime.Stack(buf, false) // false = current goroutine only
            log.Printf("caught: %v\nstack:\n%s", err, buf[:n])
        },
    })).
    Try(func() error { panic("boom") }).
    Do()
```

Capturing the stack from `OnCatch` is verified by tests on go1.21.13 and go1.26.11 × darwin/arm64;
cross-platform behavior is continuously validated by the CI matrix.

Stack capture stays on the caller's side because it costs far more than the recover itself. Relative
cost of each method on top of a native `panic` + `recover` (single machine, darwin/arm64,
same-process microbenchmark, `-count=5` medians — these are ratios, not comparable with the
i5-12400F numbers in the Performance table below):

| Capture method                              | ns/op | vs none | allocs/op |   B/op |
| ------------------------------------------- | ----: | ------: | --------: | -----: |
| none (native `panic` + `recover`)           |   172 |    1.0x |         1 |     16 |
| `runtime.Callers` (64 frames)               |   724 |    4.2x |         1 |     16 |
| `runtime.Stack` (64KB pre-allocated buffer) |  3425 |     20x |         1 |     16 |
| `debug.Stack()`                             |  7508 | **43x** |     3 (+2) | +3088 |

> ⚠️ `debug.Stack()` costs ~43x an uncaptured recover and adds 2 allocations (~3 KB) per panic —
> acceptable only where panics are truly exceptional. Prefer `runtime.Stack` with a pre-allocated
> buffer, or `runtime.Callers` (store the PCs, resolve them lazily) when capture sits on a hot path.
> In that microbenchmark the 64KB buffer stayed on the stack, which is why `runtime.Stack` adds no
> allocation while `debug.Stack()` adds two.

### Object Pooling (Zero-alloc Reuse)

```go
pool := sync.Pool{New: func() any { return gtc.New() }}

// In a goroutine:
tc := pool.Get().(*gtc.TryCatchBlock)
tc.Try(func() error { return process() }).Do()
tc.Reset()
pool.Put(tc)
```

`Reset()` clears all fields (try, catch, finally, context, hooks, name), making the instance safe to reuse. Benchmarks confirm **zero extra allocations** when using pool mode.

## Execution Flow

```text
Do()
  │
  ├─ no Try/TryCtx set ─────────► err = nil, jump to the shared tail
  ├─ ctx already cancelled ─────► err = ctx.Err(), jump to the shared tail
  │     · try, OnTryStart, OnTryEnd, OnCatch and catch are ALL skipped
  │     · OnFinally and finally still run (shared tail)
  │
  ├─ OnTryStart()          // a panic here is NOT isolated: it is converted to an
  │                        // error and routed to OnCatch/catch; try never runs
  ├─ try()                 // returns an error, or panics — the panic is recovered
  │                        // and converted to an error
  ├─ OnTryEnd(err)         // a panic here IS isolated: recorded, then re-thrown after
  │                        // finally. On the error path the original try error is
  │                        // preserved and still delivered to catch; on the success
  │                        // path catch is NOT called — a hook bug never masquerades
  │                        // as a try failure
  ├─ err != nil ─► OnCatch(err) ─► catch(err)
  │     · panic path: OnCatch always runs, catch runs when set
  │     · error path: both run only when a catch handler is set
  │     · a panic inside OnCatch is isolated; a panic inside catch takes priority
  │       over any hook panic
  │
  └─ shared tail — runs exactly once on every path above:
        OnFinally() ─► finally() ─► pending panic? ─► panic(original value)
        · an OnFinally panic is isolated and re-thrown after finally
        · when several hooks panic, only the first one in time propagates
        · finally is NOT isolated: its panic propagates with native defer semantics
          and masks any pending panic and the return value
```

**Key guarantee**: `finally` always executes exactly once — on success, on a returned error, on a
panic and on an already-cancelled context — and when a panic is waiting to be re-thrown, `finally`
runs first:

- **`finally` is always reached.** `Finally` and `Hooks.OnFinally` each run exactly once per `Do()`.
  If a panic is pending, `finally` runs first and the panic is re-thrown afterwards.
- **Hook panics are isolated.** A panic inside `OnTryEnd`, `OnCatch` or `OnFinally` does not abort
  `Do()`: `catch` and `finally` still run, and after `finally` the hook's *original* panic value is
  re-thrown (so `Do()` ends in a panic rather than returning an error). When several hooks panic, only
  the first one in time propagates and the rest are suppressed. `OnTryStart` is the exception: its
  panic is not isolated but converted to an error and routed to `OnCatch`/`catch` (try has not run yet).
- **Re-throw priority.** If `catch` and a hook panic together, `catch`'s panic wins and is re-thrown —
  the error-handling promise outranks observability callbacks.
- **`finally` masks natively.** Your own `finally` is *not* isolated: a panic inside it propagates with
  Go's native `defer` semantics and masks every pending panic and the return value — identical to a
  hand-written `defer finally()`.

## Performance

Benchmark results on 12th Gen Intel i5-12400F:

| Path                                | ns/op | allocs/op |
| ----------------------------------- | ----: | --------: |
| `Do()` no error (hot path)          |    ~8 |         0 |
| `Do()` error + catch                |   ~28 |         1 |
| `Do()` error + catch + finally      |   ~29 |         1 |
| `Do()` panic                        |  ~113 |         1 |
| `TryWithResult` no error            |    ~4 |         0 |
| `TryCatchR` error + catch + finally |   ~10 |         0 |
| `Pool` reuse (Get + Reset + Put)    |   ~17 |         0 |

The hot (no-error) path allocates nothing. `Pool` mode is recommended for high-throughput scenarios — it eliminates all per-call allocations.

**Reproducing these numbers.** The table above was measured on the reference machine (12th Gen Intel
i5-12400F) with:

```bash
go test -run='^$' -bench='BenchmarkDo_|BenchmarkTryWithResult|BenchmarkTryCatchR|BenchmarkPoolReuse|BenchmarkNew' -benchmem -count=10
```

taking the median of the 10 runs (`benchstat` or equivalent). `ns/op` is only comparable on the same
machine — do not compare your own `ns/op` against these absolute values. `allocs/op` is the
deterministic, machine-independent indicator.

**Why there is no `B/op` column.** Bytes-per-op were measured on the reference machine only and are no
more portable than `ns/op`; publishing them here would invite cross-machine comparisons that mean
nothing. The command above reports `B/op` for your own hardware via `-benchmem`.

**Regression gate.** Changes to the library are validated with a same-machine A/B — baseline commit vs.
candidate commit, same `GOTOOLCHAIN`, `-count=10`, medians — requiring `allocs/op` to stay
integer-equal on the gated paths, `B/op` not to increase, and `ns/op` not to regress by more than 5%.
The v0.2.0 hook-panic isolation passed this gate: the guards it adds execute only when hooks are
configured, so every path in the table above allocates exactly as before, and even on the all-hooks
path they add a small fixed cost with zero extra allocations.

## Examples

- [Chain call](./examples/chain_call)
- [Concurrent with pool](./examples/concurrent_with_pool)

## Limitations

- Not a replacement for `if err != nil` — a complement for cases where you need catch-finally semantics.
- Error types are not matched by the library. Use `errors.Is` / `errors.As` inside your `Catch` handler.
- **Panic values that are neither `error` nor `string` lose their type.** They are converted with
  `fmt.Sprintf("%v", v)`, so `Catch` receives an error whose `Error()` is that text and `errors.As`
  cannot recover the original value. Workaround: panic with an `error`, or wrap the value into one
  before throwing it — `panic(fmt.Errorf("worker %d: %w", id, err))`. Typed catch / original-value
  preservation was evaluated and deliberately rejected: the libraries in this category that keep the
  original value give up other guarantees to do it — `traigo`'s variadic `finally ...func()` silently
  runs only the first function and drops the rest, and `go_throwable` leaves `Catch`/`Finally`
  unprotected, so a panic inside your own handler escapes and skips the cleanup. This library keeps
  the plain `error` contract plus a tested `finally`-exactly-once guarantee instead, and the
  conversion text above is locked by tests as a compatibility baseline.
- Not goroutine-safe by design. One `TryCatchBlock` per goroutine (use `sync.Pool` for sharing).

## License

[MIT](./LICENSE)
