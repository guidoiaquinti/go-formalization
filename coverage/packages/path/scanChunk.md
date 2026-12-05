# Independent review of `path.scanChunk`

**Verdict: FAITHFUL**

## Current revalidation

The split theorem accounts for the leading stars, escapes and class boundaries. The native control detected four differences from ignoring escape and bracket state. All six target comparisons and six reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `27378c3e0fabeb741d7edc45d18124e9c65098c9a94161a419b8f666df8b9869`

Independent revalidation checked the exact chunk split against the pinned source. The shared differential replay passed 51,524 profiles on Go 1.27.0 darwin/arm64 using seeds 17, 103 and 2027. The registered reviewer control passed and distinguished its mutant.

The proof relates the scan to an exact cut at the first unescaped star outside a bracket class, after stripping all leading stars. An escaped byte cannot change class state. Nine controls passed, and ignoring escape and bracket state failed four. [Model](../../../lean/GoLean/Path/Filepath/ScanChunk.lean)

Go 1.27.0 darwin/arm64 and Lean agreed on 524 fixed and 51,000 sampled profiles using seeds 17, 103, and 2027. Go called the private declaration through a package overlay. The verdict covers the non-Windows path profile, with resource exhaustion and error allocation identity outside scope. [Comparison](../../../difftest/path/chunks/check.go) · [Reviewer control](../../../difftest/path/chunks/control/main.go)

Previous evidence digest `621a055a10920fb7438b3177499118fb3f78c21d5915bc5e0efcc91688628bee`.

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.
