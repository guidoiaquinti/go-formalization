# Independent review of `cmd/compile/internal/types.Type.IsFullyInstantiated`

**Verdict: FAITHFUL**

The getter reads bit 6 and leaves the underlying flag word intact. Reading the next bit instead changes two fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed all 512 word and replacement scenarios and four independently derived literal fixtures. The scoped Lean kernel audit passed for all fourteen registered theorem pairs. The restored executable passed after the injected faults.

The model concerns stored bits on a nonnil in-memory receiver. Native also checks preservation of kind. Downstream compiler behavior and caller-maintained invariants are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/type-flags/review
```
Evidence SHA-256: `43029d32f085598f8e08a14c6cdf2e2605f4c098c77eef0c14d99c007c5b23f1`

A getter that tests the whole word fails on the fixed word whose unrelated high bit is set. The four fixed controls matched Go and Lean and rejected fourteen declaration-specific alternatives. The exhaustive 512 finite read and update scenarios per declaration also passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `5b3ba6725d54160ae382f172fc6e19395f49ec30179f9e37f3a6c3e9c1e776f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8567b56d215f9a7841e819490dbe7b73eb62895ce86da2d2b7b5e0d6adcd3fdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0e63ca12ae5814595d082f4ccd69529538a7f41e87105fe408535e868a51fce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d58b93f78a6994a33cbb96666d35fb8aae972a884e70b80dc74039bb48a329c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f54701eb54c7a47f6f0ee23c8ffe90cca99cb8bf373580db6893dcab6d37b63e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6451ae90e4bbc5e9a86cd52e043611934128312e77822e22ddc56a65f9e315ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1357a6877f6a79d0bfd47e0c93cf90649ca12d41f6de1a364864cff981a99962`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb5bb9f0c86ed5de9a2734137dfcc4b1aab06a9c58262ba4a3cf54c143a41dfd`.
