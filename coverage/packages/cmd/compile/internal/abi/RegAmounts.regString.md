# Independent review of `cmd/compile/internal/abi.RegAmounts.regString`

**Verdict: FAITHFUL**

Reviewed author commit `e048ff1` against pinned Go 1.27.0. The cases distinguish the last integer register, first float register, and indices in neither bank.

Pinned Go and Lean agreed on 60,600 cases using seeds 17, 2718 and 65537. Four independent fixtures rejected seven incorrect observations. The native comparison preserves the stored slice's capacity, nilness and backing identity, and uses valid indices and stack-assigned offsets. Compiler frame construction, fatal paths and bounds panics are outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/abi/assignment-metadata/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/abi/assignment-metadata/review`.

Evidence SHA-256: `8c18cb5b43a4d92a6814357985938d4f84f4db8dd28731a4e953f49ddfda79d7`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e430e6929ee117c9d850480eae9ba2d66513b5be01220058de9f0248ba3f1613`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f523c614df25dc341c047afe81dbc5911a6af93f38e7e7f5dc89f4fbf47c39fc`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d1c563c66c7b51f0f6cb6ab97b398a23c0b7ecd293d4d9a35d56f65ff894e2b2`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `53b93cd4fd4b26ea08d13fdb36c2d4945703fe15c546f39fd9acb41103411fa4`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d5e1cce7fccc72c81a4afa57b1cb2268bb8c8efba45deed580d34cfde675adda`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `585b785b6a8af7b29045e7a395da14a018d54d98d5f252988e5955b1260293ed`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `a03c3252bcf600c02898b5a32d862c18c9369d11f51d1ce6c51d984d038e12c1`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `ed9b2ec80fd2e310556e4997a5619518810955a0a26be8519d1a5f00805fa161`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `d4e7901861dcb9803191265450908cf78032b3ba63978f1c5986a5f72fc2cdd5`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `b3b7907ba9e0d7d6d77d93e59e5c011c9a5fff00ea68e3ff35b2492dcee263af`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `7460c8f2a4d01e0a5bb1ac7153b2846c9f6acb9c6541487c22e5cda55c3eddd8`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `33c8905f1731569525efb40854c5129a658973a0da81c2666370e353a885bd56`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `e6b669c274679a5b9c07b2f66df45ec0ada0f6e99f524a8c16b1c64580a1bb40`.

The method chooses the integer range first, then the floating range with the integer count subtracted, and finally the literal unclassified prefix. The model and control include both boundaries.

Pinned Go 1.27.0 and Lean agreed with the independent oracle on 600 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64. The shared control passed 4 fixed inputs and rejected 7 incorrect observations across the declarations it exercises.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0120b7af956876d60cf370c21f77787734b9b9dddad38fd53cc1e0a5d8e7c5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f33683de4b44f69e21b55f79a7190e943e9b73b1482dead1af6f87270ba17e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e96cfe99455e1abfdc2a988f76f588a1e5b88cc1ad5b4ce2a8779ef302dfc82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee5a7fb40f104bd75aec1cd0d32a74805b90f352cd41e703ae786d20f42ae013`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28b91f2a10057c4f50f4adcdc6437e2d6c195a0329151d8d020fa43f24876819`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `304cd67835c4cbdbe979415d7cb365666f6645cf5a6f920507f6d94d54a5ded7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cd8dbdfb253423c056762ce62280570c78e4487c6fb712891a13256acd614af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `533451a89406748fe34450abd721831a39c0b1d99418956039fbbb4591ad3847`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7dbf1b507735e2eaeb19ab6eb0ce60ba2b4d595c48ddca9a15df37ed0e24a07a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d29fa4572bbd0cafa97ccb339836220d8a9b8f709cd71624de5532dfe8a13421`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e238e1d454fa0e623e0253f2a45588afa25f0206b3102d9078f956984930201`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a15b4f4e0fb072547a1475de56898c65ee3a825159fc3d3adfa03f16d568cc74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9dd1d29d9c0a4e33eeedd70d3e30e0ec0bcb698504f574047d2b2d88b44ce07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfd9eadb1b7f8c4d46ee74e28eb9968cf34e75c4ef7e5140369ec6b38a5675c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df3e8adbd0762ad10d8acf54878afaf22a2f04e8c38eaa03a2ec41add46039c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `153794d2b06cf2011e3328c0f7fee011028525374c9f82582b4ea936cfed6ace`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58e51b97eae71e39223a261a5beef2560c801e8f44af8801737bfd38af555190`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ee3be0a0a75a4aa7d1d65fc50e7f0bece198c4affe26be278ddb61f7ed07817`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48cb16eb7df7ee04d17e9051f507b431f81b346c28d9074bddff0b27747c3d40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1396ea69b7704c525025186bddc463cb0fa6c6bcddeb91309ca1a5716fd2eaf1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0190a6a97fc02f3df7e93da033cff700132241256a66018021bddce6d06b4939`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
