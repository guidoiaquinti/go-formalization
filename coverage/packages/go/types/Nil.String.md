# Independent review of `go/types.Nil.String`

**Verdict: FAITHFUL**

The pinned formatter reads the object's type before dispatch, so a typed nil receiver panics. The `*Nil` branch then returns the literal `nil` before using the object's metadata. The model captures both outcomes. The exact panic payload is outside scope.

The scoped Go 1.27.0 darwin/arm64 comparison passed all 20 deterministic profiles. The independent control passed on the predeclared object, an in-scope detached object named `alias`, a zero object, and a typed nil receiver. Returning the stored name disagreed on two receivers. Returning normally for the typed nil receiver violated the observed runtime panic. The corresponding Lean edits failed the present and missing receiver proofs, respectively.

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=Nil.String
```

[Model](../../../../lean/GoLean/Go/Types/NilString.lean) · [Comparison](../../../../difftest/go/types/nil-string/check.go) · [Reviewer control](../../../../difftest/go/types/nil-string/review/main.go)

Evidence SHA-256: `87c7cbe0f7f6348a355a27e76390243b36101e72904dbd22cd8ae082749e008d`
