# Independent review of `math/rand.seedrand`

**Verdict: FAITHFUL**

Evidence SHA-256: `59814a9f7ccf1f5b98eeac12e0833fef50df17d92adb0cc9fbd49445f63f9ccc`

The theorem proves that Go's signed quotient and remainder calculation stays within its intermediate bounds and returns the least nonnegative remainder modulo 2147483647. It covers the full signed 32-bit domain including the minimum value and negative multiples of the modulus. [Model](../../../lean/GoLean/Math/Rand/SeedRecurrence.lean)

Pinned Go 1.27.0 on darwin/arm64 agreed with Lean and the widened modular oracle on 14 fixed and 60,000 randomized cases using PCG seeds 17, 2718, and 65537, stream 0. The independent control checks six signed boundaries and rejects using the signed remainder without correcting it to a nonnegative value. [Comparison](../../../difftest/math/rand/seed-recurrence/check.go) · [Reviewer control](../../../difftest/math/rand/seed-recurrence/review/main.go)
