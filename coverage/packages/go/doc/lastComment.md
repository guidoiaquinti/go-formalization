# Independent review of `go/doc.lastComment`

**Verdict: FAITHFUL**

Evidence SHA-256: `df6d44b962fc2199f0ab7715c6bbb2341f221ff92aafb60c0f7cc94d9a28110d`

A nil block or no eligible group returns (0, nil). Otherwise, returns the slice index and original pointer of the final group whose start is at or after the block start, before the first such group whose end exceeds the block end. Both containment boundaries are inclusive.

The theorem selects the last eligible group before the first overrun that reaches the end check. The independent native control checked a group ending exactly at the boundary, a late out-of-order group after the first overrun, and nil block short-circuiting. Replacing the strict end comparison with an inclusive one was rejected.

Pinned same-package Go on darwin/arm64 and compiled Lean compared with the same prefix-bounded reverse search. Eleven fixed cases and 60,000 generated cases with PCG seeds 17, 2718 and 65537, stream 0, including sorted and unsorted groups, nil blocks and inclusive boundaries.

Models the native AST Pos and End results as integer spans and identifies the original pointer by its index. The model accepts comment groups in slice order, including unsorted order. Nil group pointers, groups containing no comments, and malformed ASTs whose position methods panic are excluded.

[Model](../../../../lean/GoLean/Go/Doc/LastComment.lean) · [Comparison](../../../../difftest/go/doc/last-comment/check.go) · [Reviewer control](../../../../difftest/go/doc/ast-scan-review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=lastComment
```
