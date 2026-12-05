# Independent review of `go/doc.baseTypeName`

**Verdict: FAITHFUL**

The Go 1.27.0 implementation strips the outer index, index-list, parenthesis and pointer nodes by recurring only on their base expression. The wrapper theorem proves this for arbitrary finite sequences of those constructors. The other three theorems characterize terminal local identifiers, selectors with immediate identifier receivers, and the empty local fallback. In particular, recursing through a selector receiver would change the result. The model omits source positions, index operands and other fields the Go implementation never reads. The review covers finite ASTs with valid UTF-8 identifier names and non-nil inspected nodes and selector field identifiers. Typed nils in inspected fields and cyclic trees remain outside the scope. [Model](../../../../lean/GoLean/Go/Doc/BaseTypeName.lean)

On pinned Go 1.27.0, Darwin arm64, the original same-package comparison passed all 60,014 AST cases against the Lean oracle. These include 14 fixed cases and 20,000 random cases per PCG seed pair `(17, 0)`, `(103, 0)` and `(2027, 0)` with up to 16 outer wrappers. Fixed cases cover empty and Unicode names, nesting inside and outside selectors, the nil interface and unrecognized array and function expressions. [Comparison](../../../../difftest/go/doc/base-type-name/check.go)

The replayable control uses the same Go fixture with five explicit AST cases. The unmodified Go implementation passed all five. Suppressing recursion through index lists changed `p x l s q _T i _pkg` from imported `T` to an empty local name. Accepting parenthesized selector receivers changed `q _T p i _pkg` from an empty local name to imported `T`. The control requires the exact witness for each mutation. [Reviewer control](controls/BaseTypeName/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=baseTypeName
GOWORK=off GOTOOLCHAIN=go1.27.0 go run coverage/packages/go/doc/controls/BaseTypeName/main.go
```

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `d53462cbadb0430e9bd894e53e65b6de63144e285d2e50ef2b169ed22619c09b`

Independent revalidation confirmed the pinned source, theorem and control scopes. The current scoped driver and reviewer control passed.
