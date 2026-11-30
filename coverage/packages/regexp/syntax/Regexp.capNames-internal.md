# Independent review of `regexp/syntax.Regexp.capNames`

**Verdict: FAITHFUL**

Evidence SHA-256: `ff5d716b9424315fde0e31a9df3b238e89127b9ec4544d4e15ed2f5535dc188b`

The native destination retains a completed earlier write when a later child indexes out of bounds or is nil. An independent later sibling remains unvisited, and repeated capture slot writes follow actual child order.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean passed all 64,214 seeded and boundary rows. Eleven independent literal rows passed and rejected eleven altered results.
