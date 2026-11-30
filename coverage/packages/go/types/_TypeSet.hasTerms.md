# Independent review of `go/types._TypeSet.hasTerms`

**Verdict: FAITHFUL**

Evidence SHA-256: `74ce3f6bcea1a11c9094f1f9287d9df72fee3f08e792d917f4fe4e5b8ba1d32c`

The unrestricted sentinel invokes the nil callback but contributes no specific terms.

Pinned Go 1.27.0 darwin/arm64 and Lean matched 2,085 exhaustive finite fixture rows. Five fixed reviewer fixtures rejected nine altered observations. The model uses already-computed ordered type-set views and callback traces.
