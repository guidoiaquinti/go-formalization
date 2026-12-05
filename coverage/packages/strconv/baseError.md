# Independent review of `strconv.baseError`

**Verdict: FAITHFUL**

The theorem preserves both fields and specifies a message with the invalid-base prefix and signed Itoa bytes. The native control checks a negative base, independent input storage and exact message bytes. Replacing the invalid-base prefix with the invalid-bit-size prefix fails the theorem. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/strconv/number.go#L280-L282) · [Lean model](../../../lean/GoLean/Strconv/NumberErrors.lean)

The shared comparison ran 60,720 cases on Go 1.27.0 on darwin/arm64. It included 720 boundary cases and 20,000 each from seeds 17, 2718, and 65537. Lean models the message and clone contents. Go checks object identity, nonempty string storage and signed numbers at the host width. [Comparison](../../../difftest/strconv/number-errors/check.go) · [Reviewer control](../../../difftest/strconv/number-errors/review/main.go)

```sh
make diff TARGET=strconv PACKAGE=strconv SYMBOL=baseError
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/strconv/number-errors/review
```

Evidence SHA-256: `a9d57e524fe7141fa3a91900ea269243ef5071504e8afe437a7923a409942b02`
