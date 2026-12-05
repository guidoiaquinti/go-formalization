# Independent review of `math/rand.rngSource.Uint64`

**Verdict: FAITHFUL**

Evidence SHA-256: `6944da31974a8b2da2a23c28f00e1079cb3a46792692fc038f788ef4dd06941a`

For a valid initialized vector and cursors, the Lean result decrements each cursor modulo 607, adds the two selected words modulo 2⁶⁴, and replaces exactly the new feed cell. The equation applies when both cursors select the same slot. A nil receiver is represented as a panic.

The exact replay includes 12 fixed and 60,000 sampled profiles from PCG seeds 17, 2718, and 65537 on stream 0. The native control compares the entire array over two successive calls, including a wrapped cursor and accumulation of a word written by the preceding call. It also checks a shared cursor and a nil receiver. Writing to tap or omitting the wrap fails the control.

[Model](../../../../lean/GoLean/Math/Rand/SourceUint64.lean) · [Comparison](../../../../difftest/math/rand/rng-uint64/check.go) · [Reviewer control](../../../../difftest/math/rand/source-review/main.go)
