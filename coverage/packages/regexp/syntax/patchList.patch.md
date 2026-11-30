# Independent review of `regexp/syntax.patchList.patch`

**Verdict: FAITHFUL**

Evidence SHA-256: `98213dea00012c3a5204803fc5a4beddf91e07b2cda66ec30d0b8fc04301abc0`

The native test follows an Out link to Arg of the same instruction and then to another Out slot. A malformed downstream link retains both completed writes before the bounds panic; a head of zero causes no mutation.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean passed all 76,384 seeded and boundary rows. Six independent native rows and twelve literal Lean rows across signed widths passed, rejecting their altered outcomes.
