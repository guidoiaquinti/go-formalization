# Independent review of `go/constant.int64Val.Kind`

**Verdict: FAITHFUL**

The method returns Int for each signed word. Both signed endpoints, zero, and signs were exercised; the registered theorem gives the fixed code.

The scope covers initialized numeric values and finite acyclic complex structures. Big-number magnitude and numeric construction details are abstracted. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 147 fixed and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Six independent literal controls and a native signed-zero and panic-order fixture passed. Replacing signed OR with a maximum gives +1 for a negative and a positive component and fails the mixed-sign controls.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/go/constant/numeric-sign/review
```

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/NumericSign.lean) · [Comparison](../../../../difftest/go/constant/numeric-sign/check.go)

Evidence SHA-256: `6cea808b4dfb2c57f3a854fb4406c886750489e319945b89e77408cbc0c035f7`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `9a84f2df222da1ab2d099078a22a6e55fdf1339f1457dafcfaf6c4fa314e212d`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `a5581a7b11edbaecf1e5860b1ad3af173d3331396533f21c80311e33e32c1055`.

The compact integer kind is the fixed Int code regardless of its signed input. The overlay calls the concrete method and observes the same code as Lean.

The current replay passed 147 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 6 fixed reviewer fixtures passed against Go and Lean. Returning Unknown failed the zero fixture.

Previous fingerprint `74e5c10cf9735585bc4ac926ffdc7bc12eaea5f31d59bcf8aa9cf7220311a931`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bdd7afdb692a46e0c2e0d02aa0defe3f5a55b5da9b56e3474acb26cb17ea1b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47db1a6518418f8052fa88a47ae86cfc27c000a6423f95377c76d392dd4df2f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11c8d6d1c6ce5d2dabd2cd4289d86162707d22e85b99affda2b08acf711fabce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fb50a00881009aa0677966c2c215ac4ed76de7e0b395c67a504a43c83b55d71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7a1f693d4e581ce0146af706d5ed003e54c961db5973f368e21b5fa9b7a987e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cf3d9bf46cba0fb2809dfd34c4b55e14da47a803e6995b1486f75e22e4c995d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `052e1786bee4b4e8c94e14d541365bb071af6ef1292c81e6e2df25a2d51b379d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7dc54cc3e7b17b75c83d503039dc6542a22650c30410798d78003d9fe1070c68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f9083f3f0a0c584e9bb55c618b00767b093c38260a00eb79069e7fc894183ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3ed623f403fcc78d6e796942b9220990f682fd8d988f6dd9731754618ab386f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cba718089a38ae132e2887aec43d927be180020ff9404b1562a07e0f76f497c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ec51f2cc3d57c81b303fe18b0a55d73db162e4610b8128f32e54394477f6e7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8296921a0222054e594382ca8023ce792b1c1c3f6f1588d48b958b82a1ddb95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12c55ab9bc6835885ff8b5084185805fa423a048d7610047221af1e2da130e8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c25ff5b531f40844eed75c1c260c57a07da4c4d2263770beff4936844372a555`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb41b6175df535f73bc555c08c99fcabe5b07073d0e8bc5623f5ed1db303c5c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03e7e2b519c9159fa9459a93d699c064dc4b3d2f3b56d7e689b190c4b5b8c959`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `756097f129c53e9746ec2b07a0d86371a5432426cda68d456fe77393aaf46be8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0eaed00cef6e977d9db9962055b774f1a47d3061e171bedf923f32b1996e76f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b1497248facc0dcf9d1ec1e508c97ff8033a11ce38bcf3b6401a878af894819`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34b002f3e779efbfa430ed53988d630e6f7dee018b287547906a30f73ec1f00b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fb051b17eed7dc64a808298360cf4e54a8f6df4a035aab5f7824604817fdfce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f96fe94a41ced9413dfbe6f173f0b875915d191e5aba4a08d1ca8d21fb8ec2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a16ea582182eb210c48dc6d194010af19038d678c68cadbe7495ba042ba0d187`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37ea7e9a67b18b65497dd17e2bfba293927fb9b5578eda4959731b7846155aef`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
