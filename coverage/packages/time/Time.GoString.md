# Independent review of `time.Time.GoString`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/DebugStrings.lean) · [Comparison](../../../difftest/time/debug-strings/check.go)

Evidence SHA-256: `d11b765f0264f4cb53ad3d21938b26acfe2e3b439dc0877d79b12018d8a8d236`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b71858237d64571228cb8033df2c58b60d0aaedc3a27add1ac39702a913a7c97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `497895becb9161bf816190ac2f512894982796c01e92199a6a0f0d87c5f77fbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e678788af3f3fec3518822eeb15c4c7ac8cab6075b77e612229ffab250cd772`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68bc18b22e78e625791c3197f5bd808fdf07541554f4f66ed1b42f0e47acea71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0a14db1628cd2bba6db8e2fa500c8055fd6ab5b758013bfbc05e242857f2591`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0a0b3915deedf141579b62a8b9dd615d1917d2382a689564cf4e6817fe93991`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dd0cd81ed47f07525b231cbab2ffb76df4e3f43c90d412b02838ae7fc08f408`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9992bda7e280c93e2cb5b040757162ad752c9e53707fbf0d240277cbe45bb89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60372cf3d3982e296e0b694414eb709f44bdc4d45b3f81dccc4731c67d858aa7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6211d16e2914210fbdd03f5e392a084b7c12b94744dce8b87b38f6cb05d24d99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `180f7721414ec390d609d719a7c5083643cde4f1757bbff6d8d6a036893ca7b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e38647af72f8c74c30b30766c1ece99bcf4ecef26dfed0064e5fc302dae186a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5553ee374406fe6ce18a1449c8578d1bb0223d62196ac04ab85dcc3f8e15b77a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3b0908a4b8ce5dfa27c804ec369eb816406ce882b05ce526cfa334038268973`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `839554e153db1dd9fd9d04639a557eb3ada10283b9a3d9ae55bb7a2dc7819300`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `602eeaf059f9d8e33dea127dfe275e2eed7f272433f499e501c4e1a2ec79121a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67a3b031d8d539868f816f1bb281148f2b612cb6041e19156fa2a99a7989fe0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cf84467d6eab192580a2c213b197eb36a046b456c164d2a665542fe13858ee3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1662561793268b537619d3e37fb8ff66e1086db01238b4fe27bba5e9bb62def`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e126e374802307309687558a67b6986ce0bd5b85a967673a87de1ef878ba7919`.

The date debug form names the ordinary Go month constant and selects the location spelling by identity. The custom location renders the quoted name with the pinned time quoting rules, escaping malformed, control and non-ASCII bytes and preserving UTC and Local names. The source intentionally uses the textual time.Location form for custom locations.

I inspected pinned Go 1.27.0's `src/time/format.go` and replayed `go run ./difftest/time/debug-strings` on darwin/arm64. Pinned native Go and Lean agreed on 2,940 fixed and 60,000 sampled rows using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/time/debug-strings/review` checks seven independent literal observations and rejects five output mutants across the batch. The evidence covers valid stored nanoseconds, resolved fixed zones and deterministic native Local identity. Arbitrary layouts and environment-dependent location initialization are outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The debug representation emits civil fields, raw nanoseconds, and distinguishes UTC, Local and quoted custom location names by identity. Independent controls include malformed location-name bytes. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,940 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `e06da8bb9376b186478013ed4ee76dc718504bc6c42d6d2fc0f68607e5ecf133`.
