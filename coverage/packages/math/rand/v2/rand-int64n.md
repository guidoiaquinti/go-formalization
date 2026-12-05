# Independent review of `math/rand/v2.Rand.Int64N`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/Bounded.lean) · [Comparison](../../../../../difftest/math/rand/v2/bounded/check.go)

Evidence SHA-256: `2b4b9e6ceb270e24a86e03d61d069e74d05a8f8d47975f8b1180c978d02daa00`

## Independent review, 2026-11-28

The Go receiver validates the signed int64 bound before converting it. Lean's signed-width check and zero theorem match its ordered argument check and it preserves reduction draws on success. The comparison covers 1,536 boundaries and 60,000 sampled states. The shared controls distinguish accepting the first rejected draw, retrying a draw exactly on threshold, and miscounting a source panic. They also distinguish failing to validate a zero bound before pulling the source.

The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `f430939ab4967d70d1cd24550e03c2c264c5cb27ae20f8d0b9ac119e453c8b35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `962ca5b6a65810aaa481e1fc15674fe995c6cc08bd4b236b8b3bd6e28f87f547`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e025f944918ad0cd566de196e57094faba6a3cf82b8464c880bf43951bab938d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23b544e269dce0db1c390b665f29aaaa0cda13fbf3cf799e6a7cce64a6dd2474`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e96874775ab293f115914bf11c7cdcec32d695ceb5a7ffd30a1dce4bbfc8e7d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8608be82a2b59457900d34cc96f4c50667c4dce648664c89a7bae19b38ebb8e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `678abd4c0d11bc5ef50badee1f580d8cc94e1f47c6d5c7c904fd9fcfaefbb942`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38fa9541e3a0b5a89bb7b6a4fb6b88121d7c6ed94ed0e89f0ae45a235b04b8d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `972c1f9044d23e0acf6f01169bbd7fc213e9cb2a1ca0b8a3267790d0d1312986`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78c97a6986a27b81c87c4cbeb24f69596ef7ffbd6c142951b02159511f78167d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e3ef20f14d95ba0d36595621287ab56424739c0aec67b159b986062880c5690`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `742bbb372d530d730ecaa32cbf8a412e46f3d47315c11f68be861977299b65c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a648e8e0543484dd06da79b2e833579da75107d9bb802aab091ad1a7476e315`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f34784c589c7bf0860b872c683d8a05bec40069b89b637c6bc3cc9b2dd9fa81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1f859cc5f099cfe0b3f54a932401a4e4ebd1a6439154b894444ec2c36efca6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d347b2c194095e78f33990e76ff8a904f78379e7e35ada6093b226a428e12d9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8626840ed375de0384ab5fbe1def1113b4cee571662c780c471d06188da06fa4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7669813c9ebec2e6f817bb2725c6e51deb1a6bc02a43fe9964b22e0b5beba025`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `130d9d58efefff4d2076be5bf3c85fdf3b1cd8249c76fc34e748a86d17c34df7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `621ca28086dbe3c145865a884729a29e51f75a36f5d644e3fa6e602cb70de75c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fac864c1d9063f9bbf21f39bc2947846abe293ae63cc16c4669b6ab8d06e937`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0bcaceaeb0b7440074e34b0a80e8c8df241e451267db1159ac59c77c3bb50dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e6b762153cacbef4dcdd551336cc2e7f6c9849955bb5881ef8422b524ea5949`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0827c636412b4681441aaa9f7af72a078ea824438d1ae78d951f82cebf69ccbf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11f28fbbebb689ce17a235b6e0ad8c47025520c7a693280472be2dae05de6f79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6cb68a3976ac0fe414d18cfe55830164f115f294040cda3d1d1dcbfbc30bcf2`.

Signed zero and negative bounds panic with the method-specific text before drawing. A positive bound uses the modeled rejection and scaling path. Pinned Go, Lean and an independent big-integer oracle agreed on 61,536 author cases per native instantiation at seeds 17, 2718 and 65537. [Model](../../../../lean/GoLean/Math/RandV2/Bounded.lean) · [Comparison](../../../../difftest/math/rand/v2/bounded/check.go)

Eight independent native and Lean fixtures passed. The shared control rejects skipping rejection, rejecting at equality, undercounting the exhausting draw, and treating checked zero as a valid one-draw bound. The review used native 64-bit Go. [Reviewer control](../../../../difftest/math/rand/v2/bounded/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
