# Independent review of `go/doc.sortedTypes`

**Verdict: FAITHFUL**

Evidence SHA-256: `6ac5bcf328b30bc5859c5e2cb7aa698639b52cfe458ee6dac55549d233031134`

Builds one Type record per named type, copies Doc, Name and Decl, obtains constants and variables separately, always includes eligible factories, and applies allMethods to methods alone. Returns a nonnil slice sorted by raw type name, with capacity equal to the map size. Nil input entries and failing member sorts panic.

The proof characterizes ordered permutation and dispatch to all four member filters. The independent native control checked byte-name order, retained metadata and member pointers, fresh records, and nil input. A native source mutation applying the method flag to factory functions failed.

Same-package Go 1.27.0 darwin/arm64 and compiled Lean compared for result metadata, exact value order, member identities and projected equal-name groups. Twelve fixed cases and 60,000 PCG profiles at seeds 17, 2718 and 65537, stream 0. Covers conflicting and promoted methods, duplicate names, malformed values, raw bytes and nil input or members.

Reuses the pinned sortedValues and sortedFuncs models. Map input is projected to an enumeration. Equal-name ordering is projected out for the outer types, factories and methods, while the value sort retains exact delegated tie order. Theorems prove an ordered permutation of successfully built types and exact singleton dispatch. Native fixtures verify fresh outer records and original member and declaration identities. Allocation details and panic payload are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/SortedTypes.lean) · [Comparison](../../../../difftest/go/doc/sorted-types/check.go) · [Reviewer control](../../../../difftest/go/doc/sorted-types/review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=sortedTypes
```
