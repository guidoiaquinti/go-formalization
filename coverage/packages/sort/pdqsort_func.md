# Independent review of `sort.pdqsort_func`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/Pdqsort.lean) · [Comparison](../../../difftest/sort/pdqsort/check.go)

Evidence SHA-256: `3edb5cb0d5f7fc8a91125ebe0c7ac62794a65bd8a9b4fb4993d257648efd029f`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6e5ec208c6f08933f721690e60dd91fc91a29deb4301c56b9c24611270b5911b`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e436ea1c4be78b532a7a145e556b00eb13d5c6661eacbe404533968f52c15811`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1f3d179efc447dadf493d3879b81c9022658a09a9f099b2dac01546bab57acf1`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f62a44b18ede75c373697cf7343d48c0ecd656407919ad6277d6ab35f3c5014a`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a6b8da472e20bcd5d1f955ebad68e756e0545384fee7645731ffd71ceb7b0cc8`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d7a869ecf1a044ebcc8ce2a2548b6e1a87efa00d64485760e1aa5df65ed52714`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `06a832a5a9f11bd5853874b17b6ff96c644e5ba5b0be4cd2f22811f8bf8f5760`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `9dd67ddfa8dc8b31c0160a8ffa482e3ca146bba6e13ad3240b4cbf6acbf2febe`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `0244801581e22feebbc04e8dfd55b9a7abe2046855fb191f574a3affaa14730f`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `c26326284b4d160ba896ff0632e8594a00fc5972561aa651df99dc60a19a6e85`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `afe58a62dd6ea22f64e4794f291b637ef9825f71dc36b34c768dca0e55f0841a`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `09cf3bc70d239d2567282b1b6dee42b42f3ac19c165dcc026c1885099ee33220`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `47fb70d69a64d2823e13fc8aa76288f93d41c844a3cd422b0ad2d975ecbe7b57`.

The source chooses insertion or heap fallback before pattern breaks and pivot selection. The model follows the pivot reversal, early sortedness check, predecessor split and smaller-side recursion. Kernel results cover the insertion and fallback transitions, while the full callback trace is checked differentially.

Pinned Go 1.27.0 and Lean matched on 2,645 fixed inputs and 60,000 samples using seeds 17, 2718 and 65537 on darwin/arm64. Ten reviewer fixtures passed, with six fallback or threshold mutation witnesses.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9692a589f99ba5126e06da6610b35a7a1fd28dbebc186a217915bdb45f903440`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `935720c2f8eff8b8dd7ef949e8d50d236cad0150e9e8dcb30df6ee89b3bf4062`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `226d2e908e2fc892432080341b5cfacaa57af13e05aa09d58315a6c0a593b0a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acc2de17532f574c5afea21df5f83d2f58851e49fd636d7c199b93f61980ce89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d75b431dd8684b0eb332929de673e6cafbc52ef27c01ec3c5c45dad4c1c3bef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cdb62b0773a000b3492395f02e6d89c85f77e1e21c35b6998d25a06dcc9b413`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c127fc0ab19d87d575b45ab00a8b62f84203a158ac19ebb709b622bd87858b3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a19082dd1b0332e80fdb0eec1a80b36a39882f786b021bc93cad6e0950ec6705`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1343dcb6bf6986c4f1bf585d080d6b446ed69f28b0ec7adf963db4b6f2d5d78d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95a7aebb93a16932d10a1c14ab54b20e532e148f5e2a3cbb73fbd1041dc13d86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7384640bde0879e92fa48805d48a4b452de580831c6778e589c6019826e0772`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ad3d019f45ca74219ba62b53a47b152e4ba1d61b24a8fca1fa147360ff2e0d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28b3eef7d3b5926b9fb79009e0a1ed725c6f2e64ac9ca9c2a501e2a540180519`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e487e51b24872361bba4fe54b74db7af0773f618d9b3194472c61e227810ffb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9898ca2de511a202f93334dd49967831ebd053b6286cb05a4d227d74a586503`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af93914c3cbd2f18eac35193ce4279535c06841028b02c7f1ddea24881d46e55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a0e60e0f0d76637ff017974c380e42a33703594c7673b51e3c3f1ef1f7630b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3db8e787a326f18642bd31a27dc9d49f004cf255d595455d469755a1554a6ac7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd25298cc1292f03bbef2a7fa1bf43b4ebf2b02fee61bd1001298ff62990c70a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eaee0a64b392c286a38748ec1f73ffbedd73e1023c81262c2757b27c595241d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f85050fe9965b315a1637a6acda3fa5fbd297b1809845b1dca9fbe0f3bfcb569`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8c1095df3820905b1f0d269f08923513b6ce5cc4b633a26260432648063aebf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a52923488001130b9ab1fc196640a6464f834df48f777ab89fb42080df7a10d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18b121a403327d7cfc948a2a6504fa5a7d1a1ef36f983e6528ba7d9032864944`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `045a2f8d8d4b3b83dace11131bfbba57fef05a9568ffb9624794cc45284809ae`.

I traced the pinned Go 1.27.0 control flow alongside the Lean model and native overlay. The small-range branch precedes the zero-budget heap fallback. The model applies pattern breaking and decrements the budget only after imbalance, handles the descending hint before the already-sorted attempt, and follows the duplicate partition and recursive-side choices. Each step entering a child or continuing the loop excludes at least one element in the tested ordered domain, which justifies the model's range-length bound.

I ran `go run ./difftest/sort/pdqsort/review` on darwin/arm64. Ten fresh fixtures matched the exact native callback trace and Lean state. The independent predicates distinguish the two-element insertion trace, the zero-budget heap trace and positive-budget median trace at length thirteen, and the descending ninther and reversal trace at length fifty. Six variant-specific threshold or fallback witnesses rejected the wrong path. The author replay also passed 2,645 boundaries and 60,000 seeded cases at 17, 2718 and 65537 for this declaration. [Reviewer control](../../../difftest/sort/pdqsort/review/main.go)

Scope covers valid half-open ranges and indexed signed integer callbacks, a nonnegative initial budget, and an interior predecessor no greater than the selected elements. A universal sorting theorem, concurrent access and arbitrary callback effects are outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
