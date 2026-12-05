# Independent review of `sort.Float64Slice.Sort`

**Verdict: FAITHFUL**

## Pinned replay

The full `sort` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Sort/TypedSorts.lean) · [Comparison](../../../difftest/sort/typed-sorts/check.go)

Evidence SHA-256: `ae4ab6af8358d9cb83b8125fb59d3712cb7c7a3fdc847d0410da93cf32a499db`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5beb9c3d3d7faba0e770d3265d9bfcf8f0b00c142c23eb61280ecec9aab9b2dc`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b58367c04477f1468914f05748a56819229b0b24d56e934033fea66eb01cf718`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8977017260639c466af5483827c5b1dad91ae1d6e5a5667533b814010ba09f2a`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d09db57766ea0c3e1a4629e828e3f1174bf903a2f7072b8328cf1c2c9b8e8386`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4d5610e1c9b842397d7e8dacff3a8d4d16763a8028824493fe12d94dd4eb5862`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6bcf8d03a9dc9674a8795a92ceff10258df769c79a8f745acf576b45a049df95`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `86ef057e531a02c41ff562e965ac200cc4e4cfb79cf111629fb2b62153e7adff`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `2647313c456d245b13ee96d0907078960424c5ca9cdbe177c7c7f6f00eeea05b`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `5cc0f275d6a8b34d51171ffbf746936ab72174fbb4d18f2059efae44374abdf6`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `965d7b5dcf40b8ccb06668031543f35c45397e29f67fd44b48bbf2656abb7fcf`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `19a01f207b98c032fce9900a583be0e34cd0e69cb64d6335c4fe5a8036f77764`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `71f83d7e5824ce4c803fd0981163cbe4187fb9e7771aa37032cd5e629f24e2bc`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `4910a057c3a463df8650c2671051248865907927dca79e6861e08cc86b0c61a6`.

The method calls the interface sort with Float64Slice.Less. The native trace agrees with the modeled NaN-first comparison and retains exact payload and zero bits. The shared control rejects raw floating ordering and an extra ordering between signed zeros.

Pinned Go 1.27.0 and Lean agreed on 102 fixed inputs and 60,000 samples using seeds 17, 2718 and 65537 on darwin/arm64. The shared control passed nine fixed cases across these declarations.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70faeaa80bd6b10a4ff2034eabdbd65b270a28a95c4e6ebc954d284586307f47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea0d6c4aeab23a3b56f1fa1008c1adf3bf5d38e63ac695433b3c92f214b188b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `355728f24b1cc9a1685558d9eea59ec3f45fe916f102b866a5b7f5a71f6a7a3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11337298b9cd63fcb8ed0c90f06b2dd7d44bd6ec4a9d584bd83e5f0f9c70a2bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ccb9caf5898923e89675710ded29a2edfb5192889cbdc1c6f3506a1a57f0f4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35c4a1a072baf57bd28f139bcd5de587bd600d941844c3844a62c93b01798b1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4160128d2009ef656f9109afe136e2052daf159136206b59958509bc3529e382`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43e06be85a9d40426508328e47a777a3ee7881d7fce3bc816c178ad72886d650`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0536356701ca5da556438f3c9bc5ebcfa791ec51a846d579ce9b1ca97228456`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1e842d277d8c2b84003e692de6d329d2efe4fb15f5a9ae90429319307d92bdb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90bc92a2d10ea4037e57e8e4e22149da5ecd80bac0ee91b012bce28795f13377`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb2c37d622e22adeee03f5bf76320e2ac6c1f420b612afbaac1101471c31efe9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4dd94590a842f60d96e39e30839893cf2c2fea08dee0f975fadae798cdd81d65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e641d0729cac269d0ff1f5a7bb397e2e90efe71e835ebeec2c5cbd1760f18a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4fe5d5a6924d971c28239dd7fffcb385531f83f29d17ecb7a69b1fca3895654`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7526b277b3330d904aa9d792c62ce4aa9e15b9a275855f16f682d99885ab2c54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a161c57d8625bffaffd142dca6b37c07da25ce8e08d5b6dbf8d73932a51b3164`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53c2eb81d7e6bd3d105b95a1bbdae2e9b9f4c6f99d0fa1f477da75ecc8773e29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `703d0e2002e02b53b84fadd7c585b88c16a253455530715bb73043fd09c37515`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `929511381f8551238c43e887d0fa1772d9f70df04adf6627680519699a2ba132`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `460d680dbcd08a76c1fb7cccae85a2a86b309e76ecf04f04dd963d854d2b6364`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0040b1b833805f8ee2055f79a423946bf338f0a187cbe85c0f6edd9661978a3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73064b4ef301887a7c2db35258ed42ee9600dd804e53c9a332760b99e3469c54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c44754e033d50a32ddc34613a2c48837cef015a85be0f37460c6e6d49c064e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f01a10407bc01b78fd06448c9234636a3d0a1f978f9d7fae190f023dbbb778cf`.

I checked evidence commit `a6a654e` against Go 1.27.0. The generic slices entry and Interface method use the same order with NaNs first. The model ranks all NaNs alike and both zero encodings alike, then replays swaps on original words. The independent short fixture checks exact NaN payload placement and both zero signs, with signed subnormals and infinities. It detects plain floating comparison and a rank splitting the two zero encodings.

I ran `go run ./difftest/sort/typed-sorts` and replayed 102 boundaries and 20,000 cases each at seeds 17, 2718, and 65537 against pinned native Go and compiled Lean on darwin/arm64. Nine additional literal cases passed both implementations with `go run ./difftest/sort/typed-sorts/review` across the six declarations. Exact float output observations preserve payload bits and reflect the pinned permutation. They make no stability guarantee for other inputs or versions. [Independent control](../../../difftest/sort/typed-sorts/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
