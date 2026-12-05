# Independent review of `index/suffixarray.readInt`

**Verdict: FAITHFUL**

## Independent proof revalidation

The general theorem covers decoding the original visible view after the ten-byte read attempt, even on a read error. Returning zero on failure instead of decoding retained bytes failed the new proof. Native checks also compare the request trace and error identity.

The exact Go 1.27.0 darwin/arm64 comparison and paired reviewer control passed. Pinned exact private Go via same-package overlay. Independent framing oracle checks return values, error identity and full scratch, offered lengths/capacities/aliases and I/O trace. 5,944 boundaries and 60,000 samples at seeds 17, 2718 and 65537.

Legal buffer geometry with finite I/O. Reader returns bounded chunks and EOF or a fixed error at exhaustion. Writer records the offered alias and returns zero with nil or a fixed error. Also covers nil I/O interfaces and bounds panic classes. Arbitrary callback mutation or panic, concurrent access, and unbounded zero progress are outside scope.

## Prior review history

The pinned code calls ReadFull on the ten-byte view and then decodes the original visible slice. An immediate EOF with a visible scratch beginning in byte 1 returns −1 and EOF. Returning zero immediately after the read error changes the decoded value.

The pinned private-entry overlay and Lean comparison passed 5,944 boundaries and 60,000 cases across seeds 17, 2718, and 65537 on darwin/arm64. The three independently specified fixtures passed on pinned Go and Lean and distinguished three altered outcomes. Scope follows the registry, including finite bounded reads, fixed writer replies, legal slice geometry, and no callback mutation.

Run `GOTOOLCHAIN=go1.27.0 go run ./difftest/index/suffixarray/integer-io/review`.

## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/IntegerIO.lean) · [Comparison](../../../../difftest/index/suffixarray/integer-io/check.go)

Evidence SHA-256: `91319d91965ddfd546c2897f7e603c166422944ac8e06d95079b15f640feb45f`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e731ac3290d1797b4eef9f4523acf8d97fc28e59510ab195000803955b3ed41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07c3133d1562d504bd11af1c029e020b629fefbe5d9f18851d2d34c76cfb2a1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65eaf74dbacf7710c79f152c5151a282bfcaa1423722561254db3b45d6019bc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cf624170b2bcb0d4a750bb821e7fc14fc494ac08ae41162e1fbc082f1471309`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cac54c3648968060e6205657465ddeff4cf24f98bffc35b95a9beb18e851744b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11aeac049210d04d89cf43623e468d7b88f6476b361cfebf10ce6403e0b76e27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42771670087f5062773a2db823daf27b466d09796a764abb247b0a01b1b6cf8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3330e358fce7e966fe47b05e96579c1dde04a775b33baaa1907631039205b28e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9aa17981ccc53e8cb8bc71dc56265924d1a07c53ed828f0c2b1ad58b839cfbf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2c74799c35a4fc807afb14e45c0de4b97db2fbff0b7a3207e2377017f776381`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2b2715474bb4abd38dfa257552c08d4091256722dd741063d137406b24afd27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e99c8b394cffe883eb6e9c4794f2d860d83be6bf6613c47b193fe1de81c5cde3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `121cf22a6f2967648e7dc5f8cc941f45c678d815ff4e334165f8383e1ab05565`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6406d3fcff09e69ca44d546ab5e49c47ce19eceafec5a8a6f4b2628703e90161`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa4e2b830c1e8cc09e17eea4b07540723904c0d3b2aa580fe1b47d441edafd81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6b4e0c0a7007af8c6af610073a7e4843da20122bacfe3b0c5b8d35da1e1b765`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eddb97ff608451c2dab9254233f63a185e505459901b67b3afdbfa3d68ec4b29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `789ec8d45015b98b76cb3af8b043b1c2c239badd91f117f65b2440b7da10ff9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6dc37770c40ab1260be0a22525313b04b4152d156d3dc7957f8b04e42e3088c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75bbc7f1f98d3065d3122ef3747c24b82d8295b48e2a9fcdfb98549bad9bc36e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12fef201aeb4aef987016b23c6b93a2df68de4b9c6a7868658cc468fa02b4098`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd0b19953f2be99521068b20eb92810a43b59b5c28fe6a2c9353dab9dfe12f7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5e03c9d40b963c2bed37be0c741e8e07a7d87412ea85a16fa29039023c0d84c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b6109bb1f9ef490fdca5a38244e4ca8a23e9fc222864883d1b44f59f2797769`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d804a7a07d7a7299b6f6050ed72408c44346e714f25e1fb9a6af856a7a6a919`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model fills a capacity-checked ten-byte view and decodes through the original visible length even after an error. The control rejected early return with unread stale bytes and no decoded value. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 5,944 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `e9369ba3e3e3baa822df3fff7657f5d55f5136796e1efdf8a007c6b3d2f38708`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
