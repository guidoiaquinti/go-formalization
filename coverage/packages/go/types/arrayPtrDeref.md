# Independent review of `go/types.arrayPtrDeref`

**Verdict: FAITHFUL**

The pinned helper removes aliases before its pointer test. For a pointer, it inspects the base's underlying type and returns its exact array descriptor when present. Every other case returns the original input descriptor. The three Lean equations cover all projected cases and preserve the choice of descriptor identity. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/go/types/builtins.go#L1151-L1158) · [Lean model](../../../../lean/GoLean/Go/Types/ArrayPtrDeref.lean)

The differential check passed all 440 profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The independent Go control checked five exact identity cases, including alias layers around a pointer to a named array, an aliased defined pointer, a pointer to a slice, and a double pointer. The Lean control rejected a mutant that retained the input on successful dereference and one that discarded the input after a pointer failed the array test. They produced identities 31 and 0 where the control expected 7 and 29. The corresponding kernel equations rejected both mutations as well. The restored model passed all five control cases. [Go comparison](../../../../difftest/go/types/array-ptr-deref/check.go) · [Reviewer control](../../../../difftest/go/types/array-ptr-deref/review/main.go)

Alias and underlying-type resolution are supplied as projections in Lean. Malformed and nil descriptors are outside this review.

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=arrayPtrDeref
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/array-ptr-deref/review
```

Evidence SHA-256: `286d722b1c02e59d21be55f7a28ffea9ee62d0ad685a558ec5e68fe7c936436f`
