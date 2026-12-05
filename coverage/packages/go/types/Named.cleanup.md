# Independent review of `go/types.Named.cleanup`

**Verdict: FAITHFUL**

The method resolves the underlying type for ordinary declarations before detaching the checker. For an instance it only detaches. The kernel proofs characterize the detached state, preserved instance and ordinary caches, the projected loader result and its view of the checker, ordinary resolution, and the supported nil RHS. [Pinned cleanup](https://github.com/golang/go/blob/go1.27.0/src/go/types/named.go#L367-L374) · [Lean model](../../../../lean/GoLean/Go/Types/NamedCleanup.lean)

On pinned Go 1.27.0 and Lean 4.35.0, Darwin/arm64, the exact selector passed all 70 deterministic two-call traces across seven state modes, five terminal type fixtures, and both checker attachment states. Three independent controls cover a loader, a cold instance and a cached ordinary declaration. The native loader returns a delayed callback that checks that the underlying type is already published and the checker is still attached. Repeating cleanup runs neither callback again. Kernel checking rejects clearing attachment before the loader observation or resolving an instance eagerly. The model projects resolution and loader results; arbitrary delayed callback behavior and concurrent access are outside scope. [Comparison](../../../../difftest/go/types/named-cleanup/check.go) · [Reviewer control](../../../../difftest/go/types/named-cleanup/review/main.go)

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=Named.cleanup
```

Evidence SHA-256: `82474f2ad3979cc82970daf90f59b05bf93f6bab7c87930c70931d03895d8d73`
