# Independent review of `regexp/syntax.patchList.append`

**Verdict: FAITHFUL**

Evidence SHA-256: `d303ff5552381826f0e5921b97e5689000bec38f78ad8719de0bd4630be6d538`

Two nonempty lists patch exactly the selected Arg or Out field of the left tail and return the original left head and right tail. Left or right empty bypasses even invalid tail bounds; a nonempty invalid tail panics.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean passed all 76,384 seeded and boundary rows. Six independent native rows and twelve literal Lean rows across signed widths passed, rejecting their altered outcomes.
