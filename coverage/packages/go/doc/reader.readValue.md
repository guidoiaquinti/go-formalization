# Independent review of `go/doc.reader.readValue`

**Verdict: FAITHFUL**

Evidence SHA-256: `f715603e83909778e266947602921c7a85476a599b4556c482bda5ddc2508369`

Associates a declaration with the sole sufficiently frequent visible local type, inheriting the last type for implicit constant specs. Conflicting types, hidden types and nil type entries route to the package. A successful append retains the declaration identity, doc, names in order and the prior global order, conditionally clears the AST doc, and increments that order. A failure during value construction retains any type inserted by lookup without appending or consuming the doc.

The independent native control checked inherited constant type, dominant type selection, conflicts, exact names and documentation, AST preservation and global order. A source mutation suppressing inheritance failed the association assertion. The registered theorems characterize routing and effects after scanning; conflict and inheritance scanning are compared natively.

Same-package pinned Go 1.27.0 darwin/arm64 versus independent classification oracle and compiled Lean. Twelve fixed and 60,000 PCG profiles at seeds 17, 2718 and 65537, stream 0. Covers conflicting and imported types, threshold rounding, nil specs/receivers/maps, const inheritance, PreserveAST, AllDecls, Unicode visibility, insertion before failure and native order overflow.

Source-shaped, using existing baseTypeName, reader visibility, lookupType and specNames models. Bounded to total spec length at most 2^51, where the Go float64 threshold has the exact rational floor. Models native order as a bit vector and spec slices as finite lists, with a projected CommentGroup.Text outcome and fresh type identity. AST expressions project to finite trees without typed-nil expression pointers. Panic payload, allocation and stack failures are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/ReadValue.lean) · [Comparison](../../../../difftest/go/doc/read-value/check.go) · [Reviewer control](../../../../difftest/go/doc/read-value/review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=reader.readValue
```
