# Independent review of `math/rand.rngSource.Seed`

**Verdict: FAITHFUL**

Evidence SHA-256: `586a90d5e4997bad08aa231972e8b19810c95da969384c42b38b79421bc6cf0b`

The pinned source resets both cursors, normalizes the seed and substitutes the default for a zero residue, then overwrites all 607 words after the warm-up. The model proves the cursor and vector shape, each indexed word, and the nil receiver outcome. It shares the pinned cooked words and the seed recurrence with the constructor model. Concurrent mutation and panic payloads are outside scope. [Model](../../../lean/GoLean/Math/Rand/SeedRecurrence.lean)

Pinned Go 1.27.0 on darwin/arm64 agreed with Lean on 13 full-state boundaries, one nil receiver, and 60,000 sampled states at three word positions each using PCG seeds 17, 2718, and 65537, stream 0. The independent control reseeds a populated source repeatedly and checks every word with a widened recurrence and the pinned table. Keeping the last word from the old state fails the control. [Comparison](../../../difftest/math/rand/seed-recurrence/check.go) · [Reviewer control](../../../difftest/math/rand/seed-recurrence/review/main.go)
