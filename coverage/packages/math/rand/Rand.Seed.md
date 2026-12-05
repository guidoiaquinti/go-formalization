# Independent review of `math/rand.Rand.Seed`

**Verdict: FAITHFUL**

The pinned source sends the signed seed to the original source before resetting the Read cursor. The ordinary callback can observe the old cursor, and a callback panic skips the reset. The locked path seeds and resets within the lock and preserves the stored Read word. The registered theorems characterize dispatch, cursor and word state for each projected branch. The Lean model projects seeding to invocation and completion. Go verifies the locked generator state and reuse. Concurrency, typed-nil sources, panic payloads, and effects inside arbitrary callbacks are outside scope. [Model](../../../../lean/GoLean/Math/Rand/Seed.lean)

Go 1.27.0 darwin/arm64 and compiled Lean agreed on 45 boundaries and 20,000 profiles per PCG seed 17, 2718, and 65537, with stream 0. The independent controls covered two ordinary callbacks, a nil receiver, an absent source, and two locked states. Resetting before the callback failed two fixtures, clearing the stored word failed one, and narrowing the seed failed two. Run `make diff TARGET=math/rand PACKAGE=math/rand SYMBOL=Rand.Seed`. [Comparison](../../../../difftest/math/rand/seed/check.go) · [Reviewer control](../../../../difftest/math/rand/seed/review/main.go)

Evidence SHA-256: `4ef9f46e751766a029cb7e2d13950981fd3aa6453705f314a73596c3afabd042`
