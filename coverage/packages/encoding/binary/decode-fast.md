# Independent review of `encoding/binary.decodeFast`

**Verdict: FAITHFUL**

Evidence SHA-256: `1d93712dc628f0232c35f226d163f0ea62976fe3b7e3108f5416c321577fa4f4`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6708afdce9efa00a56cb3e1a27b18cf2bfa18eb92a2536018a814085a782d3fd`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0d7def0a5f82504c431ace8d8aa2c302f915afdc5df7cdfb71b45d6bc985302d`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b2ab02efaa3bef1c6cf79c1881e9bc68fad90ceee62b424ea371133d031f2ec7`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7ab840682835d973f5176c7b55b450a3dbd896dd5129ecbdf21e956b9cc8af94`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2784a27de09b63259fb30c5a99cdfffe4a59204bce987f2d5059ce01869ee73e`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e7efce4918d7be982a5e488399dff34030a6ca33887ce1e03fb328f0a9e61060`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `6d0ec74c6ebc5bf7a32afd40b8929f93687769441f777d4bc1450041251eeae5`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `aed87c448e53e1109f4dea329041c7d8fbdf768ff7a539e467749ead09ce8ea3`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `71204637b1f4d442d7feeac1ad801e4837a707f97253ed9e4f4bd44406f592be`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `ab57ebacb2aa80800c82a797690cb27cde77c1c2b861e1ab28d28f25aaf2f066`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `0352614d4fa46a2faf67d4373632a19c9751b30a7ad2976bef3534ce5df13bf6`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `c33d8e57f8ef8c96df21263474edc235840ad2195a1216bdafa8d13ee0aec48c`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `17ca258e3d34b878228385edefc03b31d23cfdcc75f6de495707e5886fd68c00`.

The Go type switch distinguishes supported pointers and slices from scalar values and unsupported types. The model captures the unsigned-byte copy branch, input-length loops for bool and int8, and destination-length loops for wider words. Bounds errors retain prior decoded cells, and the model preserves exact float encodings.

Pinned Go 1.27.0 and Lean agreed with the bit-position oracle on 8,640 fixed combinations and 60,000 samples using seeds 17, 2718 and 65537 on darwin/arm64. The shared control passed nine fixtures and the four mutant classes failed 1, 2, 1 and 2 comparisons.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e353e018a49e8dda650b2fbc84312c6f2e060b3841f60beb1680aaf2881edef8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f70730d99d7811e74b9edb4bd9d750f00e1ef55cd283d537d164291bd373e9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a0fbf08344e0dc40315aabea52eb31de228f177f3d2524b73295720288d17ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c324b834b8996322ec24dc7d49b36b22346e0b9793f77ffca737d6c4d5923d2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d233f89a0d20b8afe2aca3a67f7e7f042b8b6ad01af9ad6b19efb9cdf9e94db7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5012a986092c98e18a32b55e5056de236545f66bed900c18a605c66a8c11a31b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2a2b945752601cd411caee5455717b5c98ee6ce4b82cc4587c6e03020441e36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ee8663f43c5ebe3b30f01a208babcdf0edf610c4984de2e4eb19a4c41dd45ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `602d1ec0dd9152de81efafe2f1089919b4b67dda0a2d99f4a0bb564652f140ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5dfa2aa04174916a0b7c5ee0dd824ea1dfd1d8723e9b7af3378818a4b9a6963`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14087a0401cf9fa040fdd384757a6ac5c388467f123f9b728aace12ebc5b4599`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55ee0230913e342ff27bafc1c44932327678a2fa4b98f783645d0f70c7173db0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76610209d23b5e738a012bfed973d8a0b1edf62de2d4604c63a2088e090645ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66d2e078043ab03a28a7c4d2ef385051e1d4e36a2812a0e921897ebfe364f23b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc8e0609256d349bf1e1a1f4144af2db5fa3b8a7a667751a22f3c899afb75d10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `493b5dc326831e9a3314dbb172419f93f3dcb9c790d93f7ac9792ed88e5e1b5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23d6f332fbb85b83f44ede231941901d06105cdd89f9d7b96fbead84cc609ef0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92386dfe33d2ab30ee527de82d23dfa184cb56d405f12f16e969551e114505c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0bde6b78dfbd2669aced849c07282937b934ee3c572dd6007b4969d85c4af9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29b63213f74e7491f663f8f1291de7cbefebcf589617129c178bb6f16f805771`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae7f7bb2ee2a38d3528fd4541822155021fadc836a5ee643f23796776d38b382`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51489a117df262ea7dfd849350f37058498058a4ba46143c3424ca69ec319add`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41328f6b41fb5eee24c01c9684b2a427ad2b036709feb692dc9dbfef958ddd82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef587426ee98c8bd7e97b869dcce885ae7447e6e2a980a0ed62eddfcc8ed032d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5d36dcbe779ff6a588503a0a65897dde41edd22f697079e0a44620960a0df1c`.

Go 1.27.0 treats byte slices as a bounded copy. Bool and signed byte destination slices iterate over the supplied source bytes and may panic at the first destination overflow. Wide slices keep earlier assignments on a short source. Unsupported values return false, including supported scalar types supplied by value. Raw float bits survive decoding, including negative zero and signaling NaN. All 68,640 author cases passed, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Encoding/Binary/FastCodec.lean) · [Comparison](../../../difftest/encoding/binary/fast-codec/check.go)

Nine independent native and Lean fixtures passed. Using bounded copy behavior for signed bytes and bools failed two cases. The controls also rejected rolling back a completed wide assignment and canonicalizing float bits. Built-in byte orders, nonnil scalar pointers and disjoint buffers define the scope. [Reviewer control](../../../difftest/encoding/binary/fast-codec/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
