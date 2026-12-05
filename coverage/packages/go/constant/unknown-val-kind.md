# Independent review of `go/constant.unknownVal.Kind`

**Verdict: FAITHFUL**

Reviewed author commit `c483761` against Go 1.27.0 `src/go/constant/value.go`. Returns Unknown with numeric code zero. The pinned method and Lean theorem agree on the single receiver value.

Author evidence matched 150 fixed and 60,000 seeded rows at seeds 17, 2718 and 65537. Nine independent literal fixtures matched pinned Go and compiled Lean. The control rejected returning code one on 9 fixtures. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/scalars/review` from the repository root after building `godiff-go-constant-scalars`. The replay used native 64-bit int codes.

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/Scalars.lean) · [Comparison](../../../../difftest/go/constant/scalars/check.go)

Evidence SHA-256: `a190fd30fb9896831a8887f16fbb1be283fc42d3a4717340c5fca823e7586847`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `7b5cbb7f8de65033ccdf8490222241bd6b2a2cf0846e9cd3ded0c2b9fb4308f1`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `2c5ee1ea1c3875b961106eba5f757010c9b259237a19a1a58d846929016e396e`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `368489ac49e14262355cb3b0f386441fe23d7bb57b8955ca9ef7fa3ca6d1382c`.

The method returns the constant Unknown and needs no receiver data. Lean and Go both observe its generated code zero.

The current replay passed 150 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 9 fixed reviewer fixtures passed against Go and Lean. Returning the Bool code changed all nine controls.

Previous fingerprint `55f44d23339a00ff94353952475a185463e57b43efdce8ebce6595b66be229f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0d3fb79d1a7800e6372a7d16c481fe67423abfd2031b9202d402040ae8143af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba1df9571e6645f5643092c7b0556ca849a167d10236de688c9cad87588a8985`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ae12b1651e2d4480fc82514bf5dc5e2b680737e32ee36816b69e80282fb090f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad9d36a7915ea7855d84e7ddf08b869d3232e289cc9769b1b2e9c935aa533d3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef10b4a6acf5b01e1cfd300d4d825eba7a7349ef9056c33ac4937a043f5a47bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e437d9955119a9ba17c0c5c5397eadcbd362f996f2c8ef8dc744cf797ef4784`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8ce42e7a16114a75d2fac28d1115845efbd1ca3ead5035eca78e646c2d6ec76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `209812c278a876c3eb437c183ed13d2c005dead621b537f67a8898a370391b06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8816ef1a4a85b79fa9dfca1349d869b0829158ca75c33ae47e431e9a329aac7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76cc395b1b479e4d786a89355a53777cf8aeb57d51fb0a0bb3fc49f4576b2662`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `388b665346b491a4402c996f9eaba11d027c1400c8f7fddf5459dcb19d34d0b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ab01d4d4a11b9c24ec71057cd8188d40f1102aece6774d1a5b2232dede3415e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa26b70b9dde65d642e0ab1bc463a86832fa285a11db31b467b1667e0fa8f7b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62490c1f4915050522342a7ff90da1ad105c3c1458480a8c5dd7eda185288054`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c61aa4d68de9da7a36318add715290bffc75a14b89f3ae09e619274b7e5bcb62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01b5f5787cc9fa8540d098cbd27ddef798acb31fa0b4ad29a8ff06de971043b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `094a985b55cf121857310a238905a424f4a3e2cb9fdda4f9cc8b610922c60dca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b5a350b263be64e15d7dd422662a2b9f80e3a8d06aac44e920b3853cbe94f0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c89b1ab4c47e6d8921354e9db788d48d2e10966a21f106a2938ccb8beba26a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39b4377d19fed87baf12e5fb15ad606fa7371b8c346f03118c64e77c42ea9fb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2a89830f7b143c5713bcc1b159e58606b5dbdb71ff1d0b75a617ccb6bb65573`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a8215c069e2539630203430a9e1b366cd99ab02f368537edbf1bd91f2613f71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3196ebafaed435f7cda9cf5e07d0919006b8b4d69d5f994b4582a194225d6a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd862b8d4efc14a38503f3d0ccbb312d719e1595440b2fc31b8691819155fad6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8eebc9682668cff1b397576a76c2f32b8374becc4ef267cf012edb541b6dcfd2`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
