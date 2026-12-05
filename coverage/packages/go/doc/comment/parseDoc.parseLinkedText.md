# Independent review of `go/doc/comment.parseDoc.parseLinkedText`

**Verdict: FAITHFUL**

Evidence SHA-256: `8cc53e155c8a8d169837db6c098a52c1a7b265c7c86e3f963133c81ddb902fd8`

Independent revalidation checked the pinned candidate loop and rendering order. The extension covers normalized delimiter-free keys, retained lookup bytes on nested opens, and the first successful doc-link fallback with the original context and display span. A reset-buffer mutation failed the new nested proof. The integrated comparison passed 60,012 profiles and all four registered control subtests on Go 1.27.0 darwin/arm64.

Resolves bracketed text against explicit definitions before doc links, using space-normalized definition keys and original display labels. Marks selected definitions before rendering preceding text. Enables automatic linking for surrounding text and disables it in explicit and doc-link labels.

Four independent native controls checked explicit-definition precedence and marking before a potentially panicking flush. Source mutants bypassing the definition or marking it after flush failed.

Same-package Go 1.27.0 darwin/arm64 and compiled Lean compared against explicit scenario composition. Twelve fixed cases and 60,000 PCG profiles at seeds 17, 2718 and 65537, stream 0. Covers link precedence, label whitespace, nested brackets, suppressed doc links, automatic URLs, aliases, and nil receiver, parser and definition.

Reuses the pinned parseText and docLink models. Proves delegation when there are no candidates, exact first-definition precedence and rendering order, and preservation of used flags even across panic. The native comparison tests the full resulting node sequence and alias-visible Used flags. Arbitrary callback mutations, node allocation and backing identity, and panic payload are outside scope.

[Model](../../../../../lean/GoLean/Go/Doc/Comment/ParseLinkedText.lean) · [Comparison](../../../../../difftest/go/doc/comment/parse-linked-text/check.go) · [Reviewer control](../../../../../difftest/go/doc/comment/parse-linked-text/review/main.go)

```sh
make diff TARGET=go/doc/comment PACKAGE=go/doc/comment SYMBOL=parseDoc.parseLinkedText
```
