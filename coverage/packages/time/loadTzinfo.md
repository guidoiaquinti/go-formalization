# Independent review of `time.loadTzinfo`

**Verdict: FAITHFUL**

Evidence SHA-256: `2e432ac28eedd90d945c0fc3977c2ddbdbdf92a5d5638fdbcd1bac0b51b52e6d`

The six-byte tzdata suffix routes to the scripted backend and forwards source and name in that order. The exact bare suffix, a prefixed suffix, its uppercase variant and a subsequent .zip suffix distinguish the branches. The native control preserves the backend error identity and returned partial bytes.

The Go 1.27.0 darwin/arm64 and Lean replay passed 60,288 shared dispatch cases at seeds 17, 2718 and 65537. Nine fixed Go and Lean controls rejected eight altered routes. Filesystem and ZIP outcomes are checked with isolated fixtures. The model covers dispatch and backend arguments.
