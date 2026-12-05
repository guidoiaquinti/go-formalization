# Independent review of `hash/fnv.sum128a.Write`

**Verdict: FAITHFUL**

The source XORs only the low limb before the same limb multiplication and carry propagation. The one-byte theorem proves the multiplication of the XOR-adjusted value modulo 2¹²⁸. The append theorem covers split composition.

The differential compares each staged result with full-width big integer arithmetic and checks both byte counts, nil errors, and the one-shot result. On Go 1.27.0 darwin/arm64 it passed 51,286 profiles per variant, including 1,285 fixed cases and 50,001 seeded cases across PCG pairs (17,18), (103,104), and (2027,2028).

The in-package control calls the concrete receiver method from a raw asymmetric state, bypassing initialization and marshaling. It checks nil data, every staged result, and unchanged input and distinguishes four swapped-order expectations and two omitted-carry expectations for data `e180ff`. Run `go run ./difftest/hash/fnv/wide-write/review`. Nil receivers and concurrent operations are outside the claim.

[Lean model](../../../../lean/GoLean/Hash/Fnv/WideWrite.lean) · [Comparison](../../../../difftest/hash/fnv/wide-write/check.go) · [Reviewer control](../../../../difftest/hash/fnv/wide-write/review/main.go)

Evidence SHA-256: `3f5730fa36d0d81d26e26be839a12ae0382f7c38493040434feb3e64ab169d45`

Independent revalidation confirmed the pinned source, theorem scope and reviewer control on the current evidence.
