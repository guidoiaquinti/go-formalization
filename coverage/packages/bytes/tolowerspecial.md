# Independent review of `bytes.ToLowerSpecial`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/SpecialCase.lean) · [Comparison](../../../difftest/bytes/special-case/check.go)

Evidence SHA-256: `d623c56db863d83af039c19234f731663c3dc11f5ae0cff994930c85d082eea6`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b68c667c4f4fd3955f4dec417e686eaaf8057c494f27e60d59df0be9d182f437`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `504d9b78d6be112d84b62c8b9839653eff4028d2ad267aec1c21f80affa35916`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6426483f1791e9607abbf6f8bb5ae49487ae2b0e67743d8057a5138e11d82918`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d77d3ef9c3bb3be5e596af42e71113752cb391e4ef9a3b8610a61f081da1ec30`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d365c5fb9ad2c4848271a3eecfa59f249c61a0e758cf76f836f10ef712d69f10`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d5d425c12cf3105159c12ffd5a7854042433bc61dc0bc95e5be16439f1b2fc25`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `45960932d87c69de64b624a9dbf4147f60d7433e18f56c1e4d5dc6d7de28cd5e`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `d249cd43f8ee7e6ad01123c45de23847af8c756842e25c4577e2ead184cfc4ac`.

I checked the pinned declaration and its scoped Lean model against the previously reviewed evidence and independently replayed the registered boundary, seeded and reviewer cases. Go 1.27.0 darwin/arm64 and Lean agreed within that scope. The control passed the distinguishing cases recorded below. Sample seeds were 17, 2718 and 65537. Previous digest `731cbc76ec1cc16903bc2eb37ba7bccaa0c5cde8a8bd3be5999d47450fa8ab3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71d8c90d64cabb6ede875b09e6a189fc9b8308d17676cf4f023cb46fefac2adc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3a1b12b737dacd83405ebad80c365bc1d39a4980c36b00ace77dd384f31bcee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4d41b65a6b47eb44c047bdbd4cf9127a09d79b3cf5a3d3e40e691c04284d389`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7dfb174729776d43f3d06bb0f5e8a8ac450c6e029011b7d6d9826d5988969cfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ea8b4aed33029edb24dbbe1e2899985275dc0dbfa287161a906f616701e91b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9e15b18a5f15827d88b857e6da5fb3ee719f4b4384c39986f019f8b54cc943f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c318afe4d9286703df971b6b2a58e4f8359e6d534562af69cba8f8f4c64ce0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44f0a09634c553c02a70e9568a465bb6df80af06c2708c0e063db2257dd7bde8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c528ea32968d010badcf67e9ecab79e839e5d52675ed7248b5271b7647a9f902`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ffb2567b8f34a52eb9f1397d5ff0cff896275c7fdadd9851b4f3b872fb5ddf6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acf2137fefc7789b6dc639fd1c3de819c317036b7c0b625d8397401484b47470`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d165dce62e2c068f0facf65f13e8a53b876a1eb892eeffbac99d203344fb851`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8bc4dcbf6de96bcdcfb3972ad8861135e558918d196ba9bff2f115fe015b55f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fadbc0da476b34f95794e458711a71f02987e90df5209d8c7bb71ccdf09b95a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `528f5071351fa5faddbdcb2edc52b3322b0676061dab590bf36087710073e428`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3ef9dee97af465770d9f814f765653f1a1ab2ca7fab84e1bb1cdc60d70dba22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10d4b1a67a8eec349e88baa37947c7b488e7a1652913bc3c6fa785510e68b7ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53c583cb3748957bcf7af34be386a8ad13fdbd4de8b6e2b0fe7dedb1d1687a55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4aed33a3701f528c01d6eca01e56dc84601cf6e95a8b04fba22f6d86b3660e06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d2c020d77d3661ed3c7916a8193b5a68376ec7bbd51cafb5e0f1af676a55d56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e279dee81d5487554db9e5b5994dc8b09dd776331dadfbdd8c1bbdef67dc0f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `099fa6d13148e37e3af6484ce94680174f6e0509a31839440e6f1ee9d75870db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `558e989ace1528ef746bd7884c183594c3164183f39e62d2566ddd8306ba519b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e41c153da0fa4d11fbcdb65efe18d06427d404e71d6f522aad13aac312f1919`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `091606f670f4a72ebfdbec86efa35adfadb7334a2a309a0d1369ebad1bad73c1`.

Reviewed author commit `6762eff` against Go 1.27.0 `src/bytes/bytes.go:749–751`, `bytes.Map`, and `src/unicode/letter.go` range search and conversion. Tests a zero lower delta that suppresses fallback, Turkish lower mappings, and the lower parity of alternating ranges with a signed lower bound. An overlapping range fixture selects the exact midpoint hit. A custom alternating range exercises signed range bounds and int32 intermediate wrap. Native instrumentation also checks nonnil results, input-sized capacity when the output fits, and backing isolation.

Ten independent fixtures passed on all three pinned native entries and the compiled Lean executable. Using unsigned range comparisons changed one fixture, encoding negative mappings as RuneError changed three, and selecting uppercase for titlecase changed four. Replay using `GOTOOLCHAIN=go1.27.0 go run ./difftest/bytes/special-case/review` from the repository root.

The author compared 1,276 boundaries and 60,000 samples at seeds 17, 2718, and 65537. Allocation failure and exact allocator growth capacity remain outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
