# Independent review of `path.lazybuf.string`

**Verdict: FAITHFUL**

## Current revalidation

The proof returns exactly the written prefix from the active backing on maintained states. The native control checks both original and materialized backing. All six target comparisons and six reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `67c9366d29b24c3964f3ea6d89a4e12ae2ecb8d4ced22eb1b11cde5e24f562e4`

Independent revalidation checked the exact written prefix against the pinned source. The shared differential replay passed 51,012 profiles on Go 1.27.0 darwin/arm64 using seeds 17, 103 and 2027. The registered reviewer control passed and distinguished its mutant.

The theorem proves that the result has exactly the written length and that each visible byte comes from the same backing as index. The controls verify the zero-length result and a raw-byte prefix that differs from both the source and the full storage. [Model](../../../lean/GoLean/Path/Lazybuf.lean)

Pinned Go 1.27.0 darwin/arm64 agreed with Lean on 51,012 profiles, including 12 boundaries and 17,000 cases per seed 17, 103, and 2027. All four shared overlay control groups passed. The claim assumes a written length within the source length and equal source and storage lengths when storage exists. Allocation identity, panic text, and resource exhaustion are outside scope. [Comparison](../../../difftest/path/lazybuf/check.go) · [Reviewer control](../../../difftest/path/lazybuf/control/main.go)

Previous evidence digest `80909ee617a6909ba4052ddb82e9bb8e8f40d918aff57df6e4c9e9bdb1aed7b9`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.
