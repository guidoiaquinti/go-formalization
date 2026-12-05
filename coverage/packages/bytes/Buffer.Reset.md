# Independent review of `bytes.Buffer.Reset`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/BufferReset.lean) · [Comparison](../../../difftest/bytes/buffer-reset/check.go)

Evidence SHA-256: `5cdd37b16e64ad61dd6527a3ad6c417d015f467e0cdbe87a5c58b74c8b76c2d1`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f2e870ee16e1717b6a80ab5288489fb11f127c1a6d880c56c3e61417e59b1d43`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f0f509607a5310f17737fe2d2d231b53c62eb60ceda5bbee536f3b1233a889b9`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `157b9903fef136f289410d73459ffabfacd5abba106b982b986d4fe8dfc42198`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `36938d84851e2f5e4db258a397e938991347f75dda386299e18d759d771adb62`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c6d33738ceba01e16bdeeea0fe63a31fe335e477f95d52cd916540890ab6cce5`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8c181afabffa54a6e31a6b8c143578db5eb2ed80180a5631e96899336256f510`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `1006c9999829b508571b38b8c13543fe43dd79f53ae81d4d793bdd846e7108c3`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `22c0ce2664f7d44f804512935416a6f265f79d2cd5db5224c242757313b08bf5`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `941ff75f7cd4122fcf4dec6e9d124811315bf89b8eceb6cc5d01959225c81d30`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `c196d395cf812b8e33adb14229e94dd25c5a483969b711b42b9a87c520a05e9f`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `21819619162d63669f32bda4aeffea40d678fc2ac6dee08709b518b13aa32c21`.

I independently replayed 2,609 boundary rows and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 in an isolated worktree. The registered control passed with the mutation results described in this review. The scoped Lean model, Go comparison and control match the integrated files. Previous digest `324f1f97d06f1189be049e12eeb81f85e023c9a3b9c706167138075ef55e3d2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76ba796ca3506b497cc8a842019f760237c99e2c1db6be7fe209379576aa841f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b61b4172c6c451275315c66cb8e943f8e236481783c206ec38acb2c27b673a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fd2b885c8b1f95ede1efc5a04d6f6ebd44edf7abd8c93ee854cf08ae59ec371`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da128909e6b51cf14c3ef45276025c5771dc9a19298a6727e661a1dbd901d363`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e52e07994ca917ad2c031e6368f5e94237df70ddbba528ea4abb2b038a5c0aca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `285e4d7e098897b6f6850c74f9d3c7ac5fb8c15801da26cca2ed967430d3370c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd13f565b41c4cc786ec33cba3b976791b6165d9600aff33cb4107d2516b4fbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b21090bce27cc730325b53ca5bf29018e38f536bb104aea6a44815f519b04137`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `408051c988d0fb20ed3bd7eefca3e1eac4e705e7364e6f5b2502affa586cae06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f790a9110caeed57324aaffffa76fc3561c522c535a4d9aa4ee36ec7d0b0ba7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ca174cb267b3f8f5fe936286d364c03f682575965c748cffb295fb0c2b6f862`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84d35a409d3e3df85edda4b185fcb0054048626a9c5615cf6202a3319dadf354`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `104ebfd78ec0116f6eb399b406b65641ee60665645a77364ba65a365bbd0b450`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6664d86056df470ad343855012bda4fb6bc1e82e189dd45468dbf2fd20dc060`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c481e4b2361436c536d8556b56be53d37b24187968e38bdacc649bbcb33d6179`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75ef07ffe8b43f297e9a245ad6aef465802f1faf2368ca1418d20ef6033aee27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c7f6e94f9f8630d14f0f7ab9ff646dbab7b5a27038aa39dfd6221eb39fb8938`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `428f63b1889403d28a5e55f0568ad31618607d93deec430d47c896d576792bb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3962066d745b31a27b37a8deaa8047d5ae66a812c8567ca178a2407962d1c9c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d2008c3022f8328e08db839ca52d6b0ff0e9276d5e47ca5e8139ca469526cd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4482f7c6de1e12a7fed2aedacbdab20e7447da8e3ca4f4cb4722d7b7cf0b8422`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29a5d7b2f03a8ac06c27e12f4a3515a10ce7b6440be0660a3fcffbfad18a57e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71dcd22e82f8e496986a3b5a6cd90205b5d1c680915a73c20c7e63387cbc602d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c5f88d4c72908bae30da7ea2f3fbbc3151c4440b14808ff71ad39530463921a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a30dab8b452f0d849e9081385a30e0e1344699acd047748e6830bab2ad2649e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab50b4dd95cbab4a816a270fb5e2d3deba522dd11acece0797e47e2c1fc5a803`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58fd88e5532fc1c462af7f6424e35c87369a09a56bc9440a690a054e54bdd589`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `222265a4bc4e518578469f6bb36630c3ba0f2ad0a2b0ee922d1af5e5a52deb81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18f59a7bae1e810341650921445d8281944f67a008177e46251cd8906cdd0c36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78dad5a417636d9b2fa6f26297e3a340447c976abbb7cc86b27c1e20ae3607be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ed0d4eae7d89f0c4ec8ecba0041662442181d28b233f8caeae97ca555375e49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `149c494881ca720e659c655ae0c253808df2a99242a752e2ffb8567e2b92868a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6b6322babc9267d5a1666d3a66a74dd71793117f96e7f2c4027b5d747c2ad9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43606b5d8394b35634d7913d4ac189fa681cf350f7aa2f6b06a9adfdda77f134`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec023b2517b9604d38a2b85d54a477ebf8f6b798b92cdfc1c17dec991b4f7aa9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67e9f0f5b6a5efd0a59c7758dc35e4f88194a2b05599cbe619acaeb9c5537821`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e162fb0dab7e00e0afd18879fa51e71b9da7ff95191392dbd3b45ec00ee4b60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8739b4cc021e873baa7f77e147b3e29f8e99a888cf8857f9aeb75f1e4381817`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dba5eb30496cf55fe50f5e6facd051df5afd28b1f0e14f118292732c6fce800b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `398673d86e7fce26537b0972dbc8d21dac455769cfc9a663cee42d5b366625ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54eca51395cb1979cb59e84a9db23b493a9c1d8c94b3636629659db369622878`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `525f18c6ab37b68db6d551f237c6a0d344117661305ef96d77fc2c55b51bd9a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `577e61507b3eb6a571a3f292720d3c7df9fae79c6edbd810a4c893270e4c0a76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc6c9a332afa283145be5c1f51f9c1127d71203c428d789374581570f6877f6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52117f728a2b002b9ef92c396678a81c7361b21f0af3a57e70a851b7734610d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e85573c455a411d7ec95b8402ebb9858c18d79414d7bd68bc8d92114fd933d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d23da41003a2741407cdcc49b2d9025c07bf2534ad87d788ba1be848d979951e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b818927daa0ea2940b9aad4b14cceb111c2e9b935c43c7a3e270393f89ec675b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d59800ff807fbec989a13d9f80b37a4cd4ccc752a209b94395af54991917afba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bea6b9ce1b28784da1613177191811898d1c7b5b3e18905f9960c89392e5bc2`.

The pinned method reslices the stored bytes to length zero, clears the read offset and invalidates the previous read. Lean retains the original stored and spare bytes, preserves slice nilness and represents the nil-pointer panic. The native check obtains the new empty view after Reset and shows that a later fitting write reuses the original backing at offset zero.

The direct comparison passed 2,609 boundary rows and 60,000 sampled rows from seeds 17, 2718 and 65537. The independent control passed 12 fixed Go and Lean fixtures. It separately confirmed which unread calls succeed before Reset after a regular read or a rune read, then confirmed both failures after Reset. The rune histories include widths one through four and a malformed byte. Preserving the offset failed seven fixtures, leaving the byte-unread flag active failed seven, leaving the rune-unread flag active failed five, and discarding storage failed nine.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run ./difftest/bytes/buffer-reset/review
```

[Model](../../../lean/GoLean/Bytes/BufferReset.lean) · [Comparison](../../../difftest/bytes/buffer-reset/check.go) · [Independent control](../../../difftest/bytes/buffer-reset/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
