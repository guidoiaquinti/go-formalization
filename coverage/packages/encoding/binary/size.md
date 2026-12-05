# Independent review of `encoding/binary.Size`

**Verdict: FAITHFUL**

## Current revalidation

The layout theorem follows one top-level pointer indirection and distinguishes nil or unsupported results. The native fixtures compare supported scalar, array, slice and structure layouts. All 18 target comparisons and 18 reviewer controls passed on pinned Go 1.27.0, darwin/arm64.

Evidence SHA-256: `488d20322ee3bafd54ecdeed0a67d987094809e8cd7f9c1954ee05c539587f47`

The type contributions give exact scalar widths, fixed-size recursion through arrays and structs, and failure on unsupported nested shapes. They also characterize reflected slice sizes and the public Size pointer branch. Mutating uint32 to eight bytes or accepting an unsupported zero-length array fails the proofs. The replay passed 61,814 layouts and ten reviewer controls.

The pinned Go 1.27.0 darwin/arm64 comparison and control passed. Sampled checks used seeds 17, 2718, and 65537. [Model](../../../../lean/GoLean/Encoding/Binary/ReflectSize.lean) · [Comparison](../../../../difftest/encoding/binary/reflect-size/check.go) · [Reviewer control](../../../../difftest/encoding/binary/reflect-size/review/main.go)

Previous evidence digest `c80a5c856dd9c773a9bfad0cd37c6b73faf25b718d46bb2bca2dc746b9bfcc67`.

## Previous HOLLOW verdict

The equations cover top-level pointer handling but leave results delegated to dataSize unconstrained. Returning the wrong width for a scalar would satisfy them. The control checks that one indirection reaches a two-element uint16 slice of size four.

Pinned Go 1.27.0 darwin/arm64 comparison passed 61,814 profiles, with 20,000 each from seeds 17, 2718, and 65537. All 10 reviewer fixture rows passed. [Model](../../../../lean/GoLean/Encoding/Binary/ReflectSize.lean) · [Comparison](../../../../difftest/encoding/binary/reflect-size/check.go) · [Reviewer control](../../../../difftest/encoding/binary/reflect-size/review/main.go)

Previous evidence digest `c33c203da3234f3c9ebaee4e2f3e1dc0d196eb5e1812ba171334a9cf35663185`.

Previous evidence digest `da6e567279ffb5129a422c46d1041ee3f74499a587f75c8515d6f6803c758f2f`.
