# Independent review of `go/doc/comment.parseDoc.parseText`

**Verdict: FAITHFUL**

Evidence SHA-256: `ac0633c568fc69af50d27e3fbcca4a2d07a235ccdb614f7afbf7b700385fef50`

Independent revalidation checked the stronger token rule against the pinned source. It covers URL precedence and the unchanged URL target, word-map modes, curly quote bytes, and the absolute cursor in the triple-backtick continuation. The scoped comparison passed 60,010 profiles on Go 1.27.0 darwin/arm64. The nine native control cases passed and detected two source mutations.

Appends plain, italic, and automatic-link nodes, preserving the existing prefix. With auto-linking enabled, recognizes a URL before consulting the word map and never rewrites that URL via the map. Curly quote substitution and the triple-backtick scan follow the pinned source.

The proof covers coalescing of scanned plain runs, prefix preservation, nil output, and panic projection. Nine independent native controls checked scanner behavior, including the pinned offset discrepancy recorded in FINDINGS.md. Source variants correcting that offset and suppressing empty-target italics both differed from their exact witnesses.

Same-package Go 1.27.0 darwin/arm64 and compiled Lean compared against explicit scene composition and fixed expectations. Ten fixed cases and 60,000 PCG profiles at seeds 17, 2718 and 65537, stream 0. Covers word links, ordinary automatic URLs, quote placement, identifiers, existing output, and nil receiver or parser.

Reuses the pinned ordinary URL and identifier models. The theorem characterizes newly appended plain runs and result nilness and propagation of a tokenization panic. Native comparison checks exact text/URL nodes, auto-link flags, word lookup and quotes including the pinned nonzero-offset backtick discrepancy. Models word maps with unique keys; output allocation and backing writes on panic, panic payload, and explicit-link parsing are outside scope.

[Model](../../../../../lean/GoLean/Go/Doc/Comment/ParseText.lean) · [Comparison](../../../../../difftest/go/doc/comment/parse-text/check.go) · [Reviewer control](../../../../../difftest/go/doc/comment/parse-text/review/main.go)

```sh
make diff TARGET=go/doc/comment PACKAGE=go/doc/comment SYMBOL=parseDoc.parseText
```
