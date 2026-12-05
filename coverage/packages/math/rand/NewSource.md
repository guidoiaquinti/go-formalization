# Independent review of `math/rand.NewSource`

**Verdict: FAITHFUL**

The pinned source returns an initialized generator with tap zero, feed 334, and 607 words. The proof characterizes every slot by the seed correction, twenty warmup transitions, three transitions per word, and the matching cooked word. Kernel-checked helper theorems relate signed remainder correction to the Lean normalization and bound the intermediate int32 arithmetic. Native checks confirm the Source64 dynamic type and fresh state. Statistical quality and concurrent use are outside scope. [Model](../../../../lean/GoLean/Math/Rand/NewSource.lean)

Go 1.27.0 darwin/arm64 agreed with compiled Lean on thirteen complete-state boundaries and 60,000 indexed samples across PCG seeds 17, 2718, and 65537, with stream 0. An independent widened multiplication oracle compared all 607 words on eight seeds and verified that consuming from one source leaves a separate source unchanged. Shortening warmup, dropping zero replacement, and omitting the cooked table failed eight, four, and eight fixtures respectively. Run `make diff TARGET=math/rand PACKAGE=math/rand SYMBOL=NewSource`. [Comparison](../../../../difftest/math/rand/new-source/check.go) · [Reviewer control](../../../../difftest/math/rand/new-source/review/main.go)

Evidence SHA-256: `e9119a5c8dc2b88cfc9b6da99b95b826279c8763998d6ce9e52f6bb080513c47`
