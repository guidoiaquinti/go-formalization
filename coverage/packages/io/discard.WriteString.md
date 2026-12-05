# Independent review of `io.discard.WriteString`

**Verdict: FAITHFUL**

The pinned [Go 1.27.0 method](https://github.com/golang/go/blob/go1.27.0/src/io/io.go#L651-L653) returns the string's byte length and nil error. The model theorem characterizes both results for every list. The native control calls the pinned concrete discard implementation through its StringWriter interface, checking the byte count for a string with NUL, malformed UTF-8 and a valid multibyte rune, and for an empty string.

The exact comparison passed 50,404 cases for this method on darwin/arm64, with PCG seed pairs (17, 0), (103, 0) and (2027, 0). Both reviewer rows passed. Adding one to the returned count failed `discardWriteString_result`. The altered implementation without the rejected proof returned five instead of four on the mixed-byte row and one instead of zero on the empty row.

[Model](../../../lean/GoLean/IO/Discard.lean) · [Comparison](../../../difftest/io/discard-stream/check.go) · [Independent control](../../../difftest/io/discard-stream/review/main.go)

## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison passed 50,404 cases per discard method. The registered independent control also passed. The verdict applies to the bounded claim in the record.

[Model](../../../lean/GoLean/IO/Discard.lean) · [Comparison](../../../difftest/io/discard-stream/check.go)

Evidence SHA-256: `bb73c85f31c8c9e2ec3f81ea97098e23b357ecf09c7bbebcd37d07d72b0a10fc`
