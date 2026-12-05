# Independent review of `go/types.Func.String`

**Verdict: FAITHFUL**

The equations establish the default-qualifier formatting for absent signatures, receiverless functions, unnamed-interface methods, and ordinary rendered receivers. They preserve the entire projected signature in each applicable branch. A separate equation captures the nil receiver outcome. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/go/types/object.go#L549-L555) · [Name formatting](https://github.com/golang/go/blob/go1.27.0/src/go/types/object.go#L651-L677) · [Lean model](../../../../lean/GoLean/Go/Types/FuncString.lean)

The differential check passed all 190 profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. Three reviewer cases use an actual checked variadic method and generic free function, and a package-scoped object with no signature. Omitting the signature contradicted the two checked declarations and broke their formatting proofs. Qualifying the object with no signature contradicted the third control and broke the absent-signature theorem. [Comparison](../../../../difftest/go/types/func-string/check.go) · [Reviewer control](../../../../difftest/go/types/func-string/review/main.go)

The statement projects delegated receiver and signature texts. General type-writer grammar, malformed non-signature types, and the precise panic payload are outside scope.

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=Func.String
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/func-string/review
```

Evidence SHA-256: `adda4610ae7c7ad9a0a9188e51dab77629a70ff595accfb2a6a85064a4e40fe6`
