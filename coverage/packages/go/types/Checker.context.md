# Independent review of `go/types.Checker.context`

**Verdict: FAITHFUL**

The pinned method allocates and stores a context only when the current pointer is nil, then returns that exact pointer. The Lean equations cover nil receivers, allocation, and reuse without consuming a fresh identity. Both omitting installation and allocating on every call failed the kernel check. The allocation supply models identity rather than the concrete fields behind the pointer. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/go/types/named.go#L709-L714) · [Lean model](../../../../lean/GoLean/Go/Types/CheckerContext.lean)

The Go 1.27.0 darwin/arm64 exact comparison passed 776 deterministic profiles, covering all ordered call schedules through length four across two checkers in five initial states each, plus a typed nil receiver. The independent native control checks separate initialized maps, retained mutations, reuse of a shared pointer, and a supplied zero context. It distinguishes both mutations. Five fixed Lean rows also passed, including freshness across checkers, supplied sharing, and nil-receiver panic. [Comparison](../../../../difftest/go/types/checker-context/check.go) · [Reviewer control](../../../../difftest/go/types/checker-context/review/main.go)

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=Checker.context
```

Evidence SHA-256: `74cd53d00cfcd1069279fef28a682ab9dc0e1cf4754a9de32b31e1b57d70adbb`
