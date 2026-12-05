# Independent review of `go/types.replaceRecvType`

**Verdict: FAITHFUL**

The pinned Go 1.27.0 source matches receiver type descriptors by identity and allocates new slice storage at the first match, even if old and new are identical. Each match copies the function, signature, and receiver, preserving their other fields and declaration origins. The model's matched and unmatched equations preserve output order and the full projected metadata, and the copy flag is proved equivalent to the existence of a match. Native fixtures provide separate evidence for allocation and input preservation on genuine descriptors. [Model](../../../../lean/GoLean/Go/Types/ReplaceRecvType.lean) · [Comparison](../../../../difftest/go/types/replace-recv-type/check.go)

All 125 pinned Go and interpreted Lean cases and four independent model controls passed. Skipping same-type replacements, retaining the old signature identity, clearing an existing receiver origin, and reversing the copied method order each failed a registered proof. With proofs omitted for negative control, those mutations failed reviewer rows 3, 3, 4 and 4 respectively. Exact allocator behavior and malformed descriptors remain outside the registered scope. [Reviewer control](../../../../difftest/go/types/replace-recv-type/review/main.go)

Evidence SHA-256: `7ecdff2985511083ab2a34e3d5cbf8e07851e3c1e858a074c36740f4e979fcef`
