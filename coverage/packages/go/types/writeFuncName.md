# Independent review of `go/types.writeFuncName`

**Verdict: FAITHFUL**

Literal controls preserve the incoming bytes, distinguish a missing signature from a signature with no receiver, and test empty qualifier text, a raw interface marker, alias identity, and exact Unicode receiver rendering. The native callback checks whether the package is the receiver package or the function package, and the wrong-type fixture checks the prefix survives the panic.

Pinned Go 1.27.0 and compiled Lean agreed on 1,053 exhaustive fixture rows on darwin/arm64. Ten literal controls passed and rejected ten altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/function-name/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/function-name/review`.

Evidence SHA-256: `fb9cb228b3dab324fcbf727d82456ff7fd894d47ef0504142866a5d6da791795`
