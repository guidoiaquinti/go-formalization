# Independent review of `go/doc.isExampleSuffix`

**Verdict: FAITHFUL**

Evidence SHA-256: `a14fd242fb3beeeb210971608b46760d8764fe5377854c091cc33693f3776ea4`

Accepts a nonempty string exactly when its first decoded rune belongs to Unicode’s lowercase category.

The independent native control checked Unicode lowercase classification against ASCII-only behavior.

Native Go 1.27.0 darwin/arm64 same-package overlay and compiled Lean agreed on 1,862 boundary profiles and 51,000 sampled profiles from PCG seed pairs (17,0), (103,0), and (2027,0). Includes every single-byte string and both native signed index extrema.

Uses the existing pinned UTF-8 and Unicode models. The theorem proves how the decoded width and lowercase result determine acceptance. The native oracle compares the Unicode lowercase table, including malformed first bytes.

[Model](../../../../lean/GoLean/Go/Doc/ExampleSuffix.lean) · [Comparison](../../../../difftest/go/doc/example-suffix/check.go) · [Reviewer control](../../../../difftest/go/doc/example-suffix/review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=isExampleSuffix
```
