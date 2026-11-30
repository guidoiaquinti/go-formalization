# Independent review of `cmd/compile/internal/types.Type.IsShape`

**Verdict: FAITHFUL**

The getter reads bit 4 and leaves the underlying flag word intact. Reading the next bit instead changes two fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed all 512 word and replacement scenarios and four independently derived literal fixtures. The scoped Lean kernel audit passed for all fourteen registered theorem pairs. The restored executable passed after the injected faults.

The model concerns stored bits on a nonnil in-memory receiver. Native also checks preservation of kind. Downstream compiler behavior and caller-maintained invariants are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/type-flags/review
```
Evidence SHA-256: `c426f6ae3b70a5a10c02ebc231e26a5674a93608f3f62ea570f289adbf5a5dd5`

A getter that tests the whole word fails on the fixed word whose unrelated high bit is set. The four fixed controls matched Go and Lean and rejected fourteen declaration-specific alternatives. The exhaustive 512 finite read and update scenarios per declaration also passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `cfc409985b07cd51884b470b5693a31ce3d05486742b0a458c2faa54623dc8d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cc8116d727669c8ca6c98b6c23d001ee6304a84f0bd2d1bffe325d6eab74700`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb6da72e8596309df49838dd86c3363fa243096c8b6cdc33209588d1d9bb39ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae8bb25cd967e54a9732e8f0db4cc333190c27ef1b51ba787709b1fc8afc9662`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `461260f5991297b7a65fc51c96a53be7b62e6443e4b5ed6e4ba61b49b3458286`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfe2f75e467a38c5f7bd5c0b8489e698194f1088d69ba15f48ff94555ceb412a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65932b28692784a1ecea2830c2c62b92a3e30fb11a46eae24c21d9a5d6414cee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3b024a3f09be110c40a451f2f19016fdbeb69e7f45f7572497af696b594db88`.
