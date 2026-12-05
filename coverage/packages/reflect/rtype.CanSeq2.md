# Independent review of `reflect.rtype.CanSeq2`

**Verdict: FAITHFUL**

Evidence SHA-256: `eb1d80fbe4e2d49e48baf76ed1b56a7a5e664270f7d3fdda1024912d3fe4b05c`

The pinned method accepts array, map, slice, and string kinds. It
delegates functions to the two-argument callback predicate, accepts
pointers whose element kind is array, and rejects the remaining
kinds. The model's five theorems cover each of these branches,
including rejection of all channel directions. The public method
calls the pinned implementation for the tested descriptors.
[Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L916-L926) · [Lean model](../../../lean/GoLean/Reflect/TypeCanSeq2.lean)

The exact comparison passed 130 deterministic Go 1.27.0 darwin/arm64
descriptors spanning numeric kinds, all channel directions, pointer
element kinds, named callbacks, arity, results and variadic
signatures. UnsafePointer fixtures, runtime iteration and ABI layout
remain outside scope. [Comparison](../../../difftest/reflect/type-can-seq2/check.go)

The shared reviewer control tests thirteen literal descriptor pairs.
CanSeq2 had zero native mismatches. Swapping the function arity caused
two mismatches, accepting every pointer caused two, accepting named
bool callback results caused one, and accepting uintptr caused one.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.CanSeq2
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/type-can-seq/control
```

[Runnable reviewer control](../../../difftest/reflect/type-can-seq/control/main.go)
