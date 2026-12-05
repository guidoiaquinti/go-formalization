# Independent review of `path.Match`

**Verdict: FAITHFUL**

## Current revalidation

The model preserves whole-name matching and validates later syntax after a clean mismatch. The native control rejects stopping at the first mismatch and retrying through a separator. All six target comparisons and six reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `f01c65f8b72effcda55289b60e8262a3b00359283cb3a479e48a17e4b8ed9388`

Independent revalidation checked ordered retries, separator restrictions and syntax checks after mismatch against the pinned source. The shared differential replay passed 60,535 profiles on Go 1.27.0 darwin/arm64 using seeds 17, 2718 and 65537. The registered reviewer control passed and distinguished its mutant.

The public theorem proves whole-pattern syntax validation after a clean mismatch in the shared matching engine. The shared engine theorem characterizes initial attempts and successive suffixes. No separator byte is skipped, though a retry can start at the separator. The final chunk must consume the whole remaining name. Twelve fixed controls passed, rejecting early mismatch and cross-slash retry. [Model](../../../lean/GoLean/Path/Match.lean)

Go 1.27.0 darwin/arm64 and compiled Lean agreed on 535 fixed and 60,000 sampled profiles using seeds 17, 2718, and 65537. The review covers slash-only matching, byte results, UTF-8 consumption, and syntax status. Error allocation identity and resource exhaustion are outside scope. [Comparison](../../../difftest/path/match/check.go) · [Reviewer control](../../../difftest/path/match/control/main.go)

Previous evidence digest `1b0edc0c677bf2a6b6bd6ad72b8fbc010e2c6c99da635d8626ea2028c216e58f`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.
