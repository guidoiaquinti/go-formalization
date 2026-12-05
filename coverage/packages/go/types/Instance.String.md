# Independent review of `go/types.Instance.String`

**Verdict: FAITHFUL**

The pinned value receiver formats the type-argument list and the instantiated type using consecutive `%s` verbs. A present list writes brackets and comma-space in stored order. A nil list pointer and the tested typed nil types produce `<nil>` through the formatter's recovery for nil pointer receivers. A nil type interface emits the bad-verb diagnostic `%!s(<nil>)`. [Instance method](https://github.com/golang/go/blob/go1.27.0/src/go/types/api.go#L448-L450) · [TypeList formatting](https://github.com/golang/go/blob/go1.27.0/src/go/types/typelists.go#L73-L84) · [fmt nil pointer recovery](https://github.com/golang/go/blob/go1.27.0/src/fmt/print.go#L580-L587)

The `orderedArguments` theorem specifies the entire concatenation for arbitrary supplied argument spellings and instantiated type spelling. The other three theorems constrain nil-list and nil-type outcomes. The two nil-type equations use the shared list projection for the prefix, whose non-nil behavior is constrained by `typeList_project` and whose nil behavior is checked by reduction and cross-product fixtures. Custom type implementations, malformed list elements, and delegated type writer internals are outside scope. [Model and proofs](../../../../lean/GoLean/Go/Types/InstanceString.lean)

On Darwin arm64 with Go 1.27.0 and Lean 4.35.0, `make diff TARGET=go/types PACKAGE=go/types SYMBOL=Instance.String` passed 219 deterministic profiles. The independent public control passed six literal outcomes against native Go and the compiled Lean executable. It uses a genuine two-argument Unicode-named compiler instance, its original argument list with nil and typed-nil type displays, and three nil-list cases. Run `GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/instance-string/review` after building the exact target. [Reviewer control](../../../../difftest/go/types/instance-string/review/main.go)

Four separate Lean mutations failed kernel checking. Reversing argument order and inserting a space between the displays failed `orderedArguments`. Rendering a nil list as `[]` failed `nilArgumentList`. Rendering a typed nil as a nil interface failed `typedNilType`. The control's literal two-argument display distinguishes either order or join mutation, and the nil cases distinguish the other two.

Evidence SHA-256: `522277d3c312b498542761fe8c70132c64afb6c4a07e857576f32ae51864c34a`
