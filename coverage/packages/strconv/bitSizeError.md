# Independent review of `strconv.bitSizeError`

**Verdict: FAITHFUL**

The theorem preserves both fields and specifies a message with the invalid-bit-size prefix and signed Itoa bytes. The native control checks size 65, independent input storage and exact message bytes. Replacing the invalid-bit-size prefix with the invalid-base prefix fails the theorem. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/strconv/number.go#L284-L286) · [Lean model](../../../lean/GoLean/Strconv/NumberErrors.lean)

The shared comparison ran 60,720 cases on Go 1.27.0 on darwin/arm64. It included 720 boundary cases and 20,000 each from seeds 17, 2718, and 65537. Lean models the message and clone contents. Go checks object identity, nonempty string storage and signed numbers at the host width. [Comparison](../../../difftest/strconv/number-errors/check.go) · [Reviewer control](../../../difftest/strconv/number-errors/review/main.go)

```sh
make diff TARGET=strconv PACKAGE=strconv SYMBOL=bitSizeError
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/strconv/number-errors/review
```

Evidence SHA-256: `38a22b37dde70e51a980b4da02ab1c19a802c350164136b84b191d8653b9faf0`
