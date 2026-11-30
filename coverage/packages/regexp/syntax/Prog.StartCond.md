# Independent review of `regexp/syntax.Prog.StartCond`

**Verdict: FAITHFUL**

Evidence SHA-256: `68787e70e7334b78cb044a4ab62ac4ba75e37d5a8085dc06b69269dcadd0cf80`

Leading assertions OR the low eight argument bits across interleaved capture instructions. An explicit fail overrides accumulated flags with 255. An invalid next instruction gives a bounds panic, and a cycle in the unvisited part of the graph has no effect. Reachable nonterminating walks are outside scope.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean passed all 65,336 seeded and boundary rows. Eighteen independent literal rows passed and rejected eighteen altered results.
