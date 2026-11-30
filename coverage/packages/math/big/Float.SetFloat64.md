# Independent review of `math/big.Float.SetFloat64`

**Verdict: FAITHFUL**

Evidence SHA-256: `a09f0e9a3136974d06062973507ad28a94507cde6f648e268d745742e7125a83`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a5a6e1fabbabdb8ce15ac23fea689554b941292d6c917e61e27923135b6a2a95`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5e0671dfe3f212b4701a9768da540a2d6631df06a077f6dc70a106626641c0b2`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `22b6028eed076a1e4249464c1a4b6eab1162e7afda064dad9a6ce4ec44571ab0`.

I independently replayed 1,980 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed its fixed fixtures. The scoped model, Go check and control match the reviewed files. Previous digest `a41db0c206c879cfeeb425bc4c8278aeecdcf4e2f7a3a82b42284303bb742f84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb627fa5b02fb414fc69112a062e5c7cc037823a639a609fce963672c8d3b1a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cec1918eb4f45c1c1356c747ebf9c5de308d1788728346e586e8a9a748ab790`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffc93ed6590856f6ae92a121b81f5bed48a80ff3e9f358046b690fcfa2977091`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66aadb68f78e4aa058a671a402e285c7ab884880e3613e46342196d000bce7b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7312a53375ea18343e4bb805d323b9fd9f1b96302a2dae60f950d452f69ac8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `443acca3552255b08b820e4fb7f5838b4750597f6dd0e50c9c0de7c54b5a2249`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47871b11afa6098f045bb387cb5a58ceecf26113d420024e4da96b025391ef63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c3e900a97ad15f90301d2939b03373db7efd134a6df317f31ce044c0294de0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f441139d0b37e3794a48bd8573df5c57e7cf852a2049ccdff51e1c6d907b2dcb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1fa7088afe0949f3814f08af898d9944e9d156c99e26ed966dca8ce414803ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33029743cefe9121ebed73dc93447f5210da3a1b5fe12e3f97b6aa59a8d0ef19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `780a344345e7a3f53018fb96922787ef295244298a53fb1a19d15ca4bfdfb900`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36912c5b84505c49d53a77c32a849c55da15a260cf6328fe63eb9537e879f852`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1865059c609b7a2736fdbdaee6e17685193115f1b7ce23f610c2284bb139e47`.

Sets a binary64 value including sign, infinity and subnormal values, adopts precision 53 when unset, and reports the typed NaN panic and post-panic state. I checked the precision defaults and clamp, unsigned versus signed integer interpretation, and signed binary64 cases. SetFloat64 initializes default precision before raising ErrNaN, preserving the previous form, sign, mode, and accuracy. NewFloat reports its own NaN message. The error method returns the raw message.

Pinned Go 1.27.0 and compiled Lean agree on 1,980 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Three independent literal fixtures exercise the precision ceiling, signed zero, the smallest negative binary64 subnormal, minimum int64, the initial precision of a 65-bit integer, and NaN error and receiver state. The reviewer checks reject a changed result for each declaration. The claim covers valid states and bounded input magnitudes. The native host width determines whether the precision request can exceed the clamp ceiling. Backing allocation and malformed receivers are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/float-construct/review
```

Evidence SHA-256: `Evidence SHA-256: `7fb9a8ac1f59ea1941f3c48334e737d8acc8bb5c4bf999d77018a6474437c6b8``
