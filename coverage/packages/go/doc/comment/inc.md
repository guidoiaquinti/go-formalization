# Independent review of `go/doc/comment.inc`

**Verdict: FAITHFUL**

Evidence SHA-256: `5090adaa8b49bd45dea36c874876a81baa1d2e65d2363f22ad56f15e7fe73c81`

Independent revalidation checked the pinned source and registered theorems. The scoped comparison passed its 51,267-profile bundle and the registered reviewer control on Go 1.27.0 darwin/arm64. The sampled profiles used PCG seeds 17, 103 and 2027 on stream 0.

Lean proves right-to-left carry across bytes at least ASCII 9, incrementing the first smaller byte or adding a leading 1 when the carry reaches the start. Native fixtures include raw non-digit bytes and the empty string. Lean rejected carrying past the wrong boundary byte. The comparison passed 51,267 profiles. PCG seed pairs were (17,0), (103,0), and (2027,0).

Pinned Go 1.27.0 on Darwin arm64. Models raw bytes, with no restriction to ASCII digits or valid UTF-8. Kernel proofs cover both stopping and all-carry cases for arbitrary lengths. Allocation, storage identity and resource exhaustion are outside scope.

[Model](../../../../../lean/GoLean/Go/Doc/Comment/BlockHelpers.lean) · [Comparison](../../../../../difftest/go/doc/comment/block-helpers/check.go) · [Reviewer control](../../../../../difftest/go/doc/comment/lexical-review/main.go)

```sh
make diff TARGET=go/doc/comment PACKAGE=go/doc/comment SYMBOL=inc
```
