# Independent review of `go/doc.reader.recordAnonymousField`

**Verdict: FAITHFUL**

Evidence SHA-256: `6e78ae80f6ecdc7a242f307c8f6c174f06e1a1d6919f131ab661fe33fd06db85`

Returns the base field name. Skips imported fields and nil parents. For local names it preserves nil lookups, marks the resolved type identity as embedded, and sets the parent edge to whether the outer expression itself is a StarExpr. A nil parent edge map panics after the mark and any new type insertion. A failed type lookup panics before either update.

The independent native control checked top-level versus parenthesized stars, imported type exclusion, and the child mark surviving a nil parent-map panic. A source mutation moving the child mark after the parent write failed the panic witness.

Same-package Go 1.27.0 darwin/arm64 versus independent AST-construction expectations and compiled Lean. Ten fixed and 60,000 PCG profiles at seeds 17, 2718 and 65537, stream 0. Covers pointer nesting, generic wrappers, imports, nil receiver, parent or maps, missing, stored nil and existing type entries, and self-embedding alias.

Projects finite AST shapes without typed-nil pointers and reuses the baseTypeName and lookupType models. Byte strings use a reversible character-per-byte representation. The model describes writes to the named type and reader or parent maps as identity-keyed updates, with a supplied fresh identity. Unrelated map entries are outside the updates. Allocation failure, panic payload and stack exhaustion are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/AnonymousField.lean) · [Comparison](../../../../difftest/go/doc/anonymous-field/check.go) · [Reviewer control](../../../../difftest/go/doc/anonymous-field/review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=reader.recordAnonymousField
```
