# Independent review of `sort.order2`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/PivotHelpers.lean) · [Comparison](../../../difftest/sort/pivot-helpers/check.go)

Evidence SHA-256: `7c72b643528bacc99da57738d9ca4d9ad8f009ef432236ef69be9f301fc66c80`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5426f75628226c64db277b9d387947dfe26e8aba1e394225eb6556512ecb00c4`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cef370a89eebe29e35a6901a221d8ec27074ab75a4f145a95faf022f0017ee82`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7970465987825beda789f23a2cc7b94dcaad965a927e42df27eefbff6ed5c26b`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `556938c279c9847047d386b81c2472b08bd0e5c1110387407b126fa525061e68`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a41587af97889c1cd8007a5db33a549cc00051d60007ec89510decbdc63fe602`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1591e9b2a185924e0e6b0edf5ac79e7d275f63e850ac9ca6239e27635ea8b4ac`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `f8a09468c7e740e47ed0caaa4d9883220aa8765b2a8e2ede27fb06b1b93dc91c`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `3dccb1079ecd983b227942a5e247abedd8783827538329bcd6bbb1d3ed3774e8`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `21de0344f0a06193ce7a6759e72f82e31ef461f3d7579efbe099a0bff24f2c00`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `ce9e648c1ce1e2153298bc22b3da87f7f42d41dd8b9d2ed5b7463fbe766dca6a`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `31b284273a24a867121db2dffa003c803aafa1d1d5530bcf34d8db15e784bc62`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `b3fb1e28ab860db0d1ad405e51a4ab0ad4498e951e1cb941aec710f53242682e`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `2cd2ce0d8351f247ae12ce39797ac9a236d46154da410982cdb4c39b80373098`.

Go calls Less on the reversed pair and exchanges only the returned indices when the comparison is true. The state records the signed counter update without a Swap callback.

Pinned Go 1.27.0 and Lean matched on 60 fixed inputs and 60,000 sampled inputs across seeds 17, 2718, 65537 on darwin/arm64. Eleven fixed traces passed for both Go variants. The unchanged counter, omitted ninther and missing decreasing hint mutants failed 3, 2 and 1 observations respectively.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa85bc596eef41ae732aa1397731b1579f92f4251fca00122511e6f9fca18fa8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f1ff577ee529c1775e13817a09c97ecf6ec4f1aaed238ac417c35a7576ac033`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dca8fbc3989a3e9a3193dc23999f2eb1657a13a1627a58d6115596863f43ed80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf61f012a9312f3d78971fbc67e6d7e5c196d264c2d6a5802177520e2ac617ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27d86f36f4faafa585266116c2eddc38542d924de19d3c4681fa5f2b404568d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32bf975f3fd695c6cb47f7ba127c61a4aa59e8a935160bf3e38989a9412448e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86fead60c0cb74605cdd1beefdbdb60eb3b050e1b948024049b14a789a3b8621`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6866dc4058b1a8cff508415724e1cb08aa2e8550fa06a7a37abf061f385a2469`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4f675ad6e84207d8239e52229779477fda369b0593730fe4e3cdd69e0558e53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da2820a28d969520f7d6379cb6d5ad0b32cf3b550964adf0d220822e9e669580`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72b6551fa6515e39200f1a0c40b4ecc77c992a42d552e27085f69245557f158d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94003b03bcf78ebeb3a6de7e33221a0349689c013d4aa039e713747ceeb4c9bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81a7aeb90a0d73c0ae4d31dd47a9e8f1ba439f438af6a71cbbf1688eeb91ba73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f28eb5f67b87fa87200aad8c2a42cc2eb98fce6f240fa471002dfdfbc820330`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c31ef07e5de2e983c008622401d3710268117807f5247fb81ad4eb88ee61256`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1705653018c15390f8be5ed1b4184b5ee2477536c6b8cd95c1cd7401882bbef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec17d0dede94883e3493ce0e1043177c7699b2bd3b379b0585a5d3e7dfeaa9b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b20e022d821e7c6d7d091f990794677c346b1cda7ec08fbabdcfc60804ab241`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c663caa421241c4afc52892d810bd200dbcb387756c205262d5cacabef86dee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd3378b7fa43ea83193a300ee7a5a927db0473517fe1b4ca18f92407ea1442e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `068d97219465524fadc9037d6a5d710188fc08e58057ffb81d006b224f011442`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ad8da71d7ffe5672595ddea0329255fbc8ac554fe3fd95a39f2c26f677a9a27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7db5f892b11b3441c94bfebbf6108fa25fbd0ab0c3b2cf55e7c54710c716acb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `690f387425c315e4989b9d89a6593c69d2c3b0d6c89eeaf6bbb9487e503b9e69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d305164a9b45f17886f30aa82168504a7dd7325d008131f433bf180f617eef7`.

I read the pinned Go 1.27.0 declaration and checked the model, theorem claims and comparison. The callback receives the second then first index. A true reply exchanges the returned pair and increments the signed swap counter once, including wrap from MaxInt to MinInt. The Go package overlay invokes the exact private symbol, records the ordered Less arguments, and rejects any call to Len or Swap. The comparison covers both callback implementations with scripted replies, including scripts that need not describe a consistent ordering.

I ran `go run ./difftest/sort/pivot-helpers/review` on darwin/arm64 with Go 1.27.0. Eleven independent literal traces matched both native implementations and compiled Lean. Leaving the swap counter unchanged failed three fixtures, one for each helper that takes a counter. Reusing the median-only path at span 50 failed two fixtures. Dropping the decreasing hint failed one. The author comparison independently enumerates 4,096 complete ninther scripts and samples each helper kind with 60,000 rows. [Reviewer control](../../../difftest/sort/pivot-helpers/review/main.go)

The scope is sequential access with valid index ranges, a non-nil comparator that returns normally, and a valid counter pointer where applicable. Counter wrap is modeled on signed 64-bit Go.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
