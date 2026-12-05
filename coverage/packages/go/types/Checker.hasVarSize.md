# Independent review of `go/types.Checker.hasVarSize`

**Verdict: FAITHFUL**

The pinned checker strips aliases, visits array elements, and treats type parameters as variable-size. Fixed-size pointer and slice shapes do not inspect their referenced types. The struct scan stops at its first variable-size field. A warm named cache hit returns immediately, while a cold named lookup traverses its RHS and preserves resulting cache writes. The exact package path `simd` and object name `_simd` force a positive result only after that traversal. [Go 1.27.0 source](https://github.com/golang/go/blob/go1.27.0/src/go/types/builtins.go#L1017-L1075)

The Lean theorems characterize scalar projection, aliases and arrays, field short-circuiting, cache hits, and cache writes after ordinary and SIMD RHS traversal. The latter preserves every other post-RHS cache entry. The SIMD condition is an input token, with its Go path/name correspondence checked natively. Cycle diagnostics, concurrent resolution and arbitrary loaders are outside scope. [Model](../../../../lean/GoLean/Go/Types/CheckerHasVarSize.lean)

On Darwin arm64, Go 1.27.0 and Lean 4.35.0 passed 2,880 deterministic two-query traces in `make diff TARGET=go/types PACKAGE=go/types SYMBOL=Checker.hasVarSize`. The independent native control passed 16 queries covering untouched later fields, fixed shapes with variable referenced types, cache hits including a deliberately seeded projected cache, and the SIMD override with both short-circuit and complete RHS walks. It distinguishes incorrect conditions based on package name, path alone, or object name alone. All calls check that the object path is balanced. Run `GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/checker-has-var-size/review`. [Reviewer control](../../../../difftest/go/types/checker-has-var-size/review/main.go)

Four separate Lean mutations failed kernel checking. Visiting later fields after a true field, re-evaluating the RHS on a cache hit, forcing SIMD before visiting the RHS, and omitting the SIMD override each violate one of the registered state or result laws.

Evidence SHA-256: `f75362bb1c6ce05fa659e5135ebd87c87c284cd4bb7e24a650fd169a5316a4ab`
