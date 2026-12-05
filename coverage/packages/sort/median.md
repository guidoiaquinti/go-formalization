# Independent review of `sort.median`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/PivotHelpers.lean) · [Comparison](../../../difftest/sort/pivot-helpers/check.go)

Evidence SHA-256: `7e89eacdbdc6c2e3fe911360b20e50b43c4fe6a3fbb02dd678b688a21f1c630e`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `47fff57cc556dc7ebc04980da66f07795163cf6799bb8f7025ea57e0dd0f1075`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c163c5223865ac9150069173e3287f4dbf056bcc1dde25ae3a7a8f17a6400f32`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b5a0eda3eb1a39e1abcd8f00597330d5cd3818413677320ec712a2f893525175`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b06a7dc8498cd04ff2c5ceb81776db08fcb2e0c0a641c496a93fba561252d373`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2082eb091cbe0b1290850f16c021bdc70a2b7a46cbf5d7116830337cf8a54e70`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `eb5616efb3338a641b6ddf9ed86c1552ae428277512cff0daa74afc0e874fe7e`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `66b014a07795e32d384e3548f2eecf92d5df8d70eb2f2464700f4c19a3f7c66e`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `7969eaff1ed9cfa3c4cdf8a295488b5230dc67536957d190ae7b8cd8cad42321`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `5c7be7d3ac4f213180db3f02309acb1e4858fbc941d1f835fc4ccda3a431749f`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `90e398f52bb9cef9d6bc39e6f184200d01ddd439b6a634688a5c012f505df3a1`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `95a1232b2e7cf42f243377c6f4754b10861361247e9a9682d3847f47070069eb`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `2e13dca9893f065571c856a48f9aedbc96beb029f67e5e11b9cb79af5a78bf9f`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `95e4c1d1402a58c0249f062e2b135e076f5a777729e69349da5f66ab87a492dc`.

The three comparisons form the source index network. The model updates the counter and carries each returned index into the later comparisons.

Pinned Go 1.27.0 and Lean matched on 240 fixed inputs and 60,000 sampled inputs across seeds 18, 2719, 65538 on darwin/arm64. Eleven fixed traces passed for both Go variants. The unchanged counter, omitted ninther and missing decreasing hint mutants failed 3, 2 and 1 observations respectively.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce2ab2040cb5a819903110b2cb1ead51839092dc69bb32aeadf2f1a67a900946`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c18d41f9474f1d6815ebdbe1ba5681d18867f078b71a1d8242a2e52908fceea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74ad6717e2e7c372ecbbcb09c64cd672f6687d9708988e7cd5ad67ff959d1609`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a965a5784ede10cf95a16fb525459f982f6fff6e6c5d4124f9a1be3d7e85fe2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31a0c59eaa98f20d143cd4ef477bbf91a97f4f7c5ab6e851b6e43ca6684e3166`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca9edc17027aee1c3f1b13b558af4c768b110a6a39c87dcab8cddc10ae04f416`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c5b5b39724e320daecb1f1f592faaf4f7fac899695512f5b12718e587b338c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfcf64d4fd6fb23d9b25932c58f4af279b754aa9e0e7500c53918e4e03cce4d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80767b366c142ed3af20c6d693fd2715d39cc064b54f56a4eb710eb987495c3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ec23668d7dc57e51e0b742121b41cc0612735c95795b7fe0bfd84429bd9081c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23d9ed36502c06378c4e2f0ecb5ed13fbaf0e1ef6cfe1f2cc4b96aaabf6fdfbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66dc42f0c081666fb0ccac4a077725d358904fbda642cf16bdce4fe96c0e03bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc26cfd1017781594ccd7b31ed63c085eeaa7dc8554a8930ed67e960c4d33f8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8f10040a5f6a3a8fabdae0010aa4849b76ac8b0a9f711bc5df535f537ef3071`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75c53602cdf4fbff3de3255bd3faba9f4eedb485c59423e9ff1982f540b56410`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b54b62c34054377bca1ab2c2228e0eb3d97b1a22647c6a2256b673eedff8b1aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0dcf3e4da48fa07125c35384e2c3825ca7a27e2b2a41a0f315e2bd4279d16feb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3430b84d2533b84ba674cbc79fecd6c1b80e72befd1b3b32b3abae90a3336960`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8119e8b1540d6e303d6d8359811bab0ec9049f8d4a6e26b6b12a115d251768ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9864413c3686fa4a55f2507eab0b1313481a22efd9df698adad97832d83c02b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a637ed63f108be4d652a084a3b5dffc6d5446328b7cf3277728306e3ee1a43b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26b464d78157f84f4a7965a9cabab17c254c7a94a46aa65e2978b2b5bd33291c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0600184130b74ab6e3b0dfc8aad7536648c9f1664025b930a106f93c0c31dd1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eaf0777063bfc5e31eb94e29bea8c327cf069ea1c20786562d882c2e6aa728ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9df39748b4a65d555d35499f463625789a5a2ee7d92e2038990c83ce7b4b897`.

I read the pinned Go 1.27.0 declaration and checked the model, theorem claims and comparison. The three comparisons run in network order against the currently selected indices. The result is the middle index after the network, and the count changes by the number of true replies. The Go package overlay invokes the exact private symbol, records the ordered Less arguments, and rejects any call to Len or Swap. The comparison covers both callback implementations with scripted replies, including scripts that need not describe a consistent ordering.

I ran `go run ./difftest/sort/pivot-helpers/review` on darwin/arm64 with Go 1.27.0. Eleven independent literal traces matched both native implementations and compiled Lean. Leaving the swap counter unchanged failed three fixtures, one for each helper that takes a counter. Reusing the median-only path at span 50 failed two fixtures. Dropping the decreasing hint failed one. The author comparison independently enumerates 4,096 complete ninther scripts and samples each helper kind with 60,000 rows. [Reviewer control](../../../difftest/sort/pivot-helpers/review/main.go)

The scope is sequential access with valid index ranges, a non-nil comparator that returns normally, and a valid counter pointer where applicable. Counter wrap is modeled on signed 64-bit Go.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
