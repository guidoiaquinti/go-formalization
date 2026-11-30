# Independent review of `encoding/binary.bigEndian.Uint32`

**Verdict: FAITHFUL**

Evidence SHA-256: `84d3bf0585b175b551a8abe47f97d74a59fb6ce9ac131095229d02ea13f2b6c8`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `017a72be424b62f03293494a6c1afe55f008e9b236ee6ec6410e3809be6fea9d`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `704021021268a1215b1bc240f1bd2b8486c2a4b39dcb9e71b342c4f5c890c81a`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b14a46dd5bfdff5385264dfd23591a996f8a9b4b51882ea4d430b4ed7e5132a6`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2bbaf9e18836a82d9444440beca86d28bac5ec5e1af7935bb6739d1cb262b94d`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1aa02701670d7344dcdb1e8519bc8102e37e767924a6ce85674132f078df89c9`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3699a825b25e45c1539d133191381b67375dd7bd78d72eec8b8d9dfc568a72ed`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `707f95afe270558d9d07c0fe00c2bd8f05e3c115bd2c1421a82746f5f079420f`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `1ec28a0438f7319ea992458d4dbaf55840ac40b43124c82423f1af7ab3fb3173`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `b996b0da72c68119e0a86608a8c49d2735ce6fde6a05b830ded831906461ab21`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `fde6b935495d12d0fe276240957410bd56617f2e73d6c80f2a6165358d41e50a`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `310ff3e3bf9ccbd68bd8ddce982eefc429d2e369c5f17296b437dc4bbe5be290`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `ddc7b90d78c9fc909d886c5ffb91ca6fdc0c0ef0aa39d8ac3794cfce52c499e9`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `005bef2042ab45abcdf071d12d0d71f09a7158b6bef02d9fba6ce362a98d3ed3`.

The pinned source checks the final required index before reconstructing the 32-bit result. Its disjoint shifted byte fields agree with the Lean base-256 fold in the corresponding byte order. The two Lean properties check short-input failure and prefix invariance. The differential compares complete results with the independent bit-position oracle. It passed 68,100 boundary inputs and 60,000 sampled inputs across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All nine reviewer fixtures passed, and the opposite-byte-order mutant failed 4 of them for this declaration.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddad2e082626b93b96c48e2d21a7241a13d0ef938c41f4e6b7665ec289914189`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4aeb3b039ef40cd7581f57fb983aefa8ecab70080abfce481464e9d1a05dc7bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b2dafedc86313b0770c36ff70710ef2ebca26194b7c35bc79b75f3594231557`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f39101f7be1ea8cb694bb7353866b4f16dabbab40df6320398f00a2584891306`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b732c3390fa90d7e6b5fdf3c8817afc6515177e874148a21b60cf9f0fe1a592`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da0890b8e37b067107fac23c862927e28f6fb9aaa28b61a1ee9514ea6942b274`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `760ee057b9937a3d119778776d91b31200954dc9071c17fced457bddd966a8ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a91da1ac3577e52670af4be47d826050f4d4d36f00a8943ff03ddf49286bc235`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e2baf948b67b2145cfa62e25e9a5bd687c41aaa5206095d9a0fd3fb567a9504`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bc4490a9c2e1b73f0c1dfecac95cf80f0ea0335c8622858716ddaa8942d4308`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6be540643bc45f22ef8a560bf4b2ead5513dc529d5c6b45fbfa6762fa9f37b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f98b3ecd1f354b0a40873888b5109a51dc4a84f69b5b0703d854bb9125fcd58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0dac3a4b7c9d6e2b7ef88653b115c89f9cb8cb630542ba751c98c6baa7fc6fa8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc4ccc03d27d751280d1b9d67ea35a0206ba6c40a5876e5aac69047c37b40fc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `092b1de53bb7612bc6efd942200a740b3d2404362e659c69596ea581b2df566c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c06e6989ac7e86b293adedbb7b977fbaf3ab4ca005e5c14dbfbcdd23018eb33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41bd78322816908eed35817c47826cf8d98fc7539a5446a4a418b65005ae63f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ce279d18d43a624439c3d31db941468d0872c9bc11fb883a249672a3ce97fa9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb4e598863788162fa59353c1a39afd57f8b17f3d40a9cc1567f5e0c3f7f295c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8204c3ead1d7e3db50cbb46b30e243b39f011cc3818eb7b23ce13f5cd6723074`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4970665f07ba2921bdfb53d5036cc450546823a520d439842b38b30bcaf08f8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eff8d13245a7d59358e04051d98e109e02548127c528c50e3cd2257c55a8a801`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9313b95df5b4a99e024ad4897c74bcba775b3b91b2b39da65168404c1e343413`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87497a86cef1936251d603fa6ded9a858bc86a1512df1a8607f28806aca327a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eadc6c43806a2e43ee408538371483aa9c85ace2354ba740febf581f968d921b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb90d8e9ba6baec8b472c7dcde592d89d880f489af9c6a4ab93aeb7b8594054e`.

Reviewed 2fb84a1 and proof registration fix 989358f against Go 1.27.0. The pinned bigEndian.Uint32 checks input length before shifting and combining the first 4 raw bytes. The model matches the endian direction, ignores later bytes, and returns a bounds outcome for short inputs.

Nine independent fixed cases passed for both Go and Lean. The fixture covers nil, allocated empty, one-short inputs, unaligned views, asymmetric byte patterns and poisoned following bytes. It preserves caller backing unchanged. Byte-order reversal and using backing capacity to accept short input each disagree with a fixed witness.

The full independent replay passed 68,100 boundaries, including every 16-bit prefix, and 60,000 samples with seeds 17, 2718, and 65537. The scope concerns the exact scalar result and the bounds-panic class.

Run the shared reviewer control from the repository root after building the Lean executable.

```sh
GOTOOLCHAIN=go1.27.0 go run difftest/encoding/binary/endian-read/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
