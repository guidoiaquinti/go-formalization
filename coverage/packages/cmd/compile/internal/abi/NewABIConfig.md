# Independent review of `cmd/compile/internal/abi.NewABIConfig`

**Verdict: FAITHFUL**

Reviewed author commit `43af242` against pinned Go 1.27.0. The distinct register counts detect assignment to the wrong fields. The native control also checks two separate allocations with identical fields. The scoped Lean equation passed the kernel axiom audit.

Pinned Go and Lean agree on 1,620 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Three independent literal fixtures reject fifteen incorrect observations across the twelve declarations. The scope covers initialized and bounded metadata, assigned offsets and the registered alignments.

Run the [reviewer control](../../../../../../difftest/cmd/compile/abi-metadata/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/abi-metadata/review`.
Evidence SHA-256: `553e61dc27e14ecdfd8b7d043749811eed490f0f0fddbe52f31c12733f84769d`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9b702d79286a23e39d27b5695f696da1ee7907e317ee3e16c300c524c115bba7`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `fd6277ab2a515a467ef1ed98e700739234f3e43b51211321decb26fa7cba41ee`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f24678dc1564a12188546d18534f4a3138482ef6cd0a4e216224ac0d6771cb99`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2f2917ae6f86c9a995f7617031ac369b30131d4bfcc75d19fbd9a4ab61aa8cf5`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a4f3556f7ab8b657584993df1d0afb486602962bf185a2484c31ca1a7de945dc`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1834b41e7b361bc5535b862d42bb86f0dd6704efdaab68a987a20bf28765324d`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `fdfeaa44fa576b48b17b1872f89721b58140ef14fde94985d172f1e4a8d213df`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `3750f2d1f8428c4501b44e3559bdb15506d7017eeb21eba16eba696b90041818`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `1fb31eb091a42c24618c969be9a7a038416ef795960a09d3c6a54e89fd435efb`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `9d5feb1079a99f5e0409b2121dd8588dc980fc8c8c8cd6c2cbd22e03e192714d`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `1771fd5f7ae571d5b5ee855008630b878ff7139ca88b4a1f8ef238fba0e8f33d`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `5f07ff293e75990cf983b07bfbf7507fc6ee997f63ad0267a0c70ed1cecbc1b0`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `486223b9d521c046b41352bd8ad5664d975dabd383420c1c931f6a1370082780`.

The constructor preserves both register counts and the signed locals offset, and widens the uint8 ABI identifier without sign extension.

Pinned Go 1.27.0 and Lean agreed with the independent oracle on 1,620 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64. The shared control passed 3 fixed inputs and rejected 15 incorrect observations across the declarations it exercises.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a26531949ef0be59bd2373cbc5e58cd1596152f04f0d5ef1ab0835e634e0abe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e7c3b39410b81ad370a4de4c40bc0db954525bec1ac8db121a308dd4e85222a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac1736a31df4de00794a5b0b1136ec31fddd01d74cf17f184323f30d8434b026`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb2bfb9c2e87bc60d72aada2faa1916a9e0c0347d4745aca9b5e5745135bf147`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c496a07f6d3e779d5cd50a1b9e7d7c7da1a78a745be6ab2648de0ce6448a3e2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2eff0b98eea7f7b7a999b1fb096df4c27c2df5f92f099fee6c8e17df2dca6097`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe270ac43d5085561ab8ad5aa1d3e7a184eb935ce116e9fa92b7b1cff0837750`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f280d4db41f5cb36932e105ec315ff8726a3210181124c6804e07205891ddb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bea7ad7b02e752bd0d7e425cf72467334e6677d105a8af4f7545531cc3bebb7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0bd58e6c97d73b9cb1ff2a1b45c049971b1fce96cad642876edcb155ebdbf0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d7ef41e389d97e7f136305ddd9a75ad9297ef1d889b5c58a671246729198607`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d9c0a9d7b012980f8a943a83063b78fda05edc27658e018a011397ae324261e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e279e471fc585ef5ca00d6eeb80617a5748593494be7e50cfc83bf56693e65c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `483a62d0f2aa43267715721c7cc2f94be1afdf51941c924839f7287f826e7b21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe2d27efbceb98e2c8d79a7570ab85a6c4ee832a288a64501b833b8743500e8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b7aa360fce4461b3c33c2c9264aaf812d24e6b64e9c3655693c7895aaa91b82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14fb89b591458940f4b258f411a83bb5e1078fdd039cb86ca680272692e5b324`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7442e18eb2e908083449cd4075e0da71b182958138454f938712eecf473e8134`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5d55c1834c436323db2a8b4a531fe446b160c4b37c93475335d0e4bf0ca8910`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ec144f553811a28b9ac716747f2b39505b936a3a81d3db5edecf5a2aa10bd0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04bec112904bb511f14e3cf3a7cb1aa64719c2cf8222590b32da2bbb6a98aa77`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
