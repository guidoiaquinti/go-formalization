# Independent review of `sort.heapSort_func`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/LocalSorts.lean) · [Comparison](../../../difftest/sort/local-sorts/check.go)

Evidence SHA-256: `6b2b50e655e62291da5e6c55c558d9b6583f765f0673b09c02eed196094cb94a`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b3c581cc11789bd1fde7d0482babae7c9f1bd723a81e5e26e3b8f3d54c3c0b32`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `087f38a126621e8eaa51c21485592d526f4a4ecc912ecba16f5c59d238faa3b9`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `227b5605954850123a1594b72d5d240c5c6cea2778f300d7a4b9444c5d8d70eb`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f689f2cd9af4168c1154bbbec4e9bec364ed82268ede6a36b2bea0f556d5e1ba`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `92ec3eafa94bffd20d775431291e4c3143d5cad553ad73197d6fcda6732e31c7`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9e2e52092fdd71e5ebd5dba78e46bc2656bd402134a60ba3c227b4f3dd958c99`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `62f1aaee794459ce924c2e1c1b825fccff634a70386ca09944bff4b20d224d48`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `5fe8fd0e5262f69120a94330fd84a97a2c7c2fc1ab405c1ce846cbd31874a37b`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `bd7511833a08ccd30f7c07ad0415ae5cef32b63957c10c372eb1d9f08ca7e2f7`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `b288178b3e27e2cec6f7e717ca9831562bcf70873e4a4e092b629a0898ba42a4`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `c3f65a7ef4d38cbfca182e969f8af02af9f78fd8b59b542b8134f2ad5be66674`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `fd927e7750e5e7d1f1be770a6f5cbcd52ff51c90996342cc4665d435bc935079`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `a20f1cbc368749f5bbe0ba7f5c0b164067ceb638a9cae6578d3f9dfdf30a4178`.

Go builds the heap from descending internal indices and exchanges the root with each decreasing end. The trace includes the final self-swap of the root for a nonempty range. The shared control passed 12 fixed traces and rejected six variant-specific mutants.

Pinned Go 1.27.0 and Lean agreed on 6,653 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33fae484347e809b3283ea67d597ab204fbee42bdc25965ef8dc7c89e6213ca6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e4e9c53461aa6d2187afbf48932511d0f75e40890aaf0d4b62beaadd91b554f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8881ff50e88c3602484c09a2e3dbed7c684abff8377b7554c5296be152309a1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39cc370b1bd6e210a10f9217b3c912e82dda3d9a57e4e0f84bd1c0d53d214862`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12d98d992e4224b13b1fd0881ae3c74d3216d5dda69f520ca95d520f189c2bee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fc0e6a782b16935acbd413f3ea8fc342fd2512490e8290610103deb7261aced`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d378852c0377bdec5aec19ec421765f0491fe18eb733a6088248c210087864a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8392de7d487be9964ba8a6c4cb41c0f42cf860b0d951d654c38de272539e91f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d43be49e3f377a81b326101ae06741168e54e2758daf9f351d32f4858ffaf925`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c592848d640c4a0733bb05c04de7956705131b6d052b5e00198b6891720969cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53991ed1e2a5de3b11058ea739af2e2b06485cd7f00a3cd3f2902e47fafd4271`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83b0b1760c358c02ae680533b3595e4c597bf3c6f3f05b2dfa41c6ba5bcc75cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c05b90609aea72899ddf160d679b960c72cb6a8cb53d9da302c48435fa22078`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6859f5f9d2acf6ac58b5652213bcd0299593875e3f069cb254802c0e328085b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8e42bc50528d18e1867e6192ce0549f634d1157e40c7d3b57083afef36976ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d771f3c9431b837a8c9207a983412499599b605dfa83017a7ee50998b0d69193`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `878821c980b07f83ab069e2f436997ad32567abdf4e2534409b9097cab9518a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a082d4e37b7183d1c0692220408dba7c97c86f5da4d6da962cf75129e373538c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1848357c004535cb31090311223c2d311d52e3ce63c6c251fe836928ca0b3722`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a54e64985daf624040721e3697f16242bd96338d40fba47248277b44bd41bf9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19dba433176efb209c28e1709c59b6109daa50cf9a88e0d2529cb33762c98e3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4f5dfcd1aea36e202c8803f75cca8708afaac2abd601cdf444c9ff4f4fc5eb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b91751bd04bcf8c6c23ef2d7adcfa8adcf21bdb71e5b6f691e3b8be197a6a87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4cb51666cfa56842da25a045cff9bb76bb649d0c2a4ab6373907ca37bbb4874`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c4aed76fa30cac71c69b95f0c7ee8022ec2c0ffe57fa66120e4c2588c5c42f9`.

I checked the exact pinned Go 1.27.0 declaration, the Lean state model and the private native overlay. The helper builds a max heap, then swaps the root with each decreasing right endpoint and sifts. The last self-swap is observable even though skipping it would preserve the final array. The overlay records every Less and Swap callback and checks the final array against its independent oracle.

I ran `go run ./difftest/sort/local-sorts/review` on darwin/arm64. Twelve independent literal traces matched native Go and compiled Lean and rejected six variant-specific mutant traces. The author comparison passed 6,653 boundary cases and 60,000 samples with seeds 17, 2718 and 65537 for this declaration. [Reviewer control](../../../difftest/sort/local-sorts/review/main.go)

The scope covers valid half-open ranges, representable index arithmetic and indexed callbacks that return normally.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
