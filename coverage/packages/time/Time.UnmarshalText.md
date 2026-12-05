# Independent review of `time.Time.UnmarshalText`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/RFC3339Unmarshal.lean) · [Comparison](../../../difftest/time/rfc3339-unmarshal/check.go)

Evidence SHA-256: `c1dbddfb8446e70a3dab635a66dfe4d4f18603bf3bbfc3e80f9a91e2c0fb23af`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc5c85668170ad257462738f905430ebce419f65fd3bdb5dd3f65fe781b5f2fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d60cdf6b2c17ee499ccdb7bde4f4a0fdc656fa34ddaf596f8c3ac17ea650ac06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83b73b9633a25a644a9ce94f0971f866a48d030a0d0e869c0f45d35533ff7d96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af656c6937ec300df14f008c72dbc0d7fa13701853d795be754af06f5c87be3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd2653865d36c6b71b56c69c580a736944fe9b85cb3993e0076cd1d7d3838e01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cce48c9eac32e8cf10d60038c92a2cdae58c53194320ab9d27c8a674c6b6ea9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `933543d3973259ae25db1e4323014fe969fff273730eb0b74a0021c35bb0b5a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abd5e20133811f90e15cabd42885e5f6a5b210975fe43caf9dcdb19189db7a9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41816150feecbf2665f1eb734b98c9d3d2bafc58184ad4cf990dd3d799a1f06e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f28ff54ea2839307ffea45cf17e1ae2542017df9378be7886fe22f67983a5c2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff13843d90d393cc5bf42dc436876b348977a45aecb9f9692dd0d6b6942cc2ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8beaae0f6e06adad8658d5ceb0169ef7511f8cb2d3b1e252dd617afccc0c010f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25a79a81944d6a4f3b6a2a22aa86067d03e03495bbd4ed5ee2485560a7e31934`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39f04726a08a54b30492ad479f46a8553a691f30f2f0f95a3d34e9b04526563f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fac7ed507d1eb7132fb2826f4129a37d653f93935c4bef7432be602dc450b23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `037e3f1ab6e17e39d4dc0391b115a6b95de74aba1462770287a076031cc6c009`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57eeb642b3ccce591ba261685470478a7dba0aee1313a14a91d8c5f7b96b6bcb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8df7c2ee53a96cffe81db026e018b45bba7e267aea2db88abd719db2e4ebf591`.

The parser result is assigned to the receiver even on error. The control starts with a nonzero receiver and checks exact zero state and ParseError text on empty input; successful numeric-zone input retains the configured fixed Local identity when offsets match.

I inspected Go 1.27.0's pinned `src/time/format_rfc3339.go` and `time.go`, then replayed `go run ./difftest/time/rfc3339-unmarshal` on darwin/arm64. Pinned Go and Lean agreed on 3,155 fixed and 60,000 sampled cases using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/time/rfc3339-unmarshal/review` checks seven literal Go and Lean observations and rejects five mutants across the batch. The evidence covers canonical RFC 3339 text, the empty-input fallback failure, and the stated JSON envelopes. Error comparison observes the class and exact message. General layout parsing and accepted alternate spellings remain outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The wrapper stores the parse result even on error. The native control checks zero receiver state after parsing failure. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 3,155 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `ca6a1cc01e4f5ba4c2b95e4849218ad16d57f060704b2e08c83554961bd8539a`.
