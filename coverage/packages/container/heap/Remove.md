# Independent review of `container/heap.Remove`

**Verdict: FAITHFUL**

An independent reviewer confirmed the registered theorems characterize the normal-return callback trace and checked the pinned source. All seven comparisons (462,634 profiles) and seven controls (37 fixed cases) passed on Go 1.27.0, darwin/arm64.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `71f80c9eb897c7e46fc92d75e00cdc8ecc4e8763810c029e619e8a0a8784e2f4`

Independent revalidation passed 68,984 profiles and the registered reviewer control on Go 1.27.0 darwin/arm64. The sampled profiles used seeds 17, 2718 and 65537. The reviewer checked the normal-return callback trace against the pinned source.

## Current revalidation

The trace handles the last index directly, excludes it during repair, and uses the remaining replies for the upward fallback. The controls distinguish all three choices. Go 1.27.0 darwin/arm64 matched Lean and the oracle on 8,984 boundaries and 60,000 scenarios using seeds 17, 2718, and 65537. All 6 control fixtures passed. The claim covers normal-return scripted callbacks.

Previous fingerprint `9bfc28ae9699e99688ea794f498f6b9372f5b43e1c7bf167c39e58b0d84a444c`.

## Independent replay

The pinned Remove skips all repair at the last index. At other indices it swaps first, sifts down below the former last index, and falls back to up only on no descent, preserving any consumed Less replies. The registered theorems and independent reduced-length oracle agree with this trace and the returned opaque tag. All 8,984 boundary cases and 60,000 seeded cases passed. Six tagged Go and Lean controls passed, rejecting a forced last swap, full-length sift and omitted upward fallback on two, one and three cases, respectively.

The replay used Go 1.27.0 darwin/arm64, with 20,000 scenarios per seed 17, 2718 and 65537. Run `make diff TARGET=container/heap PACKAGE=container/heap SYMBOL=Remove`. Scope is the registered normal-return callback behavior.

The independent reviewer checked the integrated Down and Init proof additions against this declaration. The executable model, differential driver, and review control match the previously reviewed evidence.

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `83b04dcc2622eccec15e7c1fad80e688834b5d94318589dfedc7251744db4ca6`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `95a0e8bc7daaab32b0097c98be77a98d57a6a4ce737b56e51d7bceebd6a791e6`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `6e8d5c89352cfc92b4c1d587b64960c0adf84925f1474d07eceb240775b10283`.

I checked the shared-source changes for suffix array Index.Read and the filepath controls. The heap package evidence and shared tooling match the reviewed sources. All seven heap differential checks and seven controls passed again on Go 1.27.0 darwin/arm64, with 42,634 boundaries, 420,000 samples using seeds 17, 2718 and 65537, and 37 reviewer fixtures.

Previous fingerprint `d2d6f4d0f347ec95fc53f8cadde81f8f28edda32670ed8edc7d5072171c9eff9`

I checked the shared-source changes for the ZIP package-level decompressor, URL UnmarshalBinary and filepath controls. The heap package evidence and shared tooling match the reviewed sources. All seven heap differential checks and seven controls passed again on Go 1.27.0 darwin/arm64, with 42,634 boundaries, 420,000 samples using seeds 17, 2718 and 65537, and 37 reviewer fixtures.

Previous fingerprint `0d871a60b8e010b3699a08646542e36cbbd4e67b35bdbd5b63279ab710a32ec4`

I checked the shared-source changes for the ZIP decompressor lookup and package-level URL join. The heap package evidence and shared tooling match the reviewed sources. All seven heap differential checks and seven controls passed again on Go 1.27.0 darwin/arm64, with 42,634 boundaries, 420,000 samples using seeds 17, 2718 and 65537, and 37 reviewer fixtures.

Previous fingerprint `a2beb7182fefe3992a4abc3badae3718811a28a8fa05ab6c686eeb7dd96dd1d5`

I rechecked the shared-source changes for the URL joins and ZIP raw sections. The heap and shared check code is unchanged. All seven heap differential checks and seven controls passed again on Go 1.27.0 darwin/arm64, including 42,634 boundary cases, 420,000 sampled cases with seeds 17, 2718 and 65537, and 37 reviewer fixtures.

Previous fingerprint `071117346d752e7678edb5edb91085881d458793e1f1e58be957b523f217bcfe`

The shared fingerprint includes the integrated ZIP offset and URL path-resolution changes. I checked that the heap models, Lean executable sources, Go drivers, controls, check helpers and pinned toolchains match the last review. The Lake configuration adds the URL executable. All seven heap differential checks and seven controls passed again on Go 1.27.0 darwin/arm64, including 42,634 boundary cases, 420,000 sampled cases with seeds 17, 2718 and 65537, and 37 reviewer fixtures.

Previous fingerprint `96ffe0a90573dc740f206820a571e495e7740513ac94009ed57ac3cca4d3f0e8`

The shared fingerprint changed after the ZIP, suffix array and URL submissions. I compared the heap models, executable sources, drivers, controls and shared Go check helpers with the reviewed versions. Their contents match. The Lake changes add ZIP and suffix array executables. I replayed all seven heap differential checks and all seven controls on Go 1.27.0 darwin/arm64. The 42,634 boundary cases, 420,000 samples across seeds 17, 2718 and 65537, and 37 reviewer fixtures passed.

Previous fingerprint `dff12e73a7f44ab97effecdbaf4f4f88c23e86d3478440675b088e59e0ccebf7`

I checked that the synthetic Len event contributed by the reused Fix model is discarded. The resulting callback trace has a single Len, skips repair for a last-index removal, and ends with Pop. The full-length repair control failed one of six fixtures.

I reran `make diff TARGET=container/heap` with Go 1.27.0 on darwin/arm64. All seven differential checks and seven reviewer controls passed.

Superseded Evidence SHA-256: `bf4a5d6607adc21092a2d994d31683892e789950190dbcc9d828c6ef0ef32346`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `118dbbeb362b80d25ea5249d2b269bb182baead2b1c14b05571be9e63cbe54d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0b091918f6176d2542b7b147c5f9b1fa129c232385f1831105a9dc4257e3382`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22338f5327a3934322c88b1857b7933292060220831cfd21c5501fcf22111051`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3220e293ccaa5d5fd0b95f8df4ea03865a6931d6b35cdfd815c37337484d98d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a3acdce548e613456171f1730908518217bf99e3a9d36529d646b31d6f42811`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e30e590ff1a83961a7eeca94aab3ba0946cd1e25c2578ccf00d7649a5aa6dabe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4493c5b2adf84162495f4c6836b1205184c0000db535957743d0c82ebcd922a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c241dc2b7e0e678ced781dd5f7f865735f6a35324297b8eb58993b3e2b854c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `756b1203ccada29a4f385fa4e25b373037050a049432b057fadeafbb770396a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f549ea9e3af792c9d2ded5b2b4a4e8055e4569a6751bbdb2de30d8a14497a01a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58beb6dd02b6ec616878ec65be11750d3a3241cba65bece68e85ff4cda066c0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8372bb5f79da3e1e7f2dc79c26067f7ab9b1515e86f9328de9f62a026e817b7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4094f7482c1243267f79cbd172ce65c8d19e136e8e3220e066e1e3b0d626c1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03649fa2d2601201b45b203ebc8c270cc88113be6b92f62fd6ec9611906d516b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `487993b2f2b6207455c54c539a5f4322567a1f713499d79cc9014e8e16e63711`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c29273d87621307c3d827167a9080f502347258af01dc36cb3f6b746db2e90e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a959f6477e3e6682bff0ddd6cc592fc9fd4736ee06282eef97cc27f45a3def6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63e4c487b8c4833524e2c2d41da2c918f98763ac2cc8244f7d66c84a77df20a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dfdda8c62e787edd5d086c853425e984aa84fd87307d7ba45649797c567c650`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d742d7482b3843b3d66e3009fc2a527a737751ba4e3e6c38a505f4c9eca69b52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a811ce1d91d46b29dc32593c65973fc6a0030baddf8a399449d2033edcb3af3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a21eda81bf3adb6558bee8372506e2676a466c18ba0d8f3e7e5b8600e7f0e7be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8e53455fbb5245afe28b295da19a68d2b566ace180dcea7a5e430f7625d17bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6cfc48c3894b18d7bc10f8a245c6ffaca3a3cea9e1f8d145cc7ae993ed09304`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eafb45312caa33ba8afa65d54dcc179dd312de5e5a7db3526979f81c446c1ccb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9fd562a02311db77c8ce847f131d87fa0022300aa288bed3cf80f89f68ccd47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b9bde42e0894a045785253210d901da9f95a75248f55c4702053e9212014138`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `609afab519d4a3fbb134e00ea61d5c51c041d2fbb78efe9bd3abfe9dd7735b97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0eed6ef3e1357064a4e59714a6a956f120a6c183f92f2f7d866b55cdb4061ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f8b71a2b6de1a88a37fce8576f70c4260a0937026509ba61d612557b9dc2eb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b853fce495d8fd86f195920eafa482112a4d905c1f1214149f6b1505954b4d0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbdcc0822ef33822c2da2efa8c849fafa12f099a8a101c08c6c2b50e9acdfa11`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc7749958a082aea789e15e06165f25446d444a17f8216fe7f01709b7e0b4f6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `414948677ae690dd78136bf3d1fed34eaacc0b162edca48f6313f66d1c135ee2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3403ca2f9e0974b0a8078ded48849ef6f7bc2b33b0290cea9867aa9aee4fd364`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c94c716655485c4c168a96f613144e9b4085088a39fd964937fcfe5736071ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e9652021a3494780175b97913653714a4a11e3005491eda8ed1699224a82385`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c84b7580c3a44ad1ca22c634ea0338e8aab3d1ec8337f7c6719a60f8ce3fc895`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34b91deeb523f7c6251dc346c3f916715474dd123228c83cad1e55a37268f707`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc058c958223e259b28451bd439439576f989ff264262717c486a8295f648425`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebe4950cbcf00278f58187d99c5d49de1dfbf314ad05653b5a6b45d1898456e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e76a8c76a64eed4ef0bd8ba9de5763c137fa7b083296b44ce4e49c8d33086691`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7244fd1eb8286ab297d3beb38ee8649feb82d95922f7194437a2f999905280e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b7e167a4b49727cfcd99d98d0c0aaa77d7ba0c2f59358b0b8d147b961c732b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffd73189a2a5d8c457c3bf8d8ced90a73b733d72671bed10c43066d0c32d0a4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `637d07a0439fdf462e95144adc292f5f1e86592ec401714cea26a8a530825a1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad5d416f390d0f192f8b0bdfb76acdce1ed2437223058eb529ee6152c2b3bfd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac5a0850e0d1cbd3bf1e571e40ec30b18e8ac40f3ffa53338282f808ec065937`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8af5efd28fc73f623a47c61ae3c2542bebfbc9f08623c2c9fb7fffe51585894c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09d18e8444f9e386d733785b81493d942d6f395f1c2bcfa2a63978a2394ce0dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44150f967ba67f788dfd7965cc1cdb9500dc1fd0414d1f5921cb44b06ac2a9c8`.

Go 1.27.0 obtains the former last index with one Len call. If the
requested index is already last, the next callback is Pop. Otherwise
Remove first swaps that index with the last, repairs only the reduced
heap, then returns the result from Pop. The repair tries down first and
uses up only when down made no swap. The Lean model reuses Fix with
the reduced length and drops its synthetic initial Len event, so it
preserves the pinned callback ordering and arguments. Arbitrary
callback panics, invalid indices and backing storage outside the trace
are out of scope.

The author check passed 8,984 boundaries and 60,000 scripted cases
with seeds 17, 2718 and 65537. The independent control passed six
fixed tagged-heap cases on darwin/arm64. It checked the real removed
entry, survivor identities, heap ordering and exact ordered callback
trace, and replayed the observed comparison choices through Lean.
The fixtures include a singleton, a nontrivial last-index shortcut,
a former child excluded by the reduced length, an upward repair, a
downward repair and duplicate-key identity. Forcing the last-index
swap, using the old full length, and dropping upward fallback failed
two, one and three cases, respectively.

Run the installed control from the repository root with
`GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/container/heap/remove/review`
after building the model executable.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

## Independent re-review

I checked the scoped model and theorem statements against pinned Go 1.27.0,
then inspected the current differential and mutation control. The model
and its proofs characterize the claimed callback trace for this declaration.
Delegated helpers retain their own proof obligations. The current target
replay passed all seven heap comparisons and their registered controls.
This verdict covers the trace and value behavior recorded above.

## Exact independent replay and proof gap

The current pinned Go and compiled Lean replay passed all 8,984 boundary cases and 20,000 each from seeds 17, 2718 and 65537 on darwin/arm64. Six tagged reviewer fixtures passed. Forcing a last-index swap, using the full length, and skipping the upward fallback failed two, one and three reviewer cases respectively. [Comparison](../../../../difftest/container/heap/remove/check.go) · [Reviewer control](../../../../difftest/container/heap/remove/review/main.go)

Changing only the private `comparisonCount` case in the Fix model for `Less` from true to false preserves all Fix and Remove proofs but causes the upward phase to reuse consumed comparison outcomes. On exact input `1 5 2 3` (index 1, length 5, decisions 2 and return tag 3), pinned Go emits `3 len S:1:4 L:3:1 L:1:0 S:0:1 pop`. The mutated model omits `S:0:1`. The wrapper proof delegates the repair trace to Fix; the claimed trace depends on an independently constrained callback count there.

## Independent re-review of the repair trace

The new `remove_repair_still` theorem specifies the initial swap and reduced-heap trace, then the upward sift using precisely the replies remaining after the down-sift. I reinstated the original count-reset mutation and weakened Fix to its former implementation-derived theorem. That dependency compiled, and the new Remove theorem still rejected the changed behavior. The exact compiled replay passed 8,984 boundary cases and 20,000 each from seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. The six registered reviewer fixtures and their mutation controls passed. [Model](../../../../lean/GoLean/Container/Heap/Remove.lean) · [Reviewer control](../../../../difftest/container/heap/remove/review/main.go)
