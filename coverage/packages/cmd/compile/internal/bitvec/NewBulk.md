# Independent review of `cmd/compile/internal/bitvec.NewBulk`

**Verdict: FAITHFUL**

Reviewed author commit `7fdb093` against pinned Go 1.27.0. The 33-bit stride is two words, so three vectors allocate six. With zero vector count the allocated word count is zero and the stride remains two. The scoped Lean theorem passed the axiom audit.

Pinned Go and Lean agree with the independent oracle on 901 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures reject seven incorrect observations. The scope covers feasible valid allocations and constructor-produced bulk states.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/bitvec/construct/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/bitvec/construct/review`.
Evidence SHA-256: `ad23dd63970e47078371c09eeffb54baebaa5d7d7ebbc21c55c8b3f915417d13`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `195fea81ee5646d08e663e73456a2de6e51687d13efcf1bf9435a6fd076f57ff`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cccb7459185285c5fd0d8e83c160c06d577abae1502f0f8d7200f23712c757d7`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ee006d0212846ec9dc102ea36ddcc3c534478566f4aedb211da96bd6d97e46b6`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `50f7372b6c6ea6474e48b3d66d65a86cc80f6477a61754914697a0a799a825be`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f19fd2dc6aa03e4a8784f560b596bae0c406da339b587c2791dd324885a591d8`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a85014f8ea47d324c7e4fde9902d492780d4acef2e42c80aaee4b988ea674113`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `d87e69e19aafab1427672a45131d72939afcbee3d4d8d3c374b8cdebdc076213`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `a8ee591236ebb6959c98b4bcd93a7f7b66ad0c3124c435c8c82b133a52b041bd`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `f208c065d111297e760f655b03a71e26805286ede566b3c3cee7034fcb469f1a`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `c0c2242980c233e1298aaaaf67bd79c50d11ea3b35e4f72f1c15fa202fb62c3f`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `0c69173a139e58b3b08bff375330dabfe36529e012ec7a699d2ca09487cd7053`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `37ca3fc054fdf823e2adffc817ce89782a37343952de2c19a004f7620e7d65fe`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `4548b8d1499c9cdf59ff2f5202d9b2e6b298aa0b02d1678bfded9fd84ac02ea3`.

The pinned constructor computes the same ceiling stride and uses the widened product of stride and count for the backing allocation. Lean preserves both metadata fields and the contents of the zeroed backing. The controls rejected dropping the stride from the allocation product and losing the stride for a zero count.

The pinned Go 1.27.0 overlay, compiled Lean and the independent word-interval oracle matched 901 fixed cases and 60,000 samples using seeds 17, 2718 and 65537 on darwin/arm64. Four fixed reviewer fixtures passed and rejected seven incorrect observations across the three declarations.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6465f07638b5bbc831491ae3121e4920cb071186fc3f0da571d9ba57eca6031e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59f0940e103704349d1c98d8b3a6e12ee1b16f7f6b9a110a79ec86b7d253b646`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62d06c6de660fefba391c95b31d24e786bb350c705c9180f97a6eea8e62e2ee5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e6b8fbb47406fa5247623a180de4b4d6b36e82dab2f9d8c38a81f0a366f474d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4570d92913f155848ad0737ac24ad875461c32b9b6d56c7dadcc6786382e653f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad81d76492a9880e1f246403b859e6cf6fb235902fe09c9ed2e0a2ebeb879f36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f59cff4d7a5b6870690a7607370b4d8cc5521788c9734e0ab80a62dda49b760`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `142c3c50e328576ba84f7a025070f4a8670893ff378dab6577c0e2c6858c7342`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2d1306755ad9a285bb59eafb785d1ba249e13d3cec0e8bf5dfac5a99e7bbc55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bd0014d7a5f9a38de1cd57e848f832cf9817fb9d5cbfefdf039ad4a0dda3267`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cf4ff710918abeb666d833ef98f62255201206e0ed0e1004da9687f5ab3e76b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fdb38f84c6207ab29f72e10d546310ab358bca69ae784f8441cad914d6ae224`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e4c975871aaa9f2f16d3ca7baab3b19a76324b55390aadd582deb42ae573455`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e92b89f2cbc1b8ddb2d924eb2959bd3d0947fd1fa5459a1f5835f4308a0baf73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e4b236a767b1379b1958c4afa17ccacc213713881fa482c37c877a1b7f855b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2addee62557edf86ed2ab63c21cb709bf994a391c0ddb6f9173c276a35546d01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `716e8b5ceb2dd989219c0e1fe165e01a77ee4a1a4b89235454c23a6df9d08bda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6d894d88f439dfbb880bd0d43a540904d2e88b640bdc3362d746f192230b9c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2086da5268fa12f4ef451625ae03cd705af8ff3af81582c0a0a0c4804c7b89f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1d16a0ddee457a9ca52eee12a6080eaf99450b26ae30a445a9cb305a7646820`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6889a89ff524a2d9966bd0e7570419f209f5f2d678c2761a06175e2be809f54`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
