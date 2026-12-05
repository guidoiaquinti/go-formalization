# Independent review of `slices.insertionSortCmpFunc`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/LocalSorts.lean) · [Comparison](../../../difftest/slices/local-sorts/check.go)

Evidence SHA-256: `fee0a128e03cccd1915e9bffd267998f139229d0d68b39398b77ca043ed9776f`

## Independent review, 2026-11-28

The source compares successive adjacent values and swaps only after a negative callback result. The native control rejects rollback after a later callback panic, preserving the first swap and its trace. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `507ca0c07382f9b873f566952be6d204e318572ef46d0cb5174bb7c63977e0e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d50b06c3eece8b6d841502c97add6596d6147034ccb714462debed24779d338`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b1a3fe941332f193fcec9633c7a8b4e49ca3c874fab6f137e0b8a48411a3c05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95cc565527725d41475de5a6992f7bad28ab7aa9f3544c775d224b52bf11e6ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71af83212dcdc90714d69fff9e5f8146dd9b57e978fe9584e04e6e67726a2366`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbf3f8637c919945e7e1d95ba83d31ce3cb4048da4a4f7177feeb595dc1d0db9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `125a3ac37d503d35abb7e25be9f401b40af2321ba51e7adc3305d4b2f76853e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5dfd6a0902f097b3e7cf0501c52d752957a10d66e431b966c9c6388539a09398`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8552552ee55253cdaa498be26359ced04352af7bdfde14edf11968c3749b05f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c50aafe8ec737b9dbe99ba33af5ecfe37728289e0a9c0961d9fb72abaeccb7b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d263b350be24976eb64177a16c10d73776da920ff35bdbe3c1530b7dfecea82d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e903a6bc3b2f4fd44b2e1445c5b157c4d26b5e3d7c9643cfc7489e6bdd9e3ba1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90dbdf71ba949cab02f931fa8cdcb0039a4864f4e695c1f841be9658089c94ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0b699a82c930131879278f1103390bcda9a89cc35381beb67e643de802f024a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f42ac2082b40972583cc1e540ebf498a8420d5e6bdbec7de6ff0d8e9394bbc6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `342d124fb30ea2bc0292d06888fae1d04e11e28a8cc82b1b6498cb5b3ed647ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d33e31f3de12d7fa6685dfcbd1290780baab9c380088163f228cf769ac75728`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b95e5f7bd64d4cba413b1da723af066c4d801f58c7bda92874c3cdaa56cbb10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `896710474c9385ef715c16f90c935a617c2e08b31564b6efb81ec2f913e00220`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `931f48708151fd4b510743bdc93a61941c5eddbf61393bf4e82deb7c2b083440`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc0927dcdef9d72402dd6d654ac4de20205eefb64e8e47082518c8778a264d4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6638868623fd7525751ab0eb20d044b54bd508fd61beec4df7ddb5f7eb04de0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4fc456e0c00edb6c242ab6acbfbd734ef80adf7db52ba74ff480cbf2fc965bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `171c34ebafdeab16178232f62f9b483df3e78b95a8c3c0514946bb706f665aa5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c99d89e1cad6c2f55037a1c577fb897e40023c8ccba3852ac6962c04885a788`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b620615cb2cf83bc6b571b08c05dce092d808f78c314370975d09bece404c462`.

I checked evidence commit `d508653` against the private Go 1.27.0 helpers and their Lean counterparts. Insertion walks outward indices from a+1 and swaps adjacent strict inversions back toward a. The independent descending-subrange fixture preserves exactly the first completed swap when the second comparison panics, and a singleton skips the comparator. The source and model keep changes inside the given subrange. The model carries the typed panic and trace while suppressing all later comparisons and writes.

My `go run ./difftest/slices/local-sorts` replay passed 12,963 boundary rows across the three pairs and 20,000 sampled rows per pair for each seed 17, 2718 and 65537 against the pinned private Go overlay and compiled Lean. The independent `go run ./difftest/slices/local-sorts/review` passed six literal fixtures, two per pair, and checked insertion rollback, sift comparison order and heap drain exchange mutations. [Independent control](../../../difftest/slices/local-sorts/review/main.go)

The native observations cover valid int64 subranges and representable heap indices, plus comparator scripts that may return inconsistent results or panic. Callback mutation, invalid bounds, signed index overflow, concurrent access, and other generic instantiations are outside this replay.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
