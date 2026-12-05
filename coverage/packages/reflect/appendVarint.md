# Independent review of `reflect.appendVarint`

**Verdict: FAITHFUL**

The Lean equations fix the terminal byte and the first marked byte plus the encoding of the quotient for every multibyte word. The payload, original-backing update, and reuse equations describe the observable buffer behavior, including the partial writes before an allocation. The Go comparison uses the exact private entry point and checks the payload against `encoding/binary.PutUvarint`. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L2796-L2802) · [Lean model](../../../lean/GoLean/Reflect/AppendVarint.lean)

The differential check passed all 60,272 profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. Five reviewer cases append a literal three-byte encoding with a nonzero slice offset and capacities limited using three-index slicing. Preallocating whenever the full payload does not fit would lose the partial original writes in two cases and broke the backing theorem in the shared append model. Omitting the continuation bit contradicted the literal expected bytes and broke the registered continuation theorem. [Comparison](../../../difftest/reflect/append-varint/check.go) · [Reviewer control](../../../difftest/reflect/append-varint/review/main.go)

New allocation addresses and growth capacity beyond the original array are outside scope.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=appendVarint
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/append-varint/review
```

Evidence SHA-256: `3931de3ce3cd35a4e8e4e212e4dbfadcd4a4238bc61f0bb2a73b02279171e988`
