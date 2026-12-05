# Independent review of `go/doc/comment.textPrinter.block`

**Verdict: FAITHFUL**

Evidence SHA-256: `6ede20b231c966e27c95ece48e47fd8beb985bffaba0792fe10da6f194b53f80`

Independent revalidation checked the stronger theorem against the pinned source. The integrated comparison passed 60,015 profiles and the registered native control. Lean rejected inverting loose-item spacing.

Writes block syntax and delegates inline wrapping for paragraphs, headings and list items. Code prefixes appear only on nonempty lines. A loose list emits inter-item blank lines and continuation paragraphs begin with four additional spaces. The model preserves writes performed before a nil-pointer or wrong-content panic.

Eight independent native controls checked code prefixes, loose list spacing, continuation indent, and partial output on panic. Source mutants changing the first three behaviors failed their witnesses.

Same-package Go 1.27.0 darwin/arm64 and compiled Lean compared against an independent block-rendering expectation. Fifteen fixed cases and 60,000 PCG profiles at seeds 17, 2718 and 65537, stream 0. Covers prefixes, code and list spacing, partial output, malformed block shapes, Unicode and nil receiver or output. The native oracle delegates only inline wrap break positions to pinned wrap.

Reuses the pinned textPrinter.text, writeNL and List.BlankBetween models. Lean proves inline dispatch and marker writes, code-line rendering, and exact singleton list item dispatch. Full list layouts and panic effects are compared natively. Models finite acyclic inline text with nonnil links, unread output bytes and scratch contents. Excludes panic payloads, allocation details and native integer overflow.

[Model](../../../../../lean/GoLean/Go/Doc/Comment/TextPrinterBlock.lean) · [Comparison](../../../../../difftest/go/doc/comment/text-printer-block/check.go) · [Reviewer control](../../../../../difftest/go/doc/comment/text-printer-block/review/main.go)

```sh
make diff TARGET=go/doc/comment PACKAGE=go/doc/comment SYMBOL=textPrinter.block
```
