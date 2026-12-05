# Independent review of `math/rand/v2.Rand.Int32`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/Word.lean) · [Comparison](../../../../../difftest/math/rand/v2/word/check.go)

Evidence SHA-256: `dbf1c8b7546a02e1900e6ebca8cff43794ed12328e6eca27b6a113f770688217`

## Independent review, 2026-11-28

The pinned method shifts a single uint64 source word right by 33 before converting to int32. Lean proves the equivalent high 31-bit interval and carries panic/pull outcomes. Taking the low 31 bits fails 62 of 69 controls.

The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The comparison checked 1,536 boundaries and 60,000 samples. Sampled cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `2058a2c47fd91525d83c21be785947c38a914b5d74baafac3d244698fed44922`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d854520e3536afb1007495fb62a36cf90e682ae802fa4fecd4190d94b65412c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99a7dafee8db88017ae55436df16678f1abebfe42bdc8c21835804c4e3b41495`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `405cb3e4873efc1082177b312f780ac83a62aa1f5221ad99a25d919838dc5a69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee9bd1fb0b99645003fe2735cab17ed4cfcdb852262e0dcf6d91f3627b2efbf3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a78c9ac6955b2ade120fab5a3d9c8675dc2b6995b849f2d89a1b19bbeb411e4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c42bbe3b4a3233f75b548ccfb83510fce3cf0bf15b0bce66f8b15e847cead776`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e93ffccaa50700d1fc426ad4a77806794f8154ccaa1f7c69f8fdc1d514e50f32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ae0e4f03c4ea9b82f6bb319ac601773a36a7805b22ea8f14bb42744a4a1bec8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2ba26df27a12ef7de716045e129e437040dd2ad95114dae598b2a0da20a109d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37c7865ea4ec148e439e75bd56b750b1c19210469312a6ee7037fb08f18970db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `481bd2ca8781fd3f1651955ddf1d6510859721bc00a101c08d75f8d9c2a8a930`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `708b6eac018531f90d6e19f3a73f899f977ef0e046c216b521f5535e341d4fe1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57a8e1f019e4fd4105b7b723290979239df025249989aed85e37e19f26fbe113`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fcb0346691831d73e0f937cb9490a947f47fcfa043860555d08b9b1caced41fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48cb1b9b2b2bb0c74fcfa3f183b699543a4de56ea4dfc377f6467c3f3f7e202e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8294649dd46a6204056591e20edbcd9fdcb60ba12a81ef49088ca2bc3f5d8df0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13c815f4fa3a603746db4e837dccec6048792ead873c669d7f78226611969e0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a77a5a8937dbfe6e1a0a60fe08cfa24a7b1a7a57828918b4198da7fa6967fce3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8233c5a06ed567f7087732c75146aafbf97a9e67238ae7858293a39269f2deac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb0be3395f2bf6475fe8a4c60087da37b6bbc7090b162e1f025cfa388ff1d879`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `465a83faf08dbd031f867762bae72953623fb3a24033665160ba8f48e61c6dd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8b6bc0a854b22686ddf01bdc63c5e1138991cdba1bef2fdf4da2bd12fdf2a92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcb3f9460b5c4cadd07d8e4745060046ecf06c5fd07f327246f8d5625eb6deed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `376af01b88f4abdfcfc1fc03ea886381c185b88fdf6b95e5aecd261802c7fdd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa68cdc702f625de4911baa0ecdda3f5632ba17e2f49a0d6e2560e5fad55688f`.

One draw uses bits 33 through 63. Substituting the low 31-bit interval failed 62 basis cases. The native controls verified the identical source panic object after exactly one pull and nil dereference without a pull for nil source and receiver. All 61,536 author cases and 69 independent native and Lean cases passed. The author seeds were 17, 2718 and 65537. The reviewer control includes zero, all ones, and all 64 one-hot words. [Model](../../../../lean/GoLean/Math/RandV2/Word.lean) · [Comparison](../../../../difftest/math/rand/v2/word/check.go)

Native 32-bit execution and arbitrary callback effects are outside the review scope. [Reviewer control](../../../../difftest/math/rand/v2/word/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
