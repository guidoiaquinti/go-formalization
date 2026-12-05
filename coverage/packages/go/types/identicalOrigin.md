# Independent review of `go/types.identicalOrigin`

**Verdict: FAITHFUL**

The pinned Go 1.27.0 source resolves each named type's original declaration and compares the underlying TypeName object identities. The proofs cover original/original, instance/instance and both mixed orders. Native fixtures distinguish a shared declaration object across different descriptor shapes and separate declaration objects with indistinguishable name metadata. Nil and malformed named descriptors remain outside scope. [Model](../../../../lean/GoLean/Go/Types/IdenticalOrigin.lean) · [Comparison](../../../../difftest/go/types/identical-origin/check.go)

All 256 pinned Go and interpreted Lean cases and six independent model controls passed. Using the current object instead of its origin, accepting matching current objects with different origins, and rejecting mixed original/instance pairs each failed the registered proof set. With proofs omitted for negative control, those mutations failed reviewer rows 3, 4 and 5 respectively. [Reviewer control](../../../../difftest/go/types/identical-origin/review/main.go)

Evidence SHA-256: `27ac7adc6a8c7e2dfce7ed72a0fea021988c8cfcf0a2c578b2773eafd2eaa293`
