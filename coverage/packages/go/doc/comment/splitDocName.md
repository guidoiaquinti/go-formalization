# Independent review of `go/doc/comment.splitDocName`

**Verdict: FAITHFUL**

Evidence SHA-256: `3794ff6182dbf2baf52fd52fdcfbba24ef13cb128fa3e1bcd93da1db0a4c63fb`

Independent revalidation checked the pinned source and registered theorems. The scoped comparison passed its 51,016-profile bundle and the registered reviewer control on Go 1.27.0 darwin/arm64. The sampled profiles used PCG seeds 17, 103 and 2027 on stream 0.

The model locates the final dot from the reverse suffix length and returns the raw before/name parts exactly when the suffix passes isName. The independent control distinguishes a bare name, qualified name with several dots, Unicode uppercase, and invalid suffixes. The comparison passed 51,016 profiles. PCG seed pairs were (17,0), (103,0), and (2027,0).

Pinned Go 1.27.0 on Darwin arm64. The split theorems characterize the accepted and rejected outputs relative to the byte-level isName delegate and prove the bare-name branch. The comparison uses a separate Go Unicode name oracle on sampled documentation names, including invalid UTF-8 boundaries.

[Model](../../../../../lean/GoLean/Go/Doc/Comment/DocNames.lean) · [Comparison](../../../../../difftest/go/doc/comment/doc-names/check.go) · [Reviewer control](../../../../../difftest/go/doc/comment/block-construction-review/main.go)

```sh
make diff TARGET=go/doc/comment PACKAGE=go/doc/comment SYMBOL=splitDocName
```
