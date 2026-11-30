# Independent review of `encoding/binary.littleEndian.Uint64`

**Verdict: FAITHFUL**

Evidence SHA-256: `5032d239d2a736b7d33fe607a7841d858c75e6c41daccf693b21eab68e9caaa8`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ef7651fb67360cb3407611cf1186ffcc722a76f0a852d47dcd8642ac2aef7c40`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `119c88b294b32c5f080d55ebdcf6fd67b3625bcfe387fc154dc1e4604067038c`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ccdaa5e3bf50f10910ca1253da84bc4a6d0977e3f385fb5d74166d57e11ca7ee`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4afd1fc7d4c1925d00ad0e920d8c9fb8b9410ebfe0f7479c53a77d58aed86eb3`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `24d138a69ce3112c8bb5924fea371a98f0644a56f1df0fffd8ee8b536982ffe3`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `57aef663fb170f197b9ab0d4e8785b02069aa2325156c457295a6872880e5dc1`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `f4fdc4c724c69535709568e40831e61d3f8d42477ff0eac56f056cf1789a1a62`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `4d4e87cf4cd2965e8cff12fe6df799dd2f5aaec5a674fc9040e8504f45cbc6d3`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `da53f8bea8e0ab97313a4df60bb8c6a1b28fcaa5aa8506dc1b7d96b7ac22ef75`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `c535ed74c59990354bb10c1bd9761c59b02b1efe2e80eadfe70dfd9fd4407695`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `fbf81cfa26c4be6b3793725517c1ea9f2954c0714bb3fa013c996653c81785dc`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `f8b96a6147d9711473064fb11bc08b89a1575c1638ae2f9ab1b7aac4f100569c`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `349f62d52cb65c2ff056c36e9389e2696867a022c74e91f7d5007219bfc2bbc4`.

The pinned source checks the final required index before reconstructing the 64-bit result. Its disjoint shifted byte fields agree with the Lean base-256 fold in the corresponding byte order. The two Lean properties check short-input failure and prefix invariance. The differential compares complete results with the independent bit-position oracle. It passed 68,100 boundary inputs and 60,000 sampled inputs across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All nine reviewer fixtures passed, and the opposite-byte-order mutant failed 2 of them for this declaration.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `620ba70e36b86c47f2afab85e4ad350bbfe5a8da36aceeb90ac52ba000957fcd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9501c9c3739daf4700ac0667862abfdc83f92cfb35b386dd28934cc1f5c0ebb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fda71a877b72ef2e13715ab1d545a86706dc2e74218457950a6bb29f471ff31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69660baa28b1692cc0526bb187cead1b658b930de08732d248473213460cf64d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bc63c62b08657362d713241ca2ebc22e7b9e400ac255314c1081aae00678868`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92096b55b97e45de9bdc5480208ae18db527d98f0485b3e373e7b671619974a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e57996a585d2335ac02df31f9a718b1f11ec388bfd999b36d5d537220906381`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `001faf2d949e9ed0b7fe7519cdc417758497b5a94337586bb6dd4618df333317`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d721d50fb1836b3ee000a1fa05da867e57b2c0165caa61e8266cc9e26d9863d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70b85f9100dee3057f48390376e133b05a2e510cd3ee656a90ce507920d649c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78b42e072be3bdf870fb1e634083ebd81bf49ba7770437e9b033bb5932185d76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50d139fd24d1708da9d65ff717a78ae24d896b7289bfc69768e3b271488b1b3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d17e5459635c27b3782af56cbc2f6d9a7d10f252c4bf099c5f383d267ef53da6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cc2f0d0e3c970ee79205d98a3428b9159a69ddb1bbfdc525e7f601f3e809546`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a99729dad49c067a747d115b161ebc01de9a9e7c25a8e0b90f51d0d3ef517be0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7677958f2727e5ad489cc757c7ab42b6e17b1bcfc77491b8851d1e9414fba530`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be409c37a16acc492b751d7853471bf49f6a440d75f86b801e1fc4a7fb0c9b4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `566fe2f90faaab87533d184a1bbc488c84a2c01e03cf750d375e980f4de6595c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bc2a1faeff78c751e0ba2d3079399b98d5f0a1a4213b666a9050687e5a93d4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6620d93a40567806d35734d580e7a618c836ccf8fd63a893f297a863bd64378b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `527b1149d51d606d28937b21f857a0eeb97c87d97d425f72b59528bda2aa3f3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6615e5128f66ef01817988089c26c46db0c7005b4982bc5e7b33324d01646ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2ad536276f46d824b6da6a450c0bf4943353d371d0cac9201de6016b327d303`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c23102670f9e6aa42a797df97b0b7ee4756c076ad79778dbb31a776705ad2ea8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17be31d2751799b26982417651f602e66a982a262e98c3ac1218e1103e6ab25b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `025dfef45a28cf479032199824c3d3663e7c421ccba542a0880a0f9c57650e57`.

Reviewed 2fb84a1 and proof registration fix 989358f against Go 1.27.0. The pinned littleEndian.Uint64 checks input length before shifting and combining the first 8 raw bytes. The model matches the endian direction, ignores later bytes, and returns a bounds outcome for short inputs.

Nine independent fixed cases passed for both Go and Lean. The fixture covers nil, allocated empty, one-short inputs, unaligned views, asymmetric byte patterns and poisoned following bytes. It preserves caller backing unchanged. Byte-order reversal and using backing capacity to accept short input each disagree with a fixed witness.

The full independent replay passed 68,100 boundaries, including every 16-bit prefix, and 60,000 samples with seeds 17, 2718, and 65537. The scope concerns the exact scalar result and the bounds-panic class.

Run the shared reviewer control from the repository root after building the Lean executable.

```sh
GOTOOLCHAIN=go1.27.0 go run difftest/encoding/binary/endian-read/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
