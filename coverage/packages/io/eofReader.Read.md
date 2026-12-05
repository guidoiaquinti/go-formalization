# Independent review of `io.eofReader.Read`

**Verdict: FAITHFUL**

The proof returns zero and the EOF tag with the exact supplied buffer. Three repeated calls each with nil, zero-length nonnil, and nonempty subslices returned the exact EOF sentinel and left the entire backing array unchanged. Changing the returned count from zero to one fails the theorem. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/io/multi.go#L7-L11) · [Lean model](../../../lean/GoLean/IO/MultiReader.lean)

The comparison ran against Go 1.27.0 on darwin/arm64. Four deterministic destination buffer cases, with no seeds. [Comparison](../../../difftest/io/multi-reader/check.go) · [Reviewer control](../../../difftest/io/wrapper-review/main.go)

```sh
make diff TARGET=io PACKAGE=io SYMBOL=eofReader.Read
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/io/wrapper-review
```

Evidence SHA-256: `77822ef12fccd7fda6306417ff730eecb8924bc3a50aa5db9c5b26964be825a2`
