# Independent review of `index/suffixarray.writeInt`

**Verdict: FAITHFUL**

## Independent proof revalidation

The general theorem covers the ten-byte offer with retained padding, partial encoding on a bounds fault, and the writer error. Offering only the encoded length failed the new proof.

The exact Go 1.27.0 darwin/arm64 comparison and paired reviewer control passed. Pinned exact private Go via same-package overlay. Independent framing oracle checks return values, error identity and full scratch, offered lengths/capacities/aliases and I/O trace. 5,944 boundaries and 60,000 samples at seeds 17, 2718 and 65537.

Legal buffer geometry with finite I/O. Reader returns bounded chunks and EOF or a fixed error at exhaustion. Writer records the offered alias and returns zero with nil or a fixed error. Also covers nil I/O interfaces and bounds panic classes. Arbitrary callback mutation or panic, concurrent access, and unbounded zero progress are outside scope.

## Prior review history

The pinned writer receives all ten bytes through the scratch alias, even when the signed encoding consumes one byte. With a visible length of one and capacity twelve, encoding −1 keeps nine old padding bytes in the offered frame and returns the fixed writer error. A mutant that offers only the encoded byte changes the observed write.

The pinned private-entry overlay and Lean comparison passed 5,944 boundaries and 60,000 cases across seeds 17, 2718, and 65537 on darwin/arm64. The three independently specified fixtures passed on pinned Go and Lean and distinguished three altered outcomes. Scope follows the registry, including finite bounded reads, fixed writer replies, legal slice geometry, and no callback mutation.

Run `GOTOOLCHAIN=go1.27.0 go run ./difftest/index/suffixarray/integer-io/review`.

## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/IntegerIO.lean) · [Comparison](../../../../difftest/index/suffixarray/integer-io/check.go)

Evidence SHA-256: `e653bd0b7703a69ab035d4f1ca859d458a452e192a8bdf3c652223a860786875`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2de0f4c16d55d4b3ef7d60bfe7f0d15b222682fa72e5055688db4d15a0a606f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51b26459b13df838a90c326e5ba1ebbee56b637899f705745320b76b199c0c1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b276c5936a90588517ec7bb5307ccefe8e9fbf5c3c75c68b9dacd53323e96da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e2534b5ae4632506a0c42cfa5fd3c41cb5e9aa2351d8a4c9c84cb1abcbcf74f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5365a333d3d053a004b3ef1c97720f40da481ca67273147f24adadf81a0bde1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `423b06e747265fa5322d63f7e69002aaa6889dc40a7b2585cd8ddb1b922f38a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8abfd31e8e3bb1c8b02e6d8d2ec29e9de12c90c29c7fe85d8424c3f020d2f21f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b78aabce4d53e9c4ccad0085eb079c277d04966721188b538795f87351facf9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c0242301b8934bdd36aaa6762abb7e3cce281a1b027ae6fcc88f72e498d796b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66d8ee208aee5511a8634f261f635d487e6148218886aa57f7fc24ea73887bdf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f64e37b7539d0e42430e0a78248c8d30119e5efb93938339f6a8b8b0de8e463`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b86fa11ede25933c8dd283b8090e06d6a5fa7e750c7429dfa0b2fe4a3b992755`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b976e4e72149cc4ef77368da21f88e2ea0528e25175e8c17a63b6c9383ae838b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2c0063c361e2010639ad5b782d2ebefe2086bbd125b29c2a6ac8ede8f831827`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e31cfe0a506cc2fb90e865aa8a237583f962bff61b8e95965302fe9579c0c8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdb904579c22a439d3d5e5736ff80642c235d844bb230b4bfce03dc656459afb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de407d44ec5940a0cc15d85b7c0b7c37026324cafa877c73aa07362327bd4c4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c1a52394d673ffdd62b4908b47297b70119423192b5f84e7a08d286160efc92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d185c23e66f244e64d07cef15e85be1fbb4d9415a6abd8a5b61af534a5bbe05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5a7faa0015cd3ae8a49e51af9517eea76f6439b319616ed60f2d99f92ef68c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `771a52d31ca43a4794035bf798e5d2b186e085223a5fe89143c464593dfc6efc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da9ac14e62f14fc1eccd1fc72b343116ad0fef923a4030765c4ef9db24fd5c31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bff9d96b28a6e2a60e99d7b519e86907a4e8ce241be7022c0b826af117add981`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `561071bb7ef74a5a7d425c2ce70297ebf3605c15750a41e351df7f8888390f3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `407176cc80b3819722c2d24edd33928ac1788ad57315ffcb5a60c9eb753d0a82`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model encodes the signed value through the original visible length before offering a ten-byte view through capacity. It preserves stale padding and earlier partial bytes on a bounds panic. The native fixture distinguished writing only the varint from delivering the full frame. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 5,944 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `3e2ff358c07ec94a2f300766ed5bd6b7a29e573f877c2247131b2f9a15b00747`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
