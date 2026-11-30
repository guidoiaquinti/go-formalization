# Independent review of `cmd/compile/internal/types.Type.HasShape`

**Verdict: FAITHFUL**

The getter reads bit 5 and leaves the underlying flag word intact. Reading the next bit instead changes two fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed all 512 word and replacement scenarios and four independently derived literal fixtures. The scoped Lean kernel audit passed for all fourteen registered theorem pairs. The restored executable passed after the injected faults.

The model concerns stored bits on a nonnil in-memory receiver. Native also checks preservation of kind. Downstream compiler behavior and caller-maintained invariants are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/type-flags/review
```
Evidence SHA-256: `a5f0b6f2c5c84e7d211611d79d41a5ddbbbc36d3b1f7d938e0afbcc5708b0832`

A getter that tests the whole word fails on the fixed word whose unrelated high bit is set. The four fixed controls matched Go and Lean and rejected fourteen declaration-specific alternatives. The exhaustive 512 finite read and update scenarios per declaration also passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `4b08e9a616927aab2d7e88bf5b4c9ba0a03c6ab19387026b3f3523e366a3178e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `942d9788bda44ebe70e9df4160445c5340bae7281428de7084c97a03a35f69ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a382b3682cc7804bbd8e2e9a0f76e92c55929bae4e54f904fc01c263eef0c9e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e7a160d8a1f79333d0b1a4f9c58c2376d1cc183dcc8bd34742b53b6a1faccdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f30af09684bf64ae52d51c97a2a7fca10484a13276a184b3d1403a2f1026fc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `074ce10e5a259b1de8f41abd6882a0f96528adde6aef65ebe42660f46d07e39a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fe6884560beb12035c584cdac34260c96839156ed05db5596c2d46243ef5418`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88e82542c8a30015589b560ec41fac5f89854963e457ef75808f97649a79fa48`.
