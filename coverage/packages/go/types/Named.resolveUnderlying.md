# Independent review of `go/types.Named.resolveUnderlying`

**Verdict: FAITHFUL**

The pinned method follows alias and named RHS links until it reaches a cached underlying type or terminal type, then publishes that type to the uncached path. The model projects the alias-transparent path and proves the full result for cold chains and chains with a first cached value. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/go/types/named.go#L638-L692) · [Lean model](../../../../lean/GoLean/Go/Types/NamedResolveUnderlying.lean)

On pinned Go 1.27.0 and Lean 4.35.0, Darwin/arm64, the exact selector passed 660 deterministic two-call traces. They cover lengths one through eight, five terminal identities, three alias layouts, and each prewarming boundary. Three independent controls use alias-linked paths and seed a cached head or middle node with an identity different from the terminal to distinguish cache precedence directly. The original state of the suffix and the checker pointer are preserved across the two calls. Lean rejects ignoring the cached value or leaving a cold path slot unset. Cycles, lazy loaders, nil RHS values, and concurrent publication are outside scope. [Comparison](../../../../difftest/go/types/named-resolve-underlying/check.go) · [Reviewer control](../../../../difftest/go/types/named-resolve-underlying/review/main.go)

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=Named.resolveUnderlying
```

Evidence SHA-256: `cd62173e1cbd8daf33c0498305173bc8a92149f94196e1b67c217fb8c42e3925`
