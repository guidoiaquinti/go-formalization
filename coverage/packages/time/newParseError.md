# Independent review of `time.newParseError`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ZoneUtilities.lean) · [Comparison](../../../difftest/time/zone-utilities/check.go)

Evidence SHA-256: `133a4dffaace1c4fe4a24eaeee40fae5f3bb8a73c78303db05346363f28e5de4`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c0833789e5f8af4c6a988a47addcfdd68f0f3a893e753bd78c669236cf54531`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47870ac053d527a1b20af47fcf5fcf6cc76573fdfe19da0bff437da6fcd5427c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bb4cf2954786cf9f1dcf39804701606ac66f59981d6600414a7a5e0135e0289`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22788d9dd495b1e1d0f8b259d0296b17168b652e8e8a8237c92a95a17ef38779`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ce1c827a410f4faaca66748d2d16086f0e443d641971408465605759c3a5ffa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d99626a606fd622b96def4fd27b7b77502faee8dfaaec90309859bc449f0d976`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f20d7d4a9819a1e128d109bac1d2ed0d1d6624effe741ee6d96238bc3486f41b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f40c86d7da7dc98ab788567cf0bfc94e0f60de40c19ad37628af5d38bed32ee2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4302a7e735e63f6241ab39fec4433f403dbb0f0dea0da4640957248f8a856dd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0466ba98a82f93912767751c5be82d3d94deb32f725893508ec93d43ac8182d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f17e10801742cc7f96903869cd9b379c76a97faf71fa4df412840eb1462b751`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74961ecf3b362724de66aa2f969b8555f31ebc51ad347ef6544e563e82d60ee0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a22b51c988dddafab963001a3fa5094e477612dfc285e6a7b0045f39336d12b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `356b8f2836434a45a7883322f5faecb6e5cfbe630e8335b7c02085c9ef54b8e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75b6a72b01c7c0b995c5f1b801092325b67c8606bea8b38ff70968308fcb7652`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34e54214effc7b38f302ed9278a464e47fc5cd13f632ed4917b16ca610b9a5ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6ae1bfc6816b2121a65b95215e13b2ed8cd91e5e4105ba533894157f41095ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c777e7a7cb63770cc5a1fd467d120a7d6b635ee8550bd087965d6a5b5a78a752`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12ac52bf841d590d61bd94f3d44563ee10e1add34e3555dc3b788c394a0be98c`.

The source clones only Value and ValueElem. The controls give all five fields the same byte string and distinguish copied backing from retained backing, then separately exercise empty fields and fresh receiver identity.

I inspected Go 1.27.0's pinned `src/time/zoneinfo_read.go` and `format.go`, then replayed `go run ./difftest/time/zone-utilities` on darwin/arm64. Pinned Go and Lean agreed on 1,000 fixed and 60,000 sampled cases using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/time/zone-utilities/review` checks four fixed Go/Lean observations and rejects six mutants across the batch. This evidence concerns in-memory zone fields, exact raw bytes, fresh ParseError identity and nonempty string backing.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model preserves all field bytes, and native identity controls check cloning only the value and value element. The direct control distinguishes reusing those nonempty strings and copying other fields. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 1,000 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `9d6fd221d3da2e4d09364835dc17514d4f3267aecccaa2fe41e2603b57efdb61`.
