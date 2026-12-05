# Independent review of `math/rand.newSource`

**Verdict: FAITHFUL**

Evidence SHA-256: `c73b3c469e5462d2b631619db57592104efbb44442c8528337cb200d7a1158bf`

The pinned constructor makes a zero receiver, sends the input seed to `rngSource.Seed`, and returns its address. The model proves the same initialized state, including cursor values, vector length, and the recurrence equation at every slot. The native reviewer control uses fixed unsigned words for seed −7 and changes one returned vector to verify a second return is independent. A shifted seed and shared storage both fail the control.

The exact replay uses 13 boundary seeds with complete state comparison and 60,000 PCG profiles with seeds 17, 2718, and 65537 on stream 0. Native checks compare the complete state against the widened modular recurrence with the pinned cooked words. The Lean replay checks the first, last, and one additional slot per sampled seed. The proof covers allocation-independent state and the native control checks allocation identity.

[Model](../../../../lean/GoLean/Math/Rand/NewSourcePrivate.lean) · [Comparison](../../../../difftest/math/rand/new-source-private/check.go) · [Reviewer control](../../../../difftest/math/rand/source-review/main.go)
