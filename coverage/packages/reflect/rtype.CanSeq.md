# Independent review of `reflect.rtype.CanSeq`

**Verdict: FAITHFUL**

Evidence SHA-256: `96c0ab530672b0e9ef7eb7e3b374282c8edb5cca4561ac96382ab8cebd3effbf`

The pinned method accepts the integer, array, channel, map, slice
and string kinds. It delegates functions to the one-argument callback
predicate, accepts pointers whose element kind is array, and rejects
the remaining kinds. The model's five theorems characterize these
branches, including every channel direction. The public method calls
the pinned implementation for the tested descriptors.
[Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L904-L914) · [Lean model](../../../lean/GoLean/Reflect/TypeCanSeq.lean)

The exact comparison passed 133 deterministic Go 1.27.0 darwin/arm64
descriptors across builtin and named types, pointer element kinds,
and eligible and rejected function signatures. The Go-only replay
also passed the recorded send-only case. The type reports true, and
the iterator subsequently panics before yielding. This review covers
the capability predicate. Runtime iteration and UnsafePointer
fixtures remain outside scope.
[Comparison](../../../difftest/reflect/type-can-seq/check.go) · [Existing finding](../../../FINDINGS.md#reflect-typecanseq-returns-true-for-a-send-only-channel)

The shared reviewer control tests thirteen literal descriptor pairs.
CanSeq had zero native mismatches. Rejecting send-only channels caused
one mismatch, swapping the function arity caused two, accepting
every pointer caused two, and accepting named bool callback results
caused one.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.CanSeq
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/type-can-seq/control
```

[Runnable reviewer control](../../../difftest/reflect/type-can-seq/control/main.go)
