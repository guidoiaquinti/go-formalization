# Independent review of `go/doc.sortedValues`

**Verdict: FAITHFUL**

Evidence SHA-256: `e441bb55e567f16e0ff54ea096a05f0622a25f0219408bb816f6a228e0416626`

Selects values with the requested declaration token, then sorts by the raw sortingName and signed declaration order. Returns a nonnil independent slice with input-sized capacity and nil spare entries. A nil value or declaration panics during selection. A malformed sort key panics only when a comparison reads it.

The native control checked exact retained identities, signed tie order, spare capacity, and fresh result backing. A pinned-Go source mutation reversing the tie comparison failed the order assertion. The theorems characterize selection and dispatch using the existing sorting models.

Same-package Go 1.27.0 darwin/arm64 and compiled Lean compared for exact retained pointer identities and order. Fifteen fixed cases and 60,000 PCG profiles at seeds 17, 2718 and 65537, stream 0. Covers ties, repeated pointers, signed order extrema, invalid UTF-8 bytes, nil values, malformed keys, and mixed tokens.

Reuses the pinned sortingName and slices.SortFunc models, preserving the delegated tie order in the comparison. Lean proves the exact input selection and sort dispatch, and that zero or one matching values need no key evaluation in the named cases. Native tests independently check selected identities, key ordering, fresh backing and spare entries. Pointer allocation and panic payload are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/SortedValues.lean) · [Comparison](../../../../difftest/go/doc/sorted-values/check.go) · [Reviewer control](../../../../difftest/go/doc/sorted-values/review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=sortedValues
```
