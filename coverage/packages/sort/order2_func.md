# Independent review of `sort.order2_func`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/PivotHelpers.lean) · [Comparison](../../../difftest/sort/pivot-helpers/check.go)

Evidence SHA-256: `a0eaf0aaa9daf37237115095cc4329ab73bc775ef868e46a7083ff73f409dbd2`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e1dff83e9b8c5f2e28b131e7effab44f2d1a0da10ce70ac2ca544ab447f2b634`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4ddbb5ee6864b9fefd37672daadd8346a48033e5f519a0c94c1fd25051c93047`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `919aea296b9fb04ec0029bef6a3b07cc419d4a8699a92f8b1a00be90ae85a663`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b0b56a1a1f16493093f35440f29ba63bf15245226a9c40e0f786fb274ea0abdc`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `624f6b76440b9a39cf332278ed9ed48eec1c83f0260a11e9df05cc8825477034`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `fb3429278346aa57eabdb17737494e0499e2378548b386ba8ed7bad8a4f92cb9`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `9792f3bd87f67222d3d9d8c4a9436bb1b6f87f02b93d50f03104cb33c75ef44a`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `f6b600e8806b5ae7ad9828e824e083e5dca91047f1b69c6136b0b93c4c633896`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `97d09e8df6da8f5727909d2c0b5c4a2ebf1064db279da5a3b313f4f59095b27f`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `e90aef25d69615ab4643f2bcf877c180e18348fa7ffbd0eb9e2b0c8ae5e84bae`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `74e1851371cb41e8799e3052ce4b0b0acdc9ecce61b321b76ff770e786acd2c5`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `08d26e2c15017549535f1f130681d9e9b13b4ef1af3ad9ab20f74ea468fa5366`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `f42d9ff7b0bec9bedafa38036807dff0bc130a3d56c76847f1561954b94a531e`.

Go calls Less on the reversed pair and exchanges only the returned indices when the comparison is true. The state records the signed counter update without a Swap callback.

Pinned Go 1.27.0 and Lean matched on 60 fixed inputs and 60,000 sampled inputs across seeds 17, 2718, 65537 on darwin/arm64. Eleven fixed traces passed for both Go variants. The unchanged counter, omitted ninther and missing decreasing hint mutants failed 3, 2 and 1 observations respectively.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `327ef671383e45e01da74e527cfaeeae993ff4ed9cbd0356c2b1a70a167f3862`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e75abc87f4f29e291793037945e7d63f46602ce966ee5049692de6955cfdaf39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31512de45b0bb0abc5fb0db3481ab4363c5f82fc32209503cf2e6b45a8509294`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac1e2d6bc19718cf11a642628b200c35de2546a97885d06d6e693a70cbd50959`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39696452636f6736419f1b83b00e71fddaeb189449afe15e91ba2a3f72bed94c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3a0a8f1fd36680bfbcfb4e58b3df52186cc5f92a3e68afcccc68bf52dcfabad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffc5f1d3a70efc0e2314a3a5e6e3c23c87ea3c3145a0c3b2f45322efaef0e0c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91a6b1ffccb8b44a7a03fbcc7f21c5e1ba196b824058d2f955e324fd23b8c29d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fe7f8966347a4ba9b293081ffa9d2207abba3ec6faed9d97e8feffcd7d401d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45aca10b98a39652d5088c4e154d1eb610461d556af3aa708898d91db3ca56b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fc7b1a9afec24d6661953f6d903c2e2cf81a8b260b437977d017741bad22582`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `598bc7588461381eb3a6282731d9789f1e0d6d8d6f4629346e67c1692d316b12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a706c3d5a757c50e3ad19c70c0e287dd84ab2ae77b659d6ccb159dfd2193812`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `baa4d4481b154df4d0191221126e93e73604fba2d051ce72b9276a14bbab2388`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `651977720a2f8ae4e19a7c9d560b98b8b8b166f2ab1bcf22a6541e7725c4c336`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44821fa3105e482946d93197d611956801bf1a081f7d2fc07424d91ef38c4af1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `023ac4cfbcd618c1155143b5a702c79ee944fcc1047d5cc6a94f8bf55794849d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32a7334bfa69920bf70d8931c0df971a34702ce1dd90d09eedd0af4561ac9962`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bdfc6fe0135cb96ce89e2d8f22d60dcac3d486ebd4f40d87f17f29496c17e98b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c31e75ded5584bc277337140dde49e29984bde51af35e15591ac3c69e8cf9c88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `488184e2e2acf96b02a7241bc7b9236a256a6040cd60de4c8e8356285c039f9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa45d92ece038a7d81b1c64a67bce4a8a5baba4736014c1fb523ee9b566d9792`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c28768143cbcbe01ad3715524db57dd219435966d5866bf8b5fa761ed40af094`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2600cba6f9c9283ee91476d2e34f7c32197784783101d236397f46d39dacc686`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fdb2dec4aba9b76c50689b37e9a71ddf977a8bc02a88de684ef811db37656c8`.

I read the pinned Go 1.27.0 declaration and checked the model, theorem claims and comparison. The callback receives the second then first index. A true reply exchanges the returned pair and increments the signed swap counter once, including wrap from MaxInt to MinInt. The Go package overlay invokes the exact private symbol, records the ordered Less arguments, and rejects any call to Len or Swap. The comparison covers both callback implementations with scripted replies, including scripts that need not describe a consistent ordering.

I ran `go run ./difftest/sort/pivot-helpers/review` on darwin/arm64 with Go 1.27.0. Eleven independent literal traces matched both native implementations and compiled Lean. Leaving the swap counter unchanged failed three fixtures, one for each helper that takes a counter. Reusing the median-only path at span 50 failed two fixtures. Dropping the decreasing hint failed one. The author comparison independently enumerates 4,096 complete ninther scripts and samples each helper kind with 60,000 rows. [Reviewer control](../../../difftest/sort/pivot-helpers/review/main.go)

The scope is sequential access with valid index ranges, a non-nil comparator that returns normally, and a valid counter pointer where applicable. Counter wrap is modeled on signed 64-bit Go.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
