# Independent review of `go/doc.hasIota`

**Verdict: FAITHFUL**

Evidence SHA-256: `376b26cbf5a3499d623e4ac05920147f5fd803f4cb3e99c270e7507332e1ffd8`

Returns true exactly when the finite preorder traversal of a spec visits an identifier whose raw name is iota and whose Obj pointer is nil.

Eight independent native cases passed. The control rejected ignoring the Obj guard on a resolved shadow and returning false on the first nonmatch before a nested iota.

Direct same-package pinned Go overlay and compiled Lean, 12 fixed spec/identifier boundaries and 51,000 nested value-spec profiles at PCG seed pairs (17,0), (103,0), (2027,0).

Models the valid finite go/ast traversal as an ordered stream of projected identifiers and non-identifier nodes. Does not verify go/ast traversal or object resolution, malformed nodes that panic, cyclic ASTs, or concurrent mutation. Obj nil is the observed criterion, including synthetic names and selector components.

[Model](../../../../lean/GoLean/Go/Doc/HasIota.lean) · [Comparison](../../../../difftest/go/doc/has-iota/check.go) · [Reviewer control](../../../../difftest/go/doc/has-iota/review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=hasIota
```
