# Independent review of `hash/fnv.sum64a.Write`

**Verdict: FAITHFUL**

The source XORs the zero-extended byte before multiplication modulo 2⁶⁴. The one-byte theorem fixes the recurrence order, count and nil error, and the append theorem covers split composition.

The differential compares each staged result with full-width big integer arithmetic and checks both byte counts, nil errors, and the one-shot result. On Go 1.27.0 darwin/arm64 it passed 51,286 profiles per variant, including 1,285 fixed cases and 50,001 seeded cases across PCG pairs (17,18), (103,104), and (2027,2028).

The in-package control calls the concrete receiver method from a raw asymmetric state, bypassing initialization and marshaling. It checks nil data, every staged result, and unchanged input and distinguishes four swapped-order expectations and two omitted-carry expectations for data `e180ff`. Run `go run ./difftest/hash/fnv/wide-write/review`. Nil receivers and concurrent operations are outside the claim.

[Lean model](../../../../lean/GoLean/Hash/Fnv/WideWrite.lean) · [Comparison](../../../../difftest/hash/fnv/wide-write/check.go) · [Reviewer control](../../../../difftest/hash/fnv/wide-write/review/main.go)

Evidence SHA-256: `c349927d7df1c040268ea428c3bf8d7a9d2a336dbe956e9e605f17bdda575a44`

Independent revalidation confirmed the pinned source, theorem scope and reviewer control on the current evidence.
