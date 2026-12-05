# Independent review of `go/doc/comment.commentPrinter.block`

**Verdict: FAITHFUL**

Evidence SHA-256: `3644cd577f9bbdbe1adf9f2a3c8579f2250d71ab30ca7e161421736116b88c0d`

Independent revalidation checked the pinned source and the registered theorem scope. The differential passed 60,012 profiles and the registered reviewer control on Go 1.27.0 darwin/arm64, with PCG seeds 17, 2718 and 65537 on stream 0.

Renders paragraphs and headings with a final newline, code with tabs on nonempty lines, and numbered or bullet list items with pinned loose spacing and four-space paragraph continuation. Maintains prior bytes and preserves successful writes before a panic, including typed-nil blocks and non-paragraph list content. Fallback blocks render question mark followed by the dynamic type name.

Ten independent native controls checked exact bytes, list and continuation spacing, fallback output and partial writes on panic. Native mutations adding a fallback newline, dropping loose-list spacing, or shortening continuation indentation failed.

Same-package pinned Go 1.27.0 darwin/arm64 versus independent block rendering oracle and compiled Lean, 12 fixed and 60,000 PCG profiles at seeds 17, 2718 and 65537, stream 0. Covers nil buffers and receivers, default blocks, multiple code line boundaries, nested inline links, both list markers, malformed list content, and UnreadByte state.

Models ordinary bytes.Buffer writes, finite acyclic inline text, and projected dynamic fallback type name. Reuses pinned commentPrinter.text and List.BlankBetween models. Allocation limits, stack exhaustion, and panic payload excluded.

[Model](../../../../../lean/GoLean/Go/Doc/Comment/CommentPrinterBlock.lean) · [Comparison](../../../../../difftest/go/doc/comment/comment-printer-block/check.go) · [Reviewer control](../../../../../difftest/go/doc/comment/comment-printer-block/review/main.go)

```sh
make diff TARGET=go/doc/comment PACKAGE=go/doc/comment SYMBOL=commentPrinter.block
```
