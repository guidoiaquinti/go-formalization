# Independent review of `runtime.pallocData.findScavengeCandidate`

**Verdict: FAITHFUL**

Evidence SHA-256: `ac421687a384d0526cb6d1cccf8a420fc84be5d80f14526174acd3be54050a28`

Reviewed pinned Go 1.27.0 `src/runtime/mgcscavenge.go:894–985`. The search starts at the containing word and uses the complete word, then visits lower words. The reviewed domain uses 512-page chunks, in-bounds search indices, unsigned size hints and the native huge-page predicate. Tests distinguish occupied and scavenged bits, size-hint wrapping and the no-candidate sentinel. Three Lean cases with a 64-page huge size independently exercise extension, denial past the candidate upper end, and denial past the start of the underlying free run.

On darwin/arm64, the focused Lean build and all 61,292 direct native and Lean rows passed, including 1,292 boundary cases and seeds 17, 2718 and 65537. The independent control checked 13 native rows and 16 Lean rows, eight alternative receipts and three exact fatal diagnostics with exit status 2. The native bridge reported an inactive huge-page predicate (zero pages). [Independent control](../../../difftest/runtime/scavenge-bitmap/review/main.go)
