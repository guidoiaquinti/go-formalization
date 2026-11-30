# Independent review of `go/types.Func.FullName`

**Verdict: FAITHFUL**

The fixed controls verify default receiver package qualification and panic for a non-signature function type. The same-package replay also checks the empty buffer, default qualifier, and names with no function type.

Pinned Go 1.27.0 and compiled Lean agreed on 1,053 exhaustive fixture rows on darwin/arm64. Ten literal controls passed and rejected ten altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/function-name/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/function-name/review`.

Evidence SHA-256: `15fff69540590fdf36761625f5a3d9645aa0ba51ad7592e994e1a39a941cb691`
