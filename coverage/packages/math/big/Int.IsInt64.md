# Independent review of `math/big.Int.IsInt64`

**Verdict: FAITHFUL**

Evidence SHA-256: `b5f5b7827a4a6f371fc81cc7649e8299b3300d138d58c42a9677b397e4412244`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `fe9f26275b372f2196d3398c762da91e6dab7b0c8886d93800c889f694cc10b5`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4d50ad30ba3f051b3cea39d77b152f6df72859751a7a2ddc41ddf880616a2c6b`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2d33473e58d6564e76fc98db5f1c92e7c2161f7c6dc03d7ddd38926c41c89186`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e5cbd9ec86cabe6fce13c3f4758a3d89e4ef86c379545f4b99cfa478a49e90b5`.

I independently replayed 1,428 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. The isolated Go 1.27.0 darwin/arm64 and Lean 4.35.0 results agree in the recorded scope, and the registered independent control passed. The Lean word-layout replay covered both 32 and 64 bits, and native Go exercised the 64-bit layout. The local models, Go drivers and controls match the reviewed files. Previous digest `f7f1b4dedd410ebca8b309aa2811f379b786855351acb7171c6b84947a726b5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `277e2fd5d0fb899bfba5dee6c90eafb641f1c6a2fb4987e5227342eb22e00ca1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7996c3837211959cd3fc96d762c69aa3920b51f0b93642ce24ddcb20b42d9ba8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cab7e91bbe3c011192c182f50ec7a6b805b2461090ab5ef7dc95e4848e13d7ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `432d65b26ab907d254cc3cec175fb54ea45f2f5b8470dc105d480d93b0ed7484`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25af3fae56f49f1f1c3138bed6685b46583a9561d76e943d0c02c1b8f39c8611`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55c7eecab24112e2a2158bc9335d62678ca0d55e1febc1a77d7d08a7e816c314`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d783657d365828832d98018be168ed52a832b816c8b1f311e52488ee9a05528`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbb57683b10cefc970f452581d69b1d991b328e8a86bf906846c71b32787fd43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee561754ae10e27fe9a229cdf86c843e5fb997efea773d60e94f585a73501dfe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bf26eb65c01dbb7451b3b9bd8fddf071d2bd8b6347c24d7b221aae27478d677`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0dae6af2d7cf1ac1a10b1e3ab19d9fc5665e7a6d8ab5a548cd2cce42250a669`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3844fae0ab5f8caf3b93d88dfc49831c107bce636f340ca7621956f498443e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f0018ab073d5d981f25676be26ce102aef1a001b081ba1e4525754718145d8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32bbf7885b28cbd9dcb6b14101358199b4dac28719dc57b0722a8b0fc59b71c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b11596f594b44fdc5b9f2ff6606c32caa1df75196fa1dc1aef6db62f7522884e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0bce52179912abf38894900b47d1c38f9fe5ba73b91f96c375b36e2e9dd8855`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3210125078b4f10395c3ffcee923081b7bd163f37a02bea58a5575832e882fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c4cf33c1198c0d400e6b1ba92f047bb46d7bed619683d2b70318c8dba3ffcfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa5239038c4f318ffa35d12e0431b94f58316b7a220027f5bcdd85b5344b2378`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8543e1da6f790dd3135890cafe2d7758fde5c8a80c6d4e874eefe4918106c00b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fa0a6430a7475568a711cab1cf9c05c6ff2fe5fc763cab7771b51576c46a4e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20a1a65192cc931597782679227634f81f763f4c2a2dca955e59ed5d4c711000`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fde78497570c9c5b97e7c5a77b1f3471fc41dff38331672d1815dafe476b0c9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f640ddc64b10e663160f4b44e7943cf21d7924fb1de5fbc0ba8aa99613f98d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9269d74633e44dfbc5b188ea762322b449c8a31191337921ba2b13ba4c622278`.

I reviewed evidence commit `4a6cdff` against Go 1.27.0 `src/math/big/int.go`. For a magnitude occupying at most 64 native bits, pinned Go accepts a clear sign bit or the negative minimum. The theorem and control distinguish the two signs at exactly 2^63. The larger-magnitude fixture rejects accidental acceptance after discarding high words.

I ran `go run ./difftest/math/big/int-words` on darwin/arm64. It passed 1,428 boundaries and 20,000 cases per seed for 17, 2718 and 65537 on each modeled width. Native replay ran at 64 bits. The independent control at `go run ./difftest/math/big/int-words/review` checked five native cases and five Lean cases per width and rejected ten incorrect observations. Magnitudes are normalized. Native 32-bit replay, allocation capacity and timing are outside this review. [Independent control](../../../../difftest/math/big/int-words/review/main.go)
