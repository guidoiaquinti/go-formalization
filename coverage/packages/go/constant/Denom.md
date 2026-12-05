# Independent review of `go/constant.Denom`

**Verdict: FAITHFUL**

Reviewed author commit `e5ea889` against pinned Go 1.27.0. Controls distinguish compact one from extracted denominators beyond signed int64 and verify generic panic on nil Value. The model consumes canonical terms supplied by delegated rational conversion.

The native overlay and Lean comparison agree on 2,688 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Nine independently chosen fixtures reject thirteen incorrect observations shared across the six declarations. The Lean theorem proves the stated local equation, while the comparison checks the other branches within the registered scope.

Run the [reviewer control](../../../../difftest/go/constant/fraction-parts/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/fraction-parts/review`.
## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/FractionParts.lean) · [Comparison](../../../../difftest/go/constant/fraction-parts/check.go)

Evidence SHA-256: `7abca42c7f1fc1d6ce291188522427ab16fafe4073254e3c2a40b6648053007b`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `478503fd5004500b6d3816a200ea7b21f1981ea6649d5de68a0035c9e5f4ce30`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `b70d02ba8e016119391accb44aec50b883a1bcd3c7e3281db6e9cedde035761e`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `7f544c576a665a1c527188a9d6d79d17560b112569f1583b9f0653d5318894e2`.

Integer inputs yield compact one. Otherwise Go extracts the positive rational denominator if available and uses the canonical integer representation. Lean models the unavailable and wrong-kind outcomes.

The current replay passed 2,688 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 9 fixed reviewer fixtures passed against Go and Lean. Forcing a wide denominator into the compact carrier or dropping the integer one failed fixed controls.

Previous fingerprint `c554e5d6922e764d5021dc96b4f71701aa1422553dee1c9de2808cb8634f4c80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `104f4a30f7ac193d283a9a04e94ea7e07eabef13125b21b5eada5ff93bd83a75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10ad3b35237fe30e7e7c8f3d398f5e59669f8425e91f95844bfdff59554a8718`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4800e890abf4f21fea0e6e0d06bdcca8098e8c157054b952d47da80847db114`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02ca53941294bc11f33cae86439295dd66aa4ba329f8c735594a6bff199d8a15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `277b2be78689531e9b398a3383e653531e991c09c65576f649040e1b75253ae8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `934f43b94cf80b50626e542b3d2eb795fa87aeec2abaf83f3a6d3fe7b35acf9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e7abcbd5db20c15aec737e31bee6c1f417a6592038d2febd9a9e70a23f496b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad46461bcf8b109c9b83e9c67863263f49ac38f63209cf969466782c5f74d92e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63bfc71f5902037cec45d77ef0f7fa52a1038fe93d45be8e40806e044c158952`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `332884ad9c129782c0b41cd028449caaa69cda4264b055027f02e0b73b7d076f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c93f28a1a20850e94ee7fcc96e971fbd42d3f97025e280f5bdfaa4f57ce469af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f02891c46b6e6cdc34012e778056ef92cf4a2f654597044bbeb5e80d4a274dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20b6b818e5031642778949840fb166c9c201cfa9032ce5b9018d4d22938dd627`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0093d2196055256e3d31c9c65083634c84099d5fb18857ef8a9f5dc2f4df403`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3be682674092cddc26902ae251110dc6852fc365bcc392839767379923c85746`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebb8932f1824288ed297a09592e6edc7101d7d13b4a0c8338e11bec175b740b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0107765e0598cb4fd6585ce9da9bac43d6e8553860b8be41797178852d9d6a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1efec78331044b342dd556717f4a37c5432eff03154d30840f4ec707b7f0f271`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57e02bbcb8669295d37864b2481e2b3633064b2325c6482e4b3807e6b17c34c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `802776b996c81525b33a9457ef667187efb9dc1210594d1349fdef57d871db98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71ac0d5ac4fe7e85492647cf6dcdbd73e7adcafc06af2102c9b6c2d8bd49e242`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `049c00e33e6401e82381f7b07f18aaaa3e5d92a027b3674c5a42654e52858d7f`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
