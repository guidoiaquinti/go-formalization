# Independent review of `go/doc/comment.parseDoc.paragraph`

**Verdict: FAITHFUL**

Evidence SHA-256: `d04410393c3fff39ea02464a8b89083955bdd3b644305d8d1131e1cb6521eafc`

Independent revalidation checked the pinned source and registered theorems. The scoped comparison passed its 50,304-profile bundle and the registered reviewer control on Go 1.27.0 darwin/arm64. The sampled profiles used seeds 17, 2718 and 65537.

On any failed link definition, return one Plain paragraph of newline-joined original lines and leave state unchanged. Otherwise return nil, append every definition in input order, and update the link index with the earliest definition for each absent or nil key, preserving existing nonnil entries. On nonempty all-definition input, a nil receiver or document panics before appending, and a nil link map panics after the first append.

The independent control checked duplicate definitions and atomic prose fallback. Replacing the first lookup entry on duplicate broke the proof. The scoped differential comparison and independent Go control passed on Go 1.27.0 darwin/arm64.

Pinned Go runs a native same-package overlay on 304 boundary profiles and 50000 sampled profiles across seeds 17, 2718 and 65537, checking each parseLink result plus the paragraph block, ordered definitions, map entries and reference sharing.

The model uses finite lines whose joined string fits Go int and allocation, represents document entries and index value identity by abstract reference ordinals and projects a map as entries with unique keys. Allocation addresses and failures, unobserved Go slice capacity, unrelated parser fields, concurrent access and panic text are outside scope. Native differential tests composition with parseLink.

[Model](../../../../../lean/GoLean/Go/Doc/Comment/Paragraph.lean) · [Comparison](../../../../../difftest/go/doc/comment/paragraph/check.go) · [Native control](../../../../../difftest/go/doc/comment/import-and-text-review/main.go)

```sh
make diff TARGET=go/doc/comment PACKAGE=go/doc/comment SYMBOL=parseDoc.paragraph
```
