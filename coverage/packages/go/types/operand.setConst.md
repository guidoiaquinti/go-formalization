# Independent review of `go/types.operand.setConst`

**Verdict: FAITHFUL**

The pinned source first chooses the untyped kind from the token. If parsing fails, it invalidates the mode and type while retaining the old value. Successful parsing installs the canonical untyped type and the parsed value. An unsupported token panics before assignment. The Lean equations establish these transitions with the existing literal parser as their input. The exact native fixture separately checks that the expression and builtin ID are preserved.

The exact Go 1.27.0 darwin/arm64 comparison passed 60,480 profiles, with 480 boundary cases and 20,000 each from PCG seeds `(17,0)`, `(103,0)`, and `(2027,0)`. The independent native control uses the same operand for a malformed float, a Unicode character, and an unsupported token. Three corresponding Lean rows pin the retained text, canonical rune kind and exact code point, and panic. Clearing the previous value on failure or choosing untyped integer for a character fails the corresponding transition theorem.

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=operand.setConst
```

[Model](../../../../lean/GoLean/Go/Types/OperandSetConst.lean) · [Comparison](../../../../difftest/go/types/operand-set-const/check.go) · [Independent control](../../../../difftest/go/types/operand-set-const/review/main.go)

Evidence SHA-256: `d36721b24248d76e1edbc883825e86eb2adbca4e1fc7a2e674cb0373ad447973`
