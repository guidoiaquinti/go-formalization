# Independent review of `go/doc/comment.textPrinter.oneLongLine`

**Verdict: FAITHFUL**

Evidence SHA-256: `b678108d99b87a81f002e4362f323ae133924f0e8e48f7fff12ada9546059994`

Independent revalidation checked the pinned source and registered theorems. The scoped comparison passed 56,300 profiles and the registered control on Go 1.27.0 darwin/arm64. The sampled profiles used PCG seeds 17, 103 and 2027 on stream 0.

Appends the raw bytes of Plain and Italic nodes and nested link labels in source order without whitespace normalization. A nil builder panics on any write, even empty, and is untouched if there is no write. The receiver is unused.

The independent control checked nested labels and byte flattening. The scoped differential comparison and independent Go control passed on Go 1.27.0 darwin/arm64.

Native pinned Go via same-package overlay and compiled Lean compared against an independent rendering oracle on 56,300 profiles per declaration. Includes all 256 leaf byte values, nested links, ordinary and callback URLs, empty writes, nils and prior reads, and 51,000 PCG profiles from seed pairs (17,0), (103,0), and (2027,0).

Models an ordinary valid strings.Builder by its existing bytes and nilness. The flattening theorem reuses HeadingText. Finite acyclic text, nonnil link pointers and nil Text interfaces are modeled. Copied nonzero builders, allocation and typed nil link pointers are outside scope.

[Model](../../../../../lean/GoLean/Go/Doc/Comment/InlineRender.lean) · [Comparison](../../../../../difftest/go/doc/comment/inline-render/check.go) · [Native control](../../../../../difftest/go/doc/comment/import-and-text-review/main.go)

```sh
make diff TARGET=go/doc/comment PACKAGE=go/doc/comment SYMBOL=textPrinter.oneLongLine
```
