# Independent review of `path.matchChunk`

**Verdict: FAITHFUL**

## Current revalidation

The theorem validates syntax independently of the name and fixes byte and rune consumption. The control distinguishes early mismatch and a single-byte wildcard. All six target comparisons and six reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `5c1c3f35d75f7720dc582756d020537b10aa5ff9f45c2a06c7cc09f4c49e1280`

Independent revalidation checked exact consumption and input-independent syntax checks against the pinned source. The shared differential replay passed 51,524 profiles on Go 1.27.0 darwin/arm64 using seeds 17, 103 and 2027. The registered reviewer control passed and distinguished its mutant.

The proof separates complete syntax validation from consumption. A literal consumes one byte, and a wildcard or class consumes the decoded rune width. The returned suffix is exact, and an earlier mismatch cannot hide a syntax error. Thirteen fixed controls passed, rejecting early mismatch and a single-byte wildcard. [Model](../../../lean/GoLean/Path/Filepath/MatchChunk.lean)

Go 1.27.0 darwin/arm64 and compiled Lean agreed on 524 fixed and 51,000 sampled profiles using seeds 17, 103, and 2027. The review covers slash-only matching, byte results, UTF-8 consumption, and syntax status. Error allocation identity and resource exhaustion are outside scope. [Comparison](../../../difftest/path/chunks/check.go) · [Reviewer control](../../../difftest/path/match/control/main.go)

Previous evidence digest `0d11508d60cc91ac641155a16394dc77ee2c81e26dbe8865103721376924d067`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.
