# Independent review of `bytes.Buffer.WriteString`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/BufferWriteString.lean) · [Comparison](../../../difftest/bytes/buffer-write-string/check.go)

Evidence SHA-256: `52510181e4aae3fc12102f87edffed834faf03ad4c084cde640fa518cf5ad7f6`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5d5b943e47dcbea8f2eff8ef07d1fc57c67f257d3066985c4ce737cb44e25b7d`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `64863c0b3886469f0991663cd3f5876639c0dbb071919828dd69cd1a6dc3a949`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `56cf06444127a94f6eea9cc217497f57c443019f4f4e0d7120298104f76ed18e`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `86f19e20a4dbf0331a7f71f806793549f7a7eae64ef9017b8590588939e9586c`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `783f0a2925600d3aacddf859c222d28e14184758a2870db1aa45468c1f1741e1`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `166c284c10d9b2d90cf51c655b886f3d6da08ca791b0692fa667c9d38d6e6f61`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `ff0e15a4b97ec4db5ba89770c5614620fb17b4b9ec395fe92f26292d3d48a629`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `f77c93d4657c244ee1729f3a091ac41ad26445a91d413f06897fc1daaae8d546`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `d3160b70c6f8c959854401b267fae4534c6667e2b8450356542a9ed5b5cbbf1d`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `a01e1d8fc4effd137769821ce4fff5ef14c4209b5dbcb5a599dedd88ccaf53b2`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `ffd7a91bb7ca816e63441edd8a3f673d6dd2359cc50fdc30ab33784da5a607ec`.

I compared the evaluated model and check to the current scoped files and independently replayed 21,714 boundary rows and 60,000 samples at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. The registered reviewer control passed with the observations recorded below. Previous digest `a73a313a8d93e9eca7ae3e9bbe483fc8f556ff53e0d004391b9e5330525b4f71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0642779b276246bc2d816e4171c3c445428cebea6f5d48de83a6fe37d5b1cd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f881f6a6f1f305724c86707562ce598851e360b6b67fe2815c8ebae9ccd0308`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77ab38e56e2741a98579a9e26d5786c1fcacb730803d5bc9fa25a2b1b0b49ce3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `215c44b9287369a67445ce550cc8f21b724b22744bb81c12bd07bc02b9d088c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90bd4fb0576a07ed86e5229924f20a96589b5270f57825b2fd8e3e738d219de4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `276f8ac80d9191752bde166bc0556ce7e4126ba559f2c6c6d5644f4a16688b8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3735954e2c357dfbaacad27b9c76bc7adbb0a66a8ac21136bccafa9b499e3e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07883aebd0327f1930f1ee3404f2537ce635baf27edc59e2668c55c8de3ce401`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b65d4f02b9559057ab07ca7b207bd3cfd53a760e9e17d10c9c7c0f66290e796`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e909785fddee5dac61585af176318104e38915a5a1f0c2eb4db941a94d81989`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af1b61c13b42b177716d31b9f6d5710f3d24a55af5b90be4d558073212b8449e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `805fc95f8332f1550b757144b244b6184f26c8d170954bcf24b6ee131b20a2d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89085f095ef3b2a51b6490bbbbc1b8de72d252d8d181cf357a656bcdf411d5ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ec052b0485f3e5beab5c7e33f820fb033fb8c485667a32a92f09bd4d1786d61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2df31ed5930eb1365a8a3ceb1649e0a5a7f33a5987a69d2f4c05b2aa1eb3586`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6afcd9c5fc3cf4417f39f9123b073fe3b619a7d18d74c47a59b8e43c1818733`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72266108d68dca0a7c7b73fabc3a36621917777354aab3698c7359fdf8fcceb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a6da56044f0917e67243250ecf1ef4347f41c1e329f0ebf414926181bb32768`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b929260300dc54f7cea5eebfe4561ef02de14c84c120de661f5c5ebb2c3ce0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `730d7305b03a98ff6d1177767174888221dc2cc65a310a236b03123d5138a421`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26bc4f52935b5809f158128dabf52c292d449deab3a56998778e2f0ad8e08d60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b26202caab5cea0ad8102e2dacc950f7b944081f8ccd96bdfbe2867b2381c83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed45f3e47d86e7318b61091eadb41e4763cc6cb33d5e22e8ca084d88b454d8da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b46be7ee7da5f5ad54a5169b60c99723cf664a23ef579ce0015e5da7c6441b83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe1ed87e3286582d45f2d08381f773cca39e7b9ea9f5886f24d0103e2b592ef9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6be11d7776e3ee5f0eba6f3f8bbe02326015d7e5ccaede992d40004da0bcfa55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e002d6407f3bda5a580480f62a3040c30358961f3b95de8e6d0f15b8b04ac67b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8d55fdb202333bc08dacac8e9d955d62c05124aaee2507ce6ef176377488cc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `015b64e6088ce78ec42403e9f44f3217aaa77749e33fdcbbda6d7c6bb614312c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ff9220bea5412ab0ffb761d7c25fd3182650a8aebcd4e5a366217bd77d4bd7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc1d0491a68957f438a31016b2542b2fd14ee8f10ce5263e685982c164ffa130`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e46bc026538d60bf6459a742ed227e6a7226f585b8982f18d97b87ea0ec6bfc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0b52bc2d83f02594de3e6f7447c26e84d206b1d77ab37387a49166e2cc9a27c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00d010d98defe1c01ec22abaace7caf3470f68933d0429832a88424e17743cd0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f552a62045176b4053cec330c6e9ed41ea69e4a21d2cc3021cce5b0fb6081719`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6b0e8c83b9893c8617a92ff9691e30639a30871957bc6bd3fb2e8f45ec84085`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c635d976a41f9a9e148a72428ad552a35f4162092b3ec9bf5b3117f16364f84e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a2065acaa62dd04c83b50cd676b94f12aa4999dac640431c46e1b40da894464`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c78fe1eae756d3cfcfd973916e5d7ee22549aba6299ab0f996bd1ed9b571527`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `010e67fefc6c8b91fe0b8f972aa792e97a0b7f76777494472220b0f1570da543`.

Pinned Go 1.27.0 clears the previous read flag before attempting to reslice. Empty writes always take that path, preserving cursor and nilness. Fitting nonempty writes preserve the cursor and unused bytes, while a failed fit can reset an exhausted buffer, compact at the inclusive half-capacity threshold, or allocate. The model reuses the shared growth logic with detached string bytes, preserving the source across compaction and returning its byte length. [Model](../../../lean/GoLean/Bytes/BufferWriteString.lean) · [Shared growth](../../../lean/GoLean/Bytes/BufferWrite.lean)

The direct Go overlay and Lean matched all 21,714 boundaries and 60,000 samples from seeds 17, 2718 and 65537. Eleven independent fixtures and two public state checks passed, including nil receiver, empty exhausted buffer, malformed string bytes, inclusive compaction, and the first allocation above 64 bytes. Incorrect variants that reset on an empty write, allocate at the compaction boundary, or conflate nil with nonnil empty storage each failed a fixture. Unsafe mutation of string backing, allocation failures and growth requests above 512 bytes are outside scope. [Comparison](../../../difftest/bytes/buffer-write-string/check.go) · [Reviewer control](../../../difftest/bytes/buffer-write-string/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
