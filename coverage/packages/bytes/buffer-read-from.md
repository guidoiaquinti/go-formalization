# Independent review of `bytes.Buffer.ReadFrom`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/BufferReadFrom.lean) · [Comparison](../../../difftest/bytes/buffer-read-from/check.go)

Evidence SHA-256: `45867f30e329a485b181653bb982044c03317517d9d8ea883b535c6b05085089`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ebb568cd27d86ca3d0f07345f130b895120031cfec79920792c4096f1d6c7e66`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5ef2afde687ae73cb53f029120b4776df8b920bae6a60cfce072f9689cf90cae`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5cd4ea61b5e0d5d7a879bc8f33a13bc71ee10814de958b1006b627ddf43711bb`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bd7d6a0898fc97ff0278e8cfefed0d197eb0e747394ee9a69840c804c380e61d`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e7cca7ad0a07b048c026e39409b16e83f6db7fa7c39f76bd4fe4df3d82d93fc1`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `63a3eb9f00f91e994fabef08ae12eb359db1ea3754fb983512966f6332f8dcd6`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `a8a19b610e07e3f0e15ef44a4ddc76690b596a9b26d36defc2fc75c92e6fd40c`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `773de6e965cee0209c183b8738cd8e883910496c928306e88f403e515b21d01c`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `fe3b9051d269f3aa40a815f4f67e8867c9c24c0ac1a50851845100217e0105ba`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `028fba2b86ab2e685d886c65c0ca8f5a29733b008052819adcbf5e07ecf48be2`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `5010e45e519b6e0d771e388f820263278ba589b7b42e7c4c2bc0930ad5edb1a5`.

I compared the evaluated model and check to the current scoped files and independently replayed 5,242 boundary rows and 60,000 samples at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. The registered reviewer control passed with the observations recorded below. Previous digest `7aeb1b416066bdbf93ddaadd83012d5ce5e1a548e05aa2f6a131e849dfed8bd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eab5ba21e2179341b37814f1b94afd4b82665925d980e33a1814a51ce02b5a43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0b13b4269f91963a1c72fefeff7775150705add84a8a35a388cf2e95e272cae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43d9d7a46eebc409004d0327ba58e3b3d67e75f75e6bc0259d694f11b35e21de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b4798b489b67804fbbe8310ccbd3f3e7c18fb506c88615a0096dcb8a0cc9091`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7950546d561b20382720fcffbf9275d4c2d95225264f8d3bb92c1faab49ca77c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27faa5d7d16d9b114e1fb64f24bf70a6eec9d31d47a6f936a7a626b34634e0f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46a5f58d1acdb2f97159bf99003b3dc8f28d69c7d2eecd650293f3e0fe868d4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02615406bbc0baeed636709fe32b833267471b4fc00be82c8949902114572e3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86b0169bbde5a7ec26f2ed215fea80aaf0db7754ff185b02621d2e447790569f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e6bf3a3f1228de37b1763e2689da9ee9d2d5de0a23bfbf8867a80999aa70043`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e26b5d204782ab6e7d095488cea3da2b7ca502706e16b817b28730ba2b7a7c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3e38ce3592e44647e87b6f69bb55e68fec0e804db46b4de1cabdc3e50908b55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03611393471f14b192ad067cbe75d9017a9624e011487da5cee9cc8012e34ed5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91561fdb1971a331e02b36eccae73adbee164fc13995402742d0243810457421`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e00b0f465f529ec0729404596bc4d8801efcc4ec1d86da7f7184ce78a27ad24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `044bd463f6722f10b12314f1ab5921ab679194b61b4af1ae57c42b9ac6e82ea3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6e05471dca6d0ef1bc8b21928fed75e92b61b9ed6548f1c7735e2ccd04ea5d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a8456d1ff1af81d664700451ca396a834cbaac37d0193a0f4f8c614a12a1933`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fa1e4e66912cb766a24c69cf18452f2907735b408df8f86caa6ed10a1df75d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24370615cf8f4e762ec876f846888517d511baff5dedb5538a15bad38b922d9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbcfc5c7d5de3ccabc4cecf67332edc5a47483babd45eb97750eea510c59035e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ef98a674ecfd9b2dbd5a63c7bb4915a568496854eb3d5c9bea660f41d8beb86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d74b80a413619e1d6ba708f830039a1e63eae9c6baef5d3cb2ba674d2b85cb7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba990921dc6ca6c7552b8bd66cf1d28f6bdb4ee245443256c7ac4b0ff27a7218`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `587ed09fca16e9682558e0033875c4d3f441cca8f1eca3a9a77be8b713e7ddd2`.

Reviewed author commit `1af6399` against pinned Go 1.27.0 `src/bytes/buffer.go:224–242`, including `grow` and `growSlice`. The first read clears the flag and receives all spare storage. A reported positive count is committed before processing the error. Only the exact EOF sentinel is suppressed. Negative and oversized counts, or a panic from the reader, preserve prior commits and leave the reader's uncommitted scratch writes in the backing allocation.

Nine literal fixtures passed against the native private overlay and compiled Lean. The fixtures cover a zero-progress write observed by the next callback, EOF with data, propagated error after a rounded allocation, sliding without clearing old scratch, reset of an exhausted buffer, nil receiver and reader, and retained scratch after negative count, bounds failure and panic. A separate direct Go fixture returned a wrapped EOF unchanged and committed its byte. Dropping the EOF count changed two fixtures. Discarding scratch on negative read changed one. Changing the slide threshold changed one. Retaining the old read flag changed seven.

Replay using `GOTOOLCHAIN=go1.27.0 go run ./difftest/bytes/buffer-read-from/review` from the repository root. Author evidence passed 5,242 boundaries and 60,000 cases at seeds 17, 2718, and 65537. Scope covers legal buffer geometry, finite non-reentrant scripts, and exact allocation classes through 32 KiB. Resource-dependent allocation failures and unbounded zero-progress readers remain outside the native comparison.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
