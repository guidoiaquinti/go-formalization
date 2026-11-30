# Independent review of `cmd/compile/internal/ir.miniExpr.PtrInit`

**Verdict: FAITHFUL**

The pinned pointers are exactly the addresses of the receiver fields. Reading through the pointer observes the old header and writing replaces it with the new header while preserving the operation tag. Writing the previous header changes all five fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 63,480 deterministic cases per declaration and five independently derived literal fixtures. All six registered theorem pairs passed the scoped Lean kernel audit. The temporary fault build failed as described above and the restored driver passed again.

Scope is one valid exclusively accessed receiver, preserving initializer slice metadata. Native verifies the field address and exact backing when capacity is positive. Lean uses an opaque backing token and identifies the field relative to the receiver. Element contents and cross-receiver pointer relations are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/mini-init/review
```
Evidence SHA-256: `3495539ae923ec3e499636198647ef78e2ea3ac11884bab8cf4182a6f87d453b`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a1ebc9a5f764c9819b1adefad79b90cf66d38cf948e68b370cba13a5f5c1e239`.

I independently replayed 3,480 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `8ae929314dba5b0ebf45fdf0f41587e0e8bf0818eabd60c357e8de7562b6a1c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `839acedea444c18b1b7305286f90c6e2620d408e311b7abc916875c8d40b3b74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `469679b9505066236ef77e2af8e21928f70ac5fbf1c14e40f351dcc5297e84a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7993eb1c14d4f40de8ac622854384e90055a2da3275655ab6c3d4ad51dcc91b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08401515c710e6605ac2b2206e338b8d547cda8d74743bb0a33165bd591bccec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c47345ffc6c1226f8531bd561f862054c170b344fbcac934ec2baa994d7f23b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `770c5594c34c275f28fd13e013542b325eb1f721fe5755d00085e053cde9ae08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `926deab22af4a56337f8520597c968e18305915a5c572c182ce2ed554339127f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `992e345dc4daf7dd160d1cb7fd282dd1afe26197eb430077b566736929bdb2e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `330a3804ba16b5463ba8b01ee839e2f034a5fdcbb019f76bc147be8de5b3f9b1`.
