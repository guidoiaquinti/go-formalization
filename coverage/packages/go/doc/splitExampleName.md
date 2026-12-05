# Independent review of `go/doc.splitExampleName`

**Verdict: FAITHFUL**

Evidence SHA-256: `55ce1c6f54a8cd8aed733225401b288bcccaf1ac51558b6a9cce45dadb8219a3`

Treats the byte-length index as an unsuffixed name, rejects the final-byte index with empty outputs, and otherwise returns the exact byte slices and validates the suffix. An invalid slice index panics.

The independent native control checked exact splits and bounds. An underscore-only mutation was rejected by the native control and by the Lean in-window theorem.

Native Go 1.27.0 darwin/arm64 same-package overlay and compiled Lean agreed on 1,862 boundary profiles and 51,000 sampled profiles from PCG seed pairs (17,0), (103,0), and (2027,0). Includes every single-byte string and both native signed index extrema.

Indexes are signed native integers and strings are raw bytes. The function does not inspect the skipped byte. The empty string at index -1 takes the final-byte branch before slice bounds. Exact panic payload and backing identity are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/ExampleSuffix.lean) · [Comparison](../../../../difftest/go/doc/example-suffix/check.go) · [Reviewer control](../../../../difftest/go/doc/example-suffix/review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=splitExampleName
```
