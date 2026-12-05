# Independent review of `bytes.Buffer.empty`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/BufferEmpty.lean) · [Comparison](../../../difftest/bytes/buffer-empty/check.go)

Evidence SHA-256: `962350209f3c991f7d07b37526d5c4a97022bdeaee630cb71163042cea86d0da`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2c00dae03c0a819fc05ab29ec6d94becc40c1b665484271cb4c7ff9685a12059`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bc34463392061b610fb5feea561eb952727c7ccdbb9d9541b2b1f515ac24798a`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b6d1afc797acdec6ae9870b910013a24ce0054caa99d4b220a5463638a1594d0`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9f76f28918da7dda627c2ea49d961e28b1f1d157f2c75dbbc9d88898ed011e3b`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `47fc54c2b95565a61e8ae960df4cd4c1cf5401a5eecd124efb3eb2e88429c225`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c26f2f0645b0dbddf12b19cc0993cded73de6846095c4a85b644d39efb3600ed`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `b2b7dcb8f5a063123b4363fd29ba300d9b54cebb3fe0d1006961a3129cc1e737`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `8bcb05fe26ee5ddd20baefba621e549d9008e9a63230284a331fce13c26f1db1`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `33887327c7e3014fb68b2cbf5944b74c375461197f8652e5be3b09c70d54909f`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `64e80f1f67e891b32981381ca16383e8e0d699f2ad61ad1dc25a575431e61840`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `f54c76c50d6b247f9a78fd9a8742e75dd5455b13bb6d95dd9076e2c01fbe3815`.

I independently replayed 4,101 boundary rows and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 in an isolated worktree. The registered control passed with the mutation results described in this review. The scoped Lean model, Go comparison and control match the integrated files. Previous digest `11b8ce4097a1f69488ef8d3d2c20c7549c5933629cbb13305ef35c56e56cc0f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a517f60c7f83b8103036091e57f3f713a9a1636dadd0b560303f4c468c079fb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66d7020b4da8c5605d3f332905b9c47d23028994ab577c02f1cedf55ac991be8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a62ae9b8da01cdc543e68024c0a62d1ad8dfa4b72041c40c1594c6c48d2cf8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5bbaef3c8861d4dc0135b6a3b9fe32b00af75db957720df6a722dd976b67607`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9e4a7d7334d368be20e1dcd58703cf69239644fd65ff84b10e09537884cfb15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd098938db4008a58a00f260a10ab2a1a367a57487292ff260be2858c5c90b94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b2fc9d14a1e18b2abba55e383cbcd50f16cc87a9f3f714461011c244c342afe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b52dd98fbcb31b0e214ed868204214db704604c916406394ca2e3d00b477c0a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d5cbd50de430d465261aee75ee6e25f8bd3f95225549a32707984d32fb76687`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d669e54a1701507826a0740ea6926048900dbebdd19e2a7c9692d007278bc1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7457a68dc8c45549cee5bc8d6aa318bdb9a6f7e5cd32f9797c71f87e6d60665`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9528d0c5f1e62d01d80c63c0091ca70c0545f023ffba8d134e350232523d18c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b2c02e6204495edd1c42888e38902142e7844dcad29b8e8f4694f0cf0aca68b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c70a07179e1b2491f45fee0eecbbf01fc412a76bfbceb932bf828dcf0547396f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8afc73cebbc44c8b39d01cb2fa6cecc1d9272837c4467d2d5665bc0e80442f0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e376ecc6bba06ba8820dc3237f2200183d23e4a6b2ce9052b87364dad6a11f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fba79294116d68ed47341a74bc67025520574d1c6b076d4ed748b805a2ece5e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea8e20ed1c168073c17878835566b89f5c73f7781ca84fe05648a6f49262104a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23507ce3043159dd7d4c2c1514c303c8ad0ac8b78904a57ce4e2defec4f3dc41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f397257f6b4d85b85326bbb313803a15a92086667b0c6aa642bb216a2e0769e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60d6ba335cbcf33e0ce23b806d420d8c5aeb363f80e0ee060ae0d4e03804fdd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bffe37517ca7c4006bfdc2e1843dd0840204b1493979004dc04de582142ba13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8469e7330f9fb17c08da7c1cc8d51125c30bbd8e35dca0f13453268b1457c52c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a53a8216d97419a588ca384245a7c17ef75b156679211d9fa7dcc5af438268ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9f4977133b688142901cf54c7edad2917aa98b898352e4f59ea0ac9019f7d9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d15722989a24b6ead33ccff936a1b4f56c45bf1eb28ef8a4a7a82a46ad96f6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `161cbdeb92d23bdaca6d7a8527a6a3f2a57a34b4bccc513f70f8cbc0b3f84f01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f08a94e7f522b47bfd00ae80177722d45be0a758577d42f1e0568acfa4da4ca2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2979ede653f208b0a853b58d5d58956b425e181e2abffa66516c6218c8e96640`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0571538f9ea813f007f35b98229d38b8f48cab51a1bf6610876bea565ba60b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1163e8bcff6af887adb8c5f9f9a2a14f6d8a183aa13ab5aeb73eb9df5b5d5dc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69ff7fb851802ad780e77ca6d424f88e2b1f521f044f03ec9eb9aaea9f6773c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4352271059cb22e8a5f956fb0ae54cfc408968072ac09d5215cbc43d7e554812`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f80975c78bc9ba7b352fcf5cfefd53027fb17be965f83eab406541b5e0e3e014`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5126f239a830fee67267172aecc8c5ae520a1c7cffa2893e28cabdf05df7c48`.

Go 1.27.0 asks whether the stored slice length is at most the signed cursor. Neither spare capacity nor nilness of the slice changes the result. A nil receiver panics, a negative cursor returns false, and a cursor past the slice end returns true. Pinned Go and Lean matched 4,101 boundaries and 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Bytes/BufferEmpty.lean) · [Comparison](../../../difftest/bytes/buffer-empty/check.go)

Ten independent fixtures matched Go and Lean. Equality-only, capacity-based and unsigned comparisons failed two, three and three cases respectively. The fixtures cover nonnil empty storage with spare capacity, offsets around the stored end, and signed machine extremes. [Reviewer control](../../../difftest/bytes/buffer-empty/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
