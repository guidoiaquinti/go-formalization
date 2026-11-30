# Independent review of `encoding/binary.bigEndian.Uint16`

**Verdict: FAITHFUL**

Evidence SHA-256: `6d9f1775823463a108dd6dd67740e5b9f29e9323c7c3fbb0184f1c1bea9221c4`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5eaa38d0f0a845e0ace52eee3c07a34d5d941cdc97ecfa92dbc1d1d11864ed10`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3c3f56fac5566137990a3a4caee1f1d160a033ed04b94bb0ea2a600368e8c28c`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `61d61ecb9eff0c146aaf7c7817019a52020fdc1d5b58807f30afe0ad4c8182a6`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0c6c322c99861717d0b384731ed18b1b328aa1ca855231897b45c55112a106fe`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `aef1254deb70b8a85e372008428fdf886f4fc0794deafee7bd1cf8b3388f8b6a`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `50e0d2f31c70cb3c516bebba8b0a099d0332d252b93a055c226a45caf18fcb8a`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `17807847384cd814cd81b948983f6e63737ab35dabfb51b30685222228912abe`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `42020680dfc4ddae974a8ca3fed82f3910c9590a44d479aab6b36d9ea5ae6fa6`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `bf0058cff5a365250b51491f8d96802efd8d37f3258babaa39c450b85970beb9`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `50084beb039dfef081c00c622db60d6ca65fa5b4912f57bab9235be8402dfa7c`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `0541b25a63cdd38ac30b15ed0ed4cddcf8bfd22e1c3ade8f26f7ed9f162981ae`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `7411d49ecd289552f2a79b34f0f6e5886a91cc5cdfbb828ee7e62d2d7e8f846d`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `e0ee76f1e4568827e5c220932261fb0cb4438039f8c04d7b897ef277854b9b70`.

The pinned source checks the final required index before reconstructing the 16-bit result. Its disjoint shifted byte fields agree with the Lean base-256 fold in the corresponding byte order. The two Lean properties check short-input failure and prefix invariance. The differential compares complete results with the independent bit-position oracle. It passed 68,100 boundary inputs and 60,000 sampled inputs across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All nine reviewer fixtures passed, and the opposite-byte-order mutant failed 6 of them for this declaration.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb946be57f90279e56a58ee60601ea9661dc29c03e2ddf9e1e4906875b9fe040`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77c1adbe1937d4fb5938fe0ef37dad71ad4c6cf23d0af7f72c091bb5836babdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17185534dd1d13b613336a728e76f7b1d8524b368385a19024388a95e6e70632`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3f6f922c02331900ddcf49820a4d3f91ff7a457eaa7c1b5c24a69740d9c51bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5c47de8d75fdb28d40a1f9f700a41406b3b60635be43b427d0b36eedd014e8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74f8cc6024b6c6cd6b251900f2c81b962a4682a3fc5567e453b18cbc4c25e06e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee5f8c7be8c279013a8ef4090abbe4bc31e85e10777f26078e25883ec69afd51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `312774afff969d440b706b28e07e7c8eac011a933f6860e64d0f5e5f2c1d4245`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ee1dbc027e83ae729cb0b789f545bee52750cec2d28cdb139cae61f61870dbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74dcea7cf862f46463054a65627a94821809f333ef48e3b9c197a78f07f688ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b037a3f42956d48f135b12c8ee7df42ad3983e52e07f234e1cfb1e7292e727c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `589d01abaaa9fcce28b3423a7675de633f6266f3c98771329bc595afb1eba19b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9beced2eb40ca41701e8c6483e1b4db662b629cab05bca7a388a0e529487a50e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cfbb02965249c0a9a690d7b5d24b8c6bc5fae17561b493c7b36621549fc1abc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73bd223336f4a1d18e96129f393c9642e55d38b9d5c70b96b4622e0815a3f71b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0718706636ca00b320b46f7bcd8a45a3fa987f454a9785d4e8a0bed6706a368f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `366694da140c3f680e2a72ca5847a9adc16b21fa2cf3d44ea1116dc05ed7a229`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ac762e1704011bf18693e1c0cdc9ba0e78ffee17dc41007151ae4a8ad9b3e28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7baf2dac5a23494dfbeeae734fc624133a77fcead519c380f44448675cdc2f8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12614f0360eb560d1c5df350a0204bfac79b23a760c5ad9b6750f8eb1c38c835`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51b30e0060b74e3338dd4355f75942582acb829031211403ba000c1d4609089c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7203090a5ad6843a63b2a3fd2e16009a32d6019466bd022fccfb2295f24361ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c9a5ab59d8d612b4049eaec614cb119df95a987082ac93e32f01a06583e635c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6c84fb32db801ac7a3eff7f5f24d16b149fe61c0605ca8c4e0a10c200dd5f09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `086a751104e6d027e5f14c7ff176b3478a7d2f79a74204113e0adcb32145941c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bee52a1584220a572a7a7905c81db31509c6f8b1e8c3eeda914afaf9bc6b417f`.

Reviewed 2fb84a1 and proof registration fix 989358f against Go 1.27.0. The pinned bigEndian.Uint16 checks input length before shifting and combining the first 2 raw bytes. The model matches the endian direction, ignores later bytes, and returns a bounds outcome for short inputs.

Nine independent fixed cases passed for both Go and Lean. The fixture covers nil, allocated empty, one-short inputs, unaligned views, asymmetric byte patterns and poisoned following bytes. It preserves caller backing unchanged. Byte-order reversal and using backing capacity to accept short input each disagree with a fixed witness.

The full independent replay passed 68,100 boundaries, including every 16-bit prefix, and 60,000 samples with seeds 17, 2718, and 65537. The scope concerns the exact scalar result and the bounds-panic class.

Run the shared reviewer control from the repository root after building the Lean executable.

```sh
GOTOOLCHAIN=go1.27.0 go run difftest/encoding/binary/endian-read/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
