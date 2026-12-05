# Independent review of `go/doc/comment.parseDoc.list`

**Verdict: FAITHFUL**

Evidence SHA-256: `11703a72b4ac2df7022d224a281e20804befa7d2dcd0cf09f68329c882ebdc8a`

Independent revalidation checked the stronger state-threading theorem and the pinned flush order. The exact comparison passed 60,012 profiles and all five reviewer subtests on Go 1.27.0 darwin/arm64. Lean rejected discarding state returned by a failed paragraph. The theorem is relative to the computed grouping. The native comparison catches reversing paragraph groups, which continues to typecheck against the grouping-relative theorem.

Uses the first line to choose numbered or bullet items, starts items only at matching markers, and flushes item paragraphs at blank lines, new items and end of input. Preserves ForceBlankBefore, marks blank separation, delegates link definitions to paragraph in order, and retains parser changes before a panic.

The Lean proofs cover ordering, blank flags and exact paragraph text in all-plain layouts. The independent native control checked five cases, including preexisting link-map identity and append-before-panic behavior. Source mutants accepting the wrong marker kind or clearing the blank flag failed.

Same-package Go 1.27.0 darwin/arm64 and compiled Lean compared with the same independent matching/grouping oracle. Twelve fixed cases and 60,000 PCG profiles with seeds 17, 2718 and 65537, stream 0. Covers mixed marker kinds, leading zeros, blank lines, Unicode content, duplicate definitions, and nil receiver, document and link map.

Reuses the pinned list marker, trim, and paragraph models. Theorems prove successful marker order and flags and exact paragraph text and unchanged parser state for all-plain layouts. Native comparison checks exact item/paragraph contents, definition effects and map identity, empty output nilness, and panic presence. The model projects nodes to their contents and omits allocation identity and panic payload. Native fixtures start with no previous link definitions.

[Model](../../../../../lean/GoLean/Go/Doc/Comment/ParseList.lean) · [Comparison](../../../../../difftest/go/doc/comment/parse-list/check.go) · [Reviewer control](../../../../../difftest/go/doc/comment/parse-list/review/main.go)

```sh
make diff TARGET=go/doc/comment PACKAGE=go/doc/comment SYMBOL=parseDoc.list
```
