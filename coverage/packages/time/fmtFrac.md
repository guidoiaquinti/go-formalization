# Independent review of `time.fmtFrac`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/FormatHelpers.lean) · [Comparison](../../../difftest/time/format-helpers/check.go)

Evidence SHA-256: `58fbcbd6db4d06d0776dc6a6f29fe77374977a41501fbd94d94ef77fed7da0ad`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39c07bc71bd8ab597923c55efb7f82fc4aad1745409ca06e74ff4eef2cc4deef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34e692c453bd4fe4533f3a182e88253fec42df3ada636dcfaa8e6b53f389660b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90289da2525958c91114895e92458ee3980cb276629f74a628db02eb65d552b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13a8464dd47cd6ad0e1d7118f1723ac698f69c4156d3eb818428a8c6bd55f5a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `837f40a5394caccb8199ebd941caa3f98373a049a974379df9304394417b50db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f328337537d004cf2e7ebe94ffe6f40eb34c5bbc2eb4547c753604fc10f40ec3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c6dd09c2b777ccaf7ea6eb0a1170b5e0d1720fcc2e4d1d5f88a4d00b6d18bcc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d77e833751ce1de1136d5d8c16392f6833f3ea46c61924438f243076f8cef5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e7afc941cbe14ed999bc60658b8c4bcf9bc1487a6f9cca0553fe314c8cb7f38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79ebd8d2419eb7950775c1880d951b460a7644f296640b75b00d7e3aa9abe5da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abe577a23c8de126e4870f87971895203b5e239b9d2efe6ff05190da288512ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b179e828d29cad2b9a304bf01371c4394e938ca7d39251646231c9064e013662`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55cb108b056c2ff5fbe2f067255bc5d475f4957a5e730ce3405700ddfe7f7e15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94983ecf4c85516bad399e93cba47c42de6091d9a105701a990c1c14ee41f1f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62497d97ad119e040e7826dc05291c0dbd58cd15ce53648b81377351675f0c84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b0cfde6c1f5fb1b36070cf6e02ea4089c1efee819ea29bb4a5fae43f91ca4ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d722cb17fbf61034ad62359f37db3974fe19b1de97addcc837b9caad2275cb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8099147eaa42a4153c557b19d9272d82c997194b08224bdb551aa35a86d86f1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03d512e1df67c1d77ac970eee81960cd92cf28effe7ac19866981379cd6acb13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da59a80bb4986dd47db137144ff9794f3ca217ef0e3e2a8a7ad234902f01a237`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf0f70268a57f2c70b431eb7f7262fa93481e3372fee6098fa9b90cdc91a1f27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06f33896ffc31f0133239705248f4c07e5e5d57a48a4035ff45b003d2bc12121`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc22c6ce7f5aaf8c3caf51cc965ce4384eee0ff910f5aae08c89c03ac6e6c5c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c43b75801b4b1a0a08b5ffd9f999ee9a889f5f037772dd76d8caa945cc045710`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fb178de0a3398e010191c37a188ad4e4a377e70774466a831847973e68c5edc`.

I checked evidence commit `9ee1961` against Go 1.27.0 `src/time/time.go`. Pinned Go processes digits from least to most significant, skipping trailing zeros before any output. It writes the decimal point last and only after a digit. The control distinguishes a point-write panic after completed digits, an exact suffix index and quotient, an all-zero fractional result with no writes, and zero or negative precision with the original value returned.

Pinned Go and Lean agreed on 2,592 fixed inputs and 20,000 sampled inputs per seed for 17, 2718 and 65537 on darwin/arm64 via `go run ./difftest/time/format-helpers`. Seven independent cases passed with `go run ./difftest/time/format-helpers/review` and rejected nine incorrect observations. The scoped kernel audit passed. Scope covers uint64 input, legal visible length and backing capacity, and the bounds failure class. Positive precision above 32 is modeled and outside the replayed domain. [Independent control](../../../difftest/time/format-helpers/review/main.go)

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model ignores nonpositive precision, elides trailing zeros and writes the point only when a digit was emitted. On bounds failures the suffix already written survives. The control observes both the quotient and partial backing writes. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,592 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `503bd5ea589412c6c4f092bd899b6873846a5b39f31df56ffd69bf7777fb7053`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
