# Independent review of `io.WriteString`

**Verdict: FAITHFUL**

The pinned Go 1.27.0 function at [io.go:314–319](https://github.com/golang/go/blob/go1.27.0/src/io/io.go#L314-L319) selects the string callback when available and sends the exact bytes to the writer otherwise. The two public equations constrain both dispatch branches, the complete byte payload and the arbitrary callback result. The independent native control verifies a single call, exact raw bytes including NUL and invalid UTF-8, and preservation of a partial count and the original error on both paths.

The exact comparison passed 50,416 cases on darwin/arm64, with PCG seed pairs (17, 0), (103, 0) and (2027, 0). Both reviewer rows passed. Making the StringWriter branch take the fallback failed `writeString_prefersString`; on the altered implementation without its rejected proofs, control row 2 produced `bytes 1 1` instead of `string 1 1`.

[Model](../../../lean/GoLean/IO/WriteString.lean) · [Comparison](../../../difftest/io/write-string/check.go) · [Independent control](../../../difftest/io/write-string/review/main.go)

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison passed 50,416 routing and byte profiles. The registered independent control also passed. The verdict applies to the bounded claim in the record.

[Model](../../../lean/GoLean/IO/WriteString.lean) · [Comparison](../../../difftest/io/write-string/check.go)

Evidence SHA-256: `488b0aa9718d769d8582146e72d8d0b0ecba515777bc593bf61abb7a49d3c567`
