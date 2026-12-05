# Independent review of `go/types._NewTypeNameLazy`

**Verdict: FAITHFUL**

The equations establish the object metadata, reciprocal descriptor identities, retained loader identity, empty projected initial named state, and zero loader invocations on construction. The native check compares the embedded object and confirms that independently constructed objects and named types are distinct. [Pinned constructor](https://github.com/golang/go/blob/go1.27.0/src/go/types/object.go#L250-L264) · [Lean model](../../../../lean/GoLean/Go/Types/NewTypeNameLazy.lean)

The differential check passed all 108 profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The reviewer control creates two descriptors with identical name metadata and different loaders, then forces them in reverse order. Both retain their own loader and leave the other descriptor untouched on first use. Eager invocation and dropping the loader contradict both constructions and separately break the deferred-state theorem. [Comparison](../../../../difftest/go/types/new-type-name-lazy/check.go) · [Reviewer control](../../../../difftest/go/types/new-type-name-lazy/review/main.go)

The claim covers constructor behavior. The full unpack protocol, concurrent access, and loader panics are outside scope.

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=_NewTypeNameLazy
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/new-type-name-lazy/review
```

Evidence SHA-256: `71cbc89c09aea461b39133c29ef8df38aef47ec21f25dee9ff41763571f66903`
