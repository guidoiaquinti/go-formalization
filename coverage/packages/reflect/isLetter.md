# Independent review of `reflect.isLetter`

**Verdict: FAITHFUL**

Evidence SHA-256: `2b9daeb832b84444754e8deb2f65a3ae6241b7b9c5f3205312fba1cfb6c50540`

The pinned source accepts ASCII letters and underscore. For other positive runes it uses the pinned Unicode Letter class. The model establishes the ASCII branch, Unicode delegation, negative-input result and ASCII boundary values. The native oracle checks the exact helper against the Unicode Letter table independently. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L2181-L2183) · [Lean model](../../../lean/GoLean/Reflect/IsLetter.lean) · [Comparison](../../../difftest/reflect/is-letter/check.go)

The exact check passed 1,174,121 inputs on Go 1.27.0 Darwin arm64, including every Unicode code point and signed-rune samples from PCG pairs (17, 512), (103, 512), and (2027, 512). The independent Go control checks 13 literal outcomes, including non-ASCII letters in both planes, number categories, a combining mark, a surrogate, and signed out-of-range values. ASCII-only and accepting all numbers each fail three cases. Other Unicode versions are outside scope. [Control](../../../difftest/reflect/is-letter/review/main.go)

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=isLetter
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/reflect/is-letter/review
```
