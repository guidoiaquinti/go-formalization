# Independent review of `regexp/syntax.Prog.Prefix`

**Verdict: FAITHFUL**

Evidence SHA-256: `f180e16cd24b3d848ee62315545e1431b0ffb82d92f684d0441f922149430fa3`

The prefix stops at folded and multi-rune instructions and at a literal Unicode replacement rune. An invalid scalar is emitted instead as replacement bytes, and U+10000 emits exact four-byte UTF-8. Completion depends on the next instruction being InstMatch. A backward edge on an already stopping instruction and an unreachable no-op cycle are exercised; nonterminating reachable walks are outside scope.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean passed all 65,336 seeded and boundary rows. Eighteen independent literal rows passed and rejected eighteen altered results.
