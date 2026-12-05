# Independent review of `go/types.TypeName.String`

**Verdict: FAITHFUL**

The equations distinguish absent and basic types, assert exact qualification by the package scope's occupant, and characterize the declaration suffix for projected underlying type, constraint and alias text. The Universe-any flag specializes only the body. The Go comparison uses the exact method and independent expected strings for both checked-style descriptors and predeclared names. [Pinned formatter](https://github.com/golang/go/blob/go1.27.0/src/go/types/object.go#L520-L621) · [Lean model](../../../../lean/GoLean/Go/Types/TypeNameString.lean)

The differential check passed all 359 profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. Five reviewer cases include a checked generic declaration, its type parameter, an instantiated alias, an ordinary local alias named `any`, and the predeclared `any`. Omitting qualification contradicted two cases. Removing and broadening the predeclared special case contradicted one case each. All three mutations failed the corresponding Lean formatting equations. [Comparison](../../../../difftest/go/types/type-name-string/check.go) · [Reviewer control](../../../../difftest/go/types/type-name-string/review/main.go)

The statement projects delegated nested text and valid scope lookup. General type rendering, malformed Universe metadata, and the precise panic payload are outside scope.

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=TypeName.String
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/type-name-string/review
```

Evidence SHA-256: `0558766791ba927a65b6ec7b0539619333ffdbed779d998c667e805ecf8c25e1`
