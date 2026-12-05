# Independent review of `go/doc/comment.parseDoc.lookupPkg`

**Verdict: FAITHFUL**

Evidence SHA-256: `a7eaf63d5c5efa2d9f84e8ed3b8c33cf51a1fbd4a21eed6b0adfdf65a5ab7970`

Independent revalidation checked the pinned source and registered theorems. The scoped comparison passed its 51,016-profile bundle and the registered reviewer control on Go 1.27.0 darwin/arm64. The sampled profiles used PCG seeds 17, 103 and 2027 on stream 0.

The kernel proof distinguishes the slash branch, callback invocation and panic, callback hit including an empty path, and fallback on a miss. The independent control counts callback calls and distinguishes accepted and rejected slash paths, custom hits and standard fallback. Lean rejected discarding the slash branch result. The comparison passed 51,016 profiles. PCG seed pairs were (17,0), (103,0), and (2027,0).

Pinned Go 1.27.0 on Darwin arm64. The model projects the validator to a predicate and callback effects to results, panic, and invocation. The comparison supplies an independent Go ASCII path validator and checks original callback argument, count and panic propagation. Lean does not model callback identity, side effects outside invocation, or panic payload.

[Model](../../../../../lean/GoLean/Go/Doc/Comment/DocNames.lean) · [Comparison](../../../../../difftest/go/doc/comment/doc-names/check.go) · [Reviewer control](../../../../../difftest/go/doc/comment/block-construction-review/main.go)

```sh
make diff TARGET=go/doc/comment PACKAGE=go/doc/comment SYMBOL=parseDoc.lookupPkg
```
