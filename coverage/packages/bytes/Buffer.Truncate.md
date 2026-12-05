# Independent review of `bytes.Buffer.Truncate`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/BufferTruncate.lean) · [Comparison](../../../difftest/bytes/buffer-truncate/check.go)

Evidence SHA-256: `6f19e548e785f0eb5e5c5f9738c0fc8be2ee6cc16f201ae3481fa4b9842e184a`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c4f7293694cf84966c37ac6a1d4c8a28cb15d69487569b408958f5df9bd80e52`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `727d19b58d4b88e68d329cac8ee67493285890bf91b0bf9895dd33dce9e2d29f`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e99a2aafda09cfca066e11b9a90165ddf780cafec36e05be6171927dc152f3ea`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `fda3c609d78ad2cc191ac37f8d92ac1b99780672db3d6146439f74bb1fb1a937`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d95e6ac3130822fe38042e1d4c3c5ee1c191c71237932b2a0cbc5beb58b10066`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `67b5352a10cfa384063404ddab88b0cdabfa46ce6afe0b0ff72d6766f41d40c1`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `28e5da6d2a460926d07a77e9f0aed0a9f1aec07ff77339f8cede4e41719ffda8`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `1692c3729ecfcfb4c3867bd2d4b5ae4e122ddd49bdadea4e9127bbcd907e0f50`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `a6fd54e367e87f9d2f793a6255f0ee24b4fc5b7816e6e40da18e4e76e6162868`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `385816e535c03938dc96c78fe4d55a105dbea90ced0ae4683b84243b7b8668eb`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `ca87a84309e29a5390c46852f3ff17485ddf515dc2b3f5c8873af42b0ada0339`.

I independently replayed 11,056 boundary rows and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 in an isolated worktree. The registered control passed with the mutation results described in this review. The scoped Lean model, Go comparison and control match the integrated files. Previous digest `e39415c04d769bb0c9d9934085f7e082a509529342975ab958bf4c5223ee6f3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0a0a40ae9aa23a4fe21b2a51f8d2f1c4f4b0b6df17318203283477fc92c4205`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aeabfe51580a0a54e095b87487a35a41a7a0897db2d4f494fa8454ceeeff6bd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf3d1ab572a7fb302c3ab225304780776bef7b29b17d411cbf32d87b8d621752`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a48dbe88b0b465f13d9e551193aa94fa4e84075a55c0f200af7e3fa33a7a5b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8af716a1c87173f79cdf8cf44c5149ffee074feb71c425464c689c33ac38f851`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7fe1607e10252a824d351620606f4857f27be18d9220784790ce3b18d25e8f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f7a7f6f56f9a6ee20312dfeafd43fd3cf9d87ea54bbf9db4fa1d4d5b45d441b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1f55b26d3c498c19678f277f3c34e38d23cb484692f1d0e50a10bbde9481b9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38c09cbec4fc256f22087e7682faf7946e1e8c073d89fe52217b850cf8be80d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba3228905c4d5b9e1c7d004814de2e65c261140aac0993659fea2307fb727a0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0b514a6618474a3b5e0eeeb1881e4819e1e0ab275ec213c83aa22e6ce081441`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec55df0aabede71a26eefd9610e61934dfdb6943be95049d896b0530664f486f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22da37da1346b0541ca843efd9d2a3bf30bfd1f68256bd3ef80bb3787d92567c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9839a16a758f67e3ade5fbb0ddf28390272e9c2b9fa9721f1bd590324eb8357`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a91161a3e217db0b35de15bccbaef5cf4251ad18ef81ee14f80af57439378d5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ac62e44555d58a3cbd7f061714cc2e777c06cc0a2e6fec8286215f47e6c43a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `750653514ec3af6b488bccb762c08f5bcca614333a570bd8420a38674bb6edc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7744d98795b0b843488372ee14d231ff697b36817f88cd4ba3e970fa42439e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01f324086e933a291db8a20273656fdc754827cfe74482cad130b58f6094fd63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c6f846b91a4df9794c1c96a62728affb6ed0c1966f8824cb6f1fe5261295e93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e65024d51ce28713d5f8050c5da7b2601027ab8f6d47349f409fd5e42e63298`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3376d7021b478dc7ca567e7d88a57a35ac7f8f81277efabdd8f0f40bbb7e94b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23273c731f2faf3c17906d7fe7ad989de31934b4ae638bdcd867da67f655db80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b508ce64d0a2a9d7db92c4b0c8e8e671c1ef2d8fdb25a655909ef9068beeead7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cf2067a9af291b0b353358ac69e8e2d12307e42f93fae786b0f41eece707790`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9932e74e3658f8a2d5083a207a1def92b8c38b295a5fb772645c5eb53987cbe9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a587ece18dc0e74bbe6e83dbfa138298490b7389435c5d3eeb4cbc22ee04185`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85c0a8efa25125626aa323757ccc5b7cdeb0cd6aec3557ff65045796efebc671`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fd042aaab7af5113eafc21a45ba385695f5cad77b049a2b693cb6bec863c413`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa35b198fb2f08dade75cc8ec27ab8832b9d3cdab970cffeed12a4a8e68c81ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6833d7eef64bba2383e2b34aa3fe7b30868d6648289dbeaec857f159b681e72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42fb6dab825db8defef907ab355eb791371cc796ae866a9f7c4862bba1324e71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d789d2dbdec2b6329d0dd2878344f4dd9bb41bcfbea12bf4122ade6cb9f220bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1e740c5be83a5a9e089024afb900826d12aa4e1e642d80c5d067f855073d334`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7ad15547dcf0055df9076c02328ce6d4ee27db8c3b27c2fc4f69e9acb47a173`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ab517ec1f8d4cebfdcab1a6b425c0a1ebcb8b44cff242cab08f000614cd233a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00522c9d439495ca2df99b5396dbd28faaee8afd06bf5e5504f53d7e49a6d6aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e7ddd1f2559d8594673fbdd722ed56987e16404fe012a57cce6f90b5db10b67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3b2fd611c4e89302faeee0a149432fdc0347d97aa3d754905899db2eb636b06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `619a188aa0e637c70bdb29612c8582317bd65c5b2b99e7d85159ec669f4381a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `292a02322c9209500c1bdb5f6e76f5584ccb35d9fd02a2eedc0aaba5f9f39670`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61830542ef690f9ef1e2570f8fb8b4abd21de33e4f480a1a98f370c76e81d441`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `044811e1b25ff0f47d0b34999528f238a2ed6b38775994afcff4d29dc8e2ccfb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7181e391c80f8a9edfae4535497968145db19c020d79935977414899c228854c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc13a6cd3484526fffb43aa65cb18b1c363d55532a4a95feff329cb6c5e95ba6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc0fbfbc97d2ce439d422b6fc6278d1c66b0e6a0c1e7884f82ae11f84a9af810`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72407a67703a06601827f210bd7444a426726393264d1db5191a05d6c14f7de4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a2c73529a833d63d3f00c89c5f34d1444db949dd1f79abeea5e1f98db559b26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07a4c250518f927ecc4c3b07e29730b8a140c666aa4671f455ce9d7c7e9fb187`.

The pinned method delegates a zero count to Reset. A positive in-range count reslices at the read offset plus the requested length. Nonzero counts invalidate the read flag first, including negative and oversize requests that then panic without changing the backing storage or offset. The model distinguishes bounds panics from nil-pointer panics and proves both state transitions.

The darwin/arm64 Go and Lean comparison passed 11,056 boundaries and 60,000 sampled inputs from seeds 17, 2718 and 65537. The independent control passed 14 fixed observations, including signed integer extremes, ordinary and rune reads, nil storage, and nil receivers. Delaying byte-unread invalidation until after validation failed four bounds cases, and delaying rune-unread invalidation failed two. Reslicing at the existing offset for a zero count failed two cases. Both zero cases reused the original backing at offset zero on a fitting write.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run ./difftest/bytes/buffer-truncate/review
```

[Model](../../../lean/GoLean/Bytes/BufferTruncate.lean) · [Comparison](../../../difftest/bytes/buffer-truncate/check.go) · [Independent control](../../../difftest/bytes/buffer-truncate/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
