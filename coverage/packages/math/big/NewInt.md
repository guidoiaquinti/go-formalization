# Independent review of `math/big.NewInt`

**Verdict: FAITHFUL**

Evidence SHA-256: `cea76a9a96553720d01bfbca4601019643a0953b2c041e2a0b656b09bb12a6da`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bc21b55a713e204093bd914f3508c2ced581fe8a07ef546a0f7120430fbabf17`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `17ae61f6930fcaec7401e5690902d05c752d777a1d44079f06f308059cd7c379`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `095b2ea26391eaabccf7b79d55a1967d563da0981a2c90327ab42dcda16042ed`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ad3f2d0c6ea896543f30711383897237ec90e8c92cffde70dea83c2ca6e689cf`.

I independently replayed 1,428 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. The isolated Go 1.27.0 darwin/arm64 and Lean 4.35.0 results agree in the recorded scope, and the registered independent control passed. The Lean word-layout replay covered both 32 and 64 bits, and native Go exercised the 64-bit layout. The local models, Go drivers and controls match the reviewed files. Previous digest `b0f0a329f955a4843c9fd5262b11a95aaffe95aa609f6f1070d4f5dc0418d4ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f3f121d141a9b0de0189d86eff85754e133d9ed1f17df7a03bd4918d55405fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab44e431758115666dc444068cb9c25a23cc900aa349c073e07ae0a480d583d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cae590cd5b41dbe1b82a4344d8b9d38d4f7537f37a4d6a094acc44f85cee137`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20d7802507c62efc85022975ecba6bd2a26cd10b1ddacee18542d284983f7c9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ad8d61a40c171ba023501cfd7eae74414bee362594d8568053f6e8be7f61f00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f10fc87bad24fc986ca4b7ec2a3f392181dc630a0008f62f2c4ff62170ef2c0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fbb3844d647e3d22ada3b88141515f95847d0d62962df46f4ff07988304ae70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e54301632107a44135785f685068a96dde0dafb39efe5f1fee30fb0934d53d37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fc81865397091abeaaa8d0d9bf16f7d46b210ae6fee96022cba837544b00042`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19c257b379275de26493ec105a90b43a884f50cc67a930ecca22d42250bdb500`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `921d6e46c7e3a811f64595c970cc2def145b020ac3bdad7e1567a41ce9cd4989`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1add4f19303824e3dedb934dc6e5beb540770d64641845aed1d6590aca10f2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3e19e98324a86de38501937531db48079048d01f06b4e9994097992595b99a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0eec355489dc0b01f518ba9a31e1c185040f3aca5d04f06144e5032329776b4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `737a520fc2ea8c092c0bcbdcdbb8ee46818a89577752652ed89c42802f8edab9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9932ab4dc6df8df297c002c0ceadea2516328b59dc9d9c75a0bafc52d583377f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0783d547266685998cdcf5298241d8dfc8329a57722e92bb821cb06efdcf7f55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f4fc8a26d63cefe85a0e708f4fd9947bc05f37eaad1d063409906fe73ac7ddc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b58510b0633ff297de0d02db5f159db5b1368371367b865c3650c2a9c0f3a733`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f0f969279211fe528aaa47f6992555ca1c5649264dd88950820ba8d6baaf54d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48fc8c90dd865e54a44562a57643fec56f6c21569015990a8aa0f97d3b6bd489`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `533f691765437999b2d4daddb76c67b23772be08f7613c8892b1c28bb8869453`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f72984d6b6b74d274a24d0df8e223fb44e6d8c532b029b8c300eb20206ea1540`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a0d831fa777d750f585d7ad65c628dec74e061215fd7cf54fe06838b83081cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43df2ed21949a4cf4b572a6329052a008bd36fbe2dca1eaa03720439000a1bc4`.

I reviewed evidence commit `4a6cdff` against Go 1.27.0 `src/math/big/int.go`. The source creates a new Int and uses one word or two 32-bit words for a nonzero magnitude. Its unsigned negation handles the signed minimum. The theorem proves the normalized zero case. The independent native control checks distinct object and nonempty backing addresses for simultaneous constructor results.

I ran `go run ./difftest/math/big/int-words` on darwin/arm64. It passed 1,428 boundaries and 20,000 cases per seed for 17, 2718 and 65537 on each modeled width. Native replay ran at 64 bits. The independent control at `go run ./difftest/math/big/int-words/review` checked five native cases and five Lean cases per width and rejected ten incorrect observations. Magnitudes are normalized. Native 32-bit replay, allocation capacity and timing are outside this review. [Independent control](../../../../difftest/math/big/int-words/review/main.go)
