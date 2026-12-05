# Independent review of `go/doc.matchDecl`

**Verdict: FAITHFUL**

Evidence SHA-256: `41cdac8686f9194df162ee0a67c90e0fbdd8e541c4245b9d77cdb150e13f7d20`

Visits value names in declaration order, or visits a type's name before its struct fields or interface methods. Ignores other specs and type parameters. Stops at the first successful filter result or a panic, preserving the exact callback trace.

The independent native control checked exact callback order across value, struct, and interface declarations, type-name short-circuiting before a nil underlying struct, and a reached typed-nil value spec. A mutation skipping interface methods failed the order case by reaching the later nil spec.

Same-package Go 1.27.0 darwin/arm64 and compiled Lean compared against an independent visit expectation. Fifteen fixed cases and 60,000 PCG profiles at seeds 17, 2718 and 65537, stream 0. Covers multi-spec declarations, nil receiver, callbacks and nodes, raw byte names, named and unnamed fields, ignored type parameters and early exit before panic.

Projects relevant AST kinds, names and pointer presence and delegates ordered name traversal to matchFields. Callback results and panic occurrence are recorded at each visit. Callback effects that mutate the AST and panic payload are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/MatchDecl.lean) · [Comparison](../../../../difftest/go/doc/match-decl/check.go) · [Reviewer control](../../../../difftest/go/doc/match-decl/review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=matchDecl
```
