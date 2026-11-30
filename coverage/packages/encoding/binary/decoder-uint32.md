# Independent review of `encoding/binary.decoder.uint32`

**Verdict: FAITHFUL**

Evidence SHA-256: `2d5872eccd112fc2fb1ed276b257dfdea2bf4c5e1c6036dd7b1fe41d137f5f09`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5b5c7c65df4c68d33c1872a6b945b5a2df9e0ef6197a11519c4c11c05abf045b`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `20822a7762cb00116e06835ab3e1c76499cdbed73c7190e36a5686c562025a6a`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4b9344e4a6b42030aa035858937e4f9d40a5ad357bc2126083d97913c39777de`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5004e2a64dbff3364da6f94f6119624c56e73e12818641ccac8868342f6759cf`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `181f235a33a5e9434882084954e48bbcc97351ffa061615ce58cc5aab4b19a48`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c99c4d4c7a5f73d9dc0a890978acfd415e36aec01c6a12ed78cf111183270ac3`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `0e040e906ebe62a0ffd0086fba510ad1f66d2c6dbea428723b0abf325900a467`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `7838f08f01dcc4bcdfaaf6871d8e7582bf842ecc01b83f66142d5a14d946cbe3`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `9119e5d303abeb50916496e3511b1bbf29c9dd3d268ff1750795d0f5699f9e15`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `ff6cb358c3054c39c768c8436ce226aaa3fe72f6e07abb2a7f6a11ce8f2ce5ea`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `448a03fc4dc88e71040e6eee925f3c77f2137cad2ae3c37fd060049c92d51659`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `8e6404f35fc7b46315a4f3ae1fe88e9f5e7032825e27d6a756e440afb75a27b0`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `732ee84d5d6abcfa53bc65a8914e2f79fb34df81a4719ab2c3e39aa09aaf529a`.

Pinned Go delegates to the configured byte order using a 4-byte two-index slice. The backing capacity beyond that slice remains visible to the callback. The offset changes only after the callback returns. The Lean model represents the same slice checks, byte order invocation and offset transition.

Pinned Go 1.27.0 and Lean matched the independent oracle on 1,995 fixed and 60,000 sampled cases per declaration on darwin/arm64, using seeds 17, 2718 and 65537. The shared control passed 15 fixed rows and rejected six mutation families with counts 12, 12, 12, 12, 3 and 12.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5d64b47d3a0a36f252ecf7396796233d19d6e63d1c13f15dd9cc6a0ad7dc5ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f72d769395f3c2b2a3e5889ab61d39324f8fc0b9896b0fc57ea23189172ee948`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee64aed4421fa25fc95a7a52daeae9d6831663cf08d6488b2f1edcb85269a451`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44880eea7f257a7d8b5ee75624572b8badcc17d5eed8e6dbf3b51293e32f6a83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fe9026c134f4bfef96384474e2ffd59ae90376d9d8673ba50e23d6d3b59a8c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `959f6eb0736bc0e8db04203a0b690cef3a56c1cc39167679b44124b08856ed17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57347feaea8c7a0b6d07510e54d44760df6c56e54aab2efc378e0908c4fd4892`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6512e0ba456b98ca0af357af4d05fa36929cb91435c159f2700002cad45d8bae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `528a7dde34989d2a61176147b3e5d917a3c07f638faebc3f4b032329c0634cfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3a6be26f8e780223e3c043b925bc72437b0b3791bb7b4875ac741f1d683d5c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6717f4e2061a3ff33f933ff5b26d8490425ba43738cb6a90654ab65a1c68d45a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d8af822ab540466e684d7bc31b734755388df5e24660aa057148d18708bb983`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51a924e81396203cbc95b1f24925f427969afafbfd5be64ed08e97f4fa0a56c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0f87e85ec95bbfdb91126d76a7742ce70d87f1e5da3e63adef8c45a236b774e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dac7dc4ad665ab0bf90eaed52501f257d60276a0d5d9d53aa8ae2ef24c5cc6a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09fa906b7036a033c95dc6e220911656930e4dfad53099edd410b9bc8be2037c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `408626cbf6cf3da1af8ef84feb8cd07ad329a4093892fa3e3b89060642d889e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23a34d211565d3d14c34587499c911673c50f11bdeb07b89ad77d91cf0804785`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c65650e1dec7c0b52004981a8306a3c1aecd68d2e2c8b8565402f0ea091feea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `474e79d97e2a04754612730ead3035b721dccb92cbe4c4271100447011e30343`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e50b9f9c87388912ce12570605e5e02de47e1e7169af5e4a8779d4e699ba62b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70a9db3aa199b3cf8c6ea00b967892eaf3d1bce0aa730fc1377fe1d2e4aaaea2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c996ed389d439149b8a203a99987eb0ccf5a7f7c7b285854324ce1741ef38f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `720c4e181c1589d9eea2d474b16e044518978d2ca5d8e892b216186ebbc70430`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `502c5760fb1b5cbc6c7d33955c36cb99a2a8b71333dbb706edf36cf4af72f941`.

Go 1.27.0 calls the selected ByteOrder method with a 4-byte, two-index view at the current offset. The view is allowed to extend beyond the logical slice length up to its capacity and aliases the original storage. Offset advancement follows a successful callback. A delegated panic preserves writes already made through the view and leaves the offset unchanged. A bounds failure takes precedence over invoking a nil ByteOrder. The unsigned decoder returns the delegated word without altering its bit pattern. The pinned Go, Lean, and oracle replay passed 61,995 inputs for this declaration, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Encoding/Binary/CoderWord.lean) · [Comparison](../../../difftest/encoding/binary/coder-word/check.go)

Five independent rows for this declaration passed. The shared control rejected checking logical length instead of capacity, committing offset before delegation, rolling back delegate writes, looking up the nil-interface panic before constructing the slice, and capping the view at its width. The signed decoder controls also rejected zero extension. The scope uses nonnil constructed coder receivers, the built-in byte orders, a nil interface, and the registered deterministic delegates. Other delegate behavior is outside this model. [Reviewer control](../../../difftest/encoding/binary/coder-word/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
