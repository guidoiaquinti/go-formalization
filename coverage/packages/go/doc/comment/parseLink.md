# Independent review of `go/doc/comment.parseLink`

**Verdict: FAITHFUL**

Evidence SHA-256: `37feda288776dd667b364529770edb8c2d0529e1c0323b4b4a60f170062309fc`

Independent revalidation checked the pinned source and registered theorems. The scoped comparison passed its 50,304-profile bundle and the registered reviewer control on Go 1.27.0 darwin/arm64. The sampled profiles used seeds 17, 2718 and 65537.

Use the first closing bracket-colon delimiter in a line starting with an opening bracket and require an adjacent ASCII space or tab and following bytes. Accept the trimmed URL when it starts with a supported scheme followed by colon-slash-slash. Return an unused definition containing the exact label bytes and trimmed URL, or nil and false.

The independent control checked ASCII separators and Unicode trimming. The scoped differential comparison and independent Go control passed on Go 1.27.0 darwin/arm64.

Pinned Go runs a native same-package overlay on 304 boundary profiles and 50000 sampled profiles across seeds 17, 2718 and 65537, checking each parseLink result plus the paragraph block, ordered definitions, map entries and reference sharing.

The model uses pinned raw-byte first substring search, TrimSpace and isScheme. The proof characterizes their exact composition. The remainder of the URL is retained as bytes, with no validation beyond the source scheme check. Allocation identity is outside scope.

[Model](../../../../../lean/GoLean/Go/Doc/Comment/Paragraph.lean) · [Comparison](../../../../../difftest/go/doc/comment/paragraph/check.go) · [Native control](../../../../../difftest/go/doc/comment/import-and-text-review/main.go)

```sh
make diff TARGET=go/doc/comment PACKAGE=go/doc/comment SYMBOL=parseLink
```
