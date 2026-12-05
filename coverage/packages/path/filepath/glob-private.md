# Independent review of `path/filepath.glob`

**Verdict: FAITHFUL**

## Current revalidation

The source uses sorted available names, carries forward the existing result and returns a partial result on a pattern error. The local comparison uses supplied directory outcomes and exact native fixtures. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `7df84a8a0e4edb08d34b5c87d1ba77e3da273988f44f2215d060e595087342e2`

Previous evidence digest `a6c2f38060519ca8af6b3fab7c386e2f775f323992ef9ab71242fad755c1c9f0`.

## Independent review, 2026-11-28

The private Go helper preserves accumulated matches on failed stat or open, sorts the available raw names, and stops at the first encountered pattern error while retaining earlier results. Lean models those branches and supplied directory observations. The differential matched 264 boundaries and 60,000 modeled observations and seven native fixtures. The strengthened control passed eight model and seven native fixtures. Losing the existing accumulator, skipping sorting and eagerly validating the pattern fail two, one and four model cases.

The differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. Alternate platform observations used the recorded model profiles.

The preceding evidence digest was `4c77f21a930bc4e10113ec93339c61d8a9bacc4da09c56db40099be34121b7fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce827f9efba3ccfbe39b30a2c96a8289d6c24849a9b35f6b14f3b864361e2c85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ac1a5501749b7c111c8c3d25533df505e8dd8aa4e99ae3426b81500e1f1a93e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef1def0d7fee3f9b91290cc97b554262dab0f170855766c2f134b27acba33539`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43c8ffc7484f6e803986e8465f828fc69ecb0d099016df7ec9db47095b8db20e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d61672ee50627738ef3a71688bfa13dcba124c4aa9afac42282ea710947b26d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d2645cb181dfd1b8822836ed8063822265648f070559229e21f33b3ef97f80b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8df1916c1cc3a093bf739dd4b09c4836d38a311a823c53eff767d781708dd3a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f1b6b6a6f40456b99cbe79744db36b4aa396ca23f60c95bc2cf8fbd8da121f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f024e4899b3ab265a4687dc6725e47b224528734a53ee8528696b070baff867`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f32f6f5e57489dcfa1c946502d062556a631e2d4cbea44fa12255405c08368a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de5ebe22571ce027fd5916558f47457e332afde46a51be208f4135681e05f6ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11b992d0b7c387b7d572b2eeebe0237ba18c07751a3aa045e23d18cbd0b78db5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `353cf75cedfa8391840e6e73c3609a97dddbeff04b429701f93d033d6cd5d800`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e023075c06bc4d067a135887e3830d5ab24a8c77f9e7d4230f59e3f2a835c5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4025dc923fb9a4a23b570dc282dcc21e731fce16c77fb7ed6f66fbb74180eaa0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56d79ba11b42f9fbfadff0d5cb0fe890a6d7a2e6d80078d5554ab058acf0656b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `649010d5d51c52994b487dec1279c6a9a84d61ad5b04d9bf076a0a644090b83d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e0d71712a6c2c29fa18bedcd3c322c2c6049a6b0c15de095be6ec596110be21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c811ab20a7a0f2e28389ed0f86f92d50c4bdc26b931dc674d79ec0a1becab295`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ed20c416bb73d9320062c0dde6dbc7bce563e24762c32cd1e5582a62595558b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ad9d9766436e2aa85d38b01ae0438f18307f6f3b972112ee4c7e331cd6e1bcc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56e02ce494c69cf4d4499fbad457ff1968dcda290d39ebb729a8c95060e80e9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aaff81cd75ff35deada4e925d11ab21956b7fde5f5360836b66e9c1692017a69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34eaee9fbf323a6a29badcf734729713a7b86ca90d3050f91c3dd5ae35e3f005`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `355aad08f5bbfd25e9f26d1ee6c53af34e8fc4f539b17c638605976a1a701768`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60af0254bbbb6460ad3abb8498ec18c99fa1f222063cf47b7dd14537e811e58c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11989d2baa1a92c3dced61640039ccf9bf3b0525a452f6385dc347ef19d4314f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe421e2082313bfbe5f7886dd9610c7986ac22c2a01410e107dcc6d7565656ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18bbda7afabcc4e2748b8e33464170ce15ef47f4784d387c9f94de6039fb6af7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44b9da6161aa97ba1bf1d52b48c193e3b03f64d02d4247032e81b43508054f7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dce2e6c98f69eb07744349fbb0b601420ab5111144732d5bc42596a397cd3e15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b78862e6dcffe8afd0904616100f124e744c50b6b502f6ac3f433254683a2152`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac265ad164e2a5d3c2f19a8be020979fffe8090d6007aa9eb867a60f89c9e41c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f480f1606802c9d92c6574d62a4a34660fc92d7de46256943b7c2723a66d4bf4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30ef540dbc9f83392920d1fbe46a31b47a63373bef3a8fc1409564bd31c11296`.

Reviewed cee927b against Go 1.27.0. The private helper returns the incoming collection on stat errors, non-directory paths, or open errors. Once open, it ignores the read error and processes the available names, whether the read completed or returned partial names. It sorts names by raw bytes before matching. The first Match error returns the current collection and ErrBadPattern. The retained collection can include matches supplied by the caller before this directory was visited. The deferred close has no effect on the return value.

The runnable control checks eight fixed model outcomes and reruns seven native fixtures. It distinguishes eager pattern validation from checking only after reaching a name, including a malformed later chunk that a name mismatch can avoid. It checks preserving a supplied collection on syntax error, preserving nil versus allocated empty collections, and appending sorted joined results. An eager validation alternative disagrees with open failure, empty directory, and an early name mismatch.

The complete replay passed 264 boundaries and 60,000 simulated outcomes using seeds 17, 2718 and 65537. Native tests exercise real directories, missing paths and regular files, and compare ErrBadPattern by identity. Partial reads and open failure are represented by supplied observations. Native partial-read or close-error injection, native Windows and Plan 9, and backing allocation remain outside the verified scope.

Run the reviewer control from the repository root after building the Lean executable.

```sh
GOTOOLCHAIN=go1.27.0 go run difftest/path/filepath/glob-private/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
