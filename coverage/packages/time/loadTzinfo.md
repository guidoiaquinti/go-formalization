# Independent review of `time.loadTzinfo`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ZoneDispatch.lean) · [Comparison](../../../difftest/time/zone-dispatch/check.go)

Evidence SHA-256: `352f45f4d94031aeccd1f3812a4220e90a9aa602dae318dd7bb76052d98ef972`

The six-byte tzdata suffix routes to the scripted backend and forwards source and name in that order. The exact bare suffix, a prefixed suffix, its uppercase variant and a subsequent .zip suffix distinguish the branches. The native control preserves the backend error identity and returned partial bytes.

The Go 1.27.0 darwin/arm64 and Lean replay passed 60,288 shared dispatch cases at seeds 17, 2718 and 65537. Nine fixed Go and Lean controls rejected eight altered routes. Filesystem and ZIP outcomes are checked with isolated fixtures. The model covers dispatch and backend arguments.
