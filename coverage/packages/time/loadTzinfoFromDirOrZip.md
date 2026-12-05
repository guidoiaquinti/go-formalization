# Independent review of `time.loadTzinfoFromDirOrZip`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ZoneDispatch.lean) · [Comparison](../../../difftest/time/zone-dispatch/check.go)

Evidence SHA-256: `55fe5d85956019dd42d55a0bca8f040d9ec7b0d444769043c63311c91635d365`

The ZIP guard requires strictly more than four bytes and the exact lowercase suffix. Literal cases distinguish a bare .zip directory, an uppercase extension, and genuine ZIP dispatch. The empty source uses the name alone and directory-only dispatch bypasses the tzdata callback.

The Go 1.27.0 darwin/arm64 and Lean replay passed 60,288 shared dispatch cases at seeds 17, 2718 and 65537. Nine fixed Go and Lean controls rejected eight altered routes. Filesystem and ZIP outcomes are checked with isolated fixtures. The model covers dispatch and backend arguments.
