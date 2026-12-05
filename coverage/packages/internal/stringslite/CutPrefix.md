# Independent review of `internal/stringslite.CutPrefix`

**Verdict: FAITHFUL**

## Pinned-source revalidation

The source returns the original string and false on a miss, or drops exactly the matching prefix and returns true. The theorem characterizes success by byte concatenation. The native control verifies that removing 0xff from a leading 0xff preserves the trailing NUL.

`make diff TARGET=internal/stringslite` passed on Go 1.27.0, darwin/arm64. The shared comparison covered 337 boundary pairs and 60,000 raw-byte samples per declaration using PCG seeds `(17,0)`, `(103,0)`, and `(2027,0)`. The native reviewer control passed ten fixtures and a long-search miss, and each of the ten modeled mutant outputs differed from its expected result.

Evidence SHA-256: `4985521c25c59cef9275fbc51b430d0194583b0bc8fb9f21e30d67e39e1f9568`

Independent revalidation passed 60,337 raw-byte profiles per declaration and the shared native control on Go 1.27.0 darwin/arm64. The sampled profiles used PCG seeds 17, 103 and 2027 on stream 0.

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 comparison passed 60,337 raw-byte pairs per declaration. Ten reviewer fixtures and the long-search miss case passed.

Previous evidence digest `14ef1207b3ad91b0e86c2ea68a2ef3803d6de80d67d5f1f64f9e5b7a850a84a7`.


## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. The shared comparison agreed on 60,337 raw-byte pairs per declaration. The native reviewer control checked ten distinct mutations and a long search miss.

Previous evidence digest `1f48295a474846c02bdc3359bd4622605571982a9c8791d0096c2c856e13927f`.


The proof characterizes a successful cut by an exact byte decomposition and preserves the original on a miss. The native control removes the first raw byte of a two-byte string and rejects removing the opposite end. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/internal/stringslite/strings.go#L87-L92) · [Lean model](../../../../lean/GoLean/Strings/CutPrefix.lean)

The shared comparison covers 337 boundary rows and 60,000 raw-byte samples per declaration from PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. It compares the Lean result with a byte-level reference and directly calls the pinned standard library declaration in an overlay. The independent native control checks a targeted case and rejects the corresponding mutant output. [Comparison](../../../../difftest/internal/stringslite/hasprefix/check.go) · [Reviewer control](../../../../difftest/internal/stringslite/hasprefix/review/main.go)

```sh
make diff TARGET=internal/stringslite PACKAGE=internal/stringslite SYMBOL=CutPrefix
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/internal/stringslite/hasprefix/review
```

I rechecked the pinned Go implementation against the registered model and theorem and replayed the shared comparison with `make diff TARGET=internal/stringslite` on Go 1.27.0, darwin/arm64. All 60,337 raw-byte pairs per declaration agreed. The control passed ten native cases, rejected ten mutant outputs, and passed the long-search miss case.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `4d1c2101b8523d149b0eeb9e5184c6721d4a0669797b9c44ea7d62e556c0f877`.
