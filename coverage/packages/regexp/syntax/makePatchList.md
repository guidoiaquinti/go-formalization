# Independent review of `regexp/syntax.makePatchList`

**Verdict: FAITHFUL**

Evidence SHA-256: `c8f601336b433d6122371e035399a4b0552e859acd59648063958bfe7dbfdd7d`

Literal diagnostics preserve the link at both ends, including zero, an odd Arg link and all-one uint32.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean passed all 76,384 seeded and boundary rows. Six independent native rows and twelve literal Lean rows across signed widths passed, rejecting their altered outcomes.
