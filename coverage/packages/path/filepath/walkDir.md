# Independent review of `path/filepath.walkDir`

**Verdict: FAITHFUL**

## Current revalidation

The pinned helper visits an entry before reading children and reports a read failure to a second callback. Ordered children and skip outcomes are exercised within the supplied depth scope. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `ff791bfe86d1f10522af018fc824d599a6c6fd1d7ca80780538c3d40f479239d`

Previous evidence digest `91ad43faeaa8b92ea99cdc599771a304fbbd50c398966f96431943a6e29fead9`.

## Independent review, 2026-11-28

Go invokes the callback before reading, reports a read error in a second callback, and may still visit returned partial children if the callback permits it. Lean preserves the distinct directory/file SkipDir behaviors and the ordered partial list. The differential passed 4,096 exhaustive callback maps, 60,000 samples and four partial-read model fixtures. The independent control passed nine model rows and native callback fixtures. Suppressing the second callback fails three model cases and discarding returned partial children fails one.

The differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. Alternate platform observations used the recorded model profiles.

The preceding evidence digest was `e121a3dd68ce79cbe1e23c204de2867d040f0287c75fd13a66cc4f954bd34408`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11c0ffadd19a66734d2e301e34a4283dc3c15f97a2a08946baf4227c03acdcd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e406f6fab8777f408150da63c7606817fa791950fdb8f157fd660311e63f1c34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d44f7d86c0ddc792c85d9bd49ca83355af55d95e2c68b97a5d6e689a39d0855`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a90ca658cd5f2761338d5ad14b758e3762e0fd8d371eb2227c38182fb4f543c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7a6518b9b8e475e1a356723b3224bafe578f02fbf8fa477bb67a5fb9ed9e997`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa709dd7dbcffe0a0603aabfafc5d8257f68a1bba1bfaa83bacf640eaa3dcb6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2d62f84f1e008e88a91536733c211ee6577e89f887f3b693065c06b96c85a62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fbe2ff7b17d5ca01cabe79e7fccf31f3bd172d43602882ae389df5fdf00131f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7ca4e6d1a618aef7e063433f08a968c5095740d68c1fb439111800a2fba625b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c611c6697ad79cc94491dea7d17c3403fa084fcced07fef2651697ece98d6126`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f275ba7ae855a7ce315596db465256983d0a63e096ffbafeb4e685359347418`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a8c7abf13fa95842d7c309450b7e5c9c8bdc35a89d38dd2f2da8eaf80cc4004`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `deaa1c63d3211e3f2bf6d611417ae3bd26bbea47f16ec3d69aa3cc860a8aa613`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65ecfc065a9c03f40cc9a6dd6844fba266d3025d44f14ce1cf4c36c0564a8705`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `524a8c6fc747dba25b1faab45bd301562483c1f78a6680ec6582d119b1a1933a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70c32b2edfde37fa1ae152558a6d7a59fa06764f4e92166132d774e7bd858884`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d08fcb37807714a539ddf46b86e666668189fab90815cb1bc353fec9a7033c63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b963db66b434ccca96c52695d1d625b431b4961c91a66c3a90981eeb2fc8aa14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ea03de9ac8209eb9feb11a4a170ddb4d8911c60230635056a3a0ee304e8af07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `396d9f57d33aca31daf0a4af9bc6dfde2bb75dd2287264ddf52dba6e264e0df0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cab918b9a68f97f3f3d68f26583f7baa3bfdf7ea281a94e0a4d45c3a959d9b94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8087454658ea888aaee11f7d49d81c3e55e855a378c34a6d7b222d424f3a993f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d86d0cc352a2fcd027984fd8d5d76a30cb7e2344893f47fff35397c9ac5d3ab1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c01da10c33ae233cbb74855f5da9a19c1e2af5e5613be38db7215726492def6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcb5ff134ebc75ea2bfe66df8f52eea56085c79229fa55023b5e9b68e9f44e08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `063962de7f9068934e254eac7cc8bc84e8cf76e097cdbd78c4e6137e68a94efb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d41c28303f72f02af648f317add97cd08304f2ae0cafc22e13bbb33d46f82377`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b2cbf7ac3ba3745347f55a4c65f46b901a4fb2cb884c311774c3505242a29c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75dbf5aea21d456cba922d125a0c3154bcfafd03f7de326bdb5a90b472ddceff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30af23d6bb03fe6d6b6fa8b10169cc92ed4a6617954148360e2d10f53552f1a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf00c70e3ea854340f147afb432f5687df72ac6658213f7a5e6556bb7b611300`.

The pinned Go 1.27.0 routine reports a directory before reading children. Directory SkipDir becomes a successful prune, while file SkipDir is returned to its parent and stops that parent's remaining siblings. SkipAll and ordinary errors propagate by identity, including errors that wrap SkipDir. An unsuccessful ReadDir causes a second callback with the same directory entry and any supplied partial children are visited only if that callback returns nil. The model represents the ordered filesystem observations and preserves these decisions under the supplied depth bound. [Model](../../../../lean/GoLean/Path/Filepath/WalkDir.lean) · [Comparison](../../../../difftest/path/filepath/walk-dir-private/check.go)

The pinned native overlay matched 4,096 exhaustive callback tables and 60,000 sampled tables on the fixed author tree at seeds 17, 2718 and 65537. Four additional author model rows exercise partial children after directory errors. The independent control passed nine Lean fixtures and five native cases on a separate tree. It induced a real ReadDir failure by moving a directory during the first callback and restored it during the second callback, confirming the pinned implementation did not rescan. It also checked sibling continuation, SkipAll, and wrapped sentinel identity. Native partial reads, native Windows and Plan 9 are outside local evidence. [Reviewer control](../../../../difftest/path/filepath/walk-dir-private/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
