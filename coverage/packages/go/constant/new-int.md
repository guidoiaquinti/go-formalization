# Independent review of `go/constant.newInt`

**Verdict: FAITHFUL**

Reviewed author commit `342afee` against Go 1.27.0 `src/go/constant/value.go:273–283`. Allocates fresh big.Int identity and initializes its value to zero.

Pinned Go and Lean matched 140 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal cases matched both. The control detected defaulting to one in 4 cases. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/numeric-conversions/review` after building `godiff-go-constant-numeric-conversions`.

Lean represents exact values, float precision and opaque identity. Native checks actual fresh allocation, rounding mode, zero sign and interface identity. Integer-to-rational conversion uses a nonnil initialized source.

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/NumericConversions.lean) · [Comparison](../../../../difftest/go/constant/numeric-conversions/check.go)

Evidence SHA-256: `3b118eb458acc0a8b7fcaab0565a82914ac6610144c640c3a3cd25993926cc1a`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `ef6888a956c0499b094a844248bd89ac0e80c48424ff93e0556110f7d4882b6b`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `b338ea3e2ed879ff9b47eb8626ecfbc8c866e68785e64d6d32fd88547fcadb0c`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `08a39e37a678f05d9b2e3bd9fbd1d2fa8d44651212577af9152cc2e17558c4fa`.

The Go helper allocates an initialized zero integer. The Lean cell denotes the integer value and supplied allocation identity. The Go overlay checks freshness directly.

The current replay passed 140 boundary rows and 60,000 sampled rows across the family check using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 4 fixed reviewer fixtures passed against Go and Lean. Initializing to one failed all four controls.

Previous fingerprint `0a42edcf4944fb54ae69ea0dbd2d702b6e071e19354106f37d67435630c2363a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8dad06da52021012f1f624141ebc342ab4caf583e513c25f00781519c3ecd5e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79177b5b5e6b48b9cf014b473927632849b6065d4db141dbe3aa58aaf9694654`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15531b6c8c00a427957d293eacd608658ab53d1a7b26875d8e61e97c9e202ac0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7be491dbe6a06a0982a30fcd725b45969a4674d1e5f9e39af3960907cc428c61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a292bd41b3af802f33ed1aa7675ffadbc6bedc8e90ca87c8d84877d630942141`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4abfd04b46f7e4453b397142765af6666f82c284da3cb8bcc852e825ac6fceef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1f05ebece5de2525e30c720a098d70f6e3b94d6a5e24a3e71a8f404b4d7f4bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fb50f8598911a7436edccfde8f256096a3e9e05955b90356c6cbf4009ca8285`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bede352778521746d68bb54af9ba26b4a3da02f349288c8373a7b3aa0147a46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d617253be3a3cab252f192b9f898fb7afb75dc90ef4f16b663ada19e471ea358`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `333b88daa06a5d40cfc9edec07badb93bc76714322a77764cb217da574647b4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78e78ffdb6395c34b8eec13321e00ba183fc6a11f743ced14c8b1da7526b4829`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b1c8feeaf4107943003db10a5b6ff0f163ca23053c46ed5daa114448521c8fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2581995b282ba7f0b69b81fb930cb06eddbc063a51463a4d5749bcda54b4a74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2c6256aa8c6da1c6e29a855bbb285fc266a333ab0a71f44f9099a3cafe223e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50fd5ab04e1e465a983ac5631198f0c7937dc3692598622777da0ade471bff3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42fe0c637bdc2d46f8dec3203f24e60d47aa16c08758836845549df2ebb0bca8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9ab3db3ec30aeec186e4aac9fd9e3b936e3e2da16cd06a6c054c03315c569fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcb054ea8636205f55d64c4bdf8571e13dc7da0e310e8907f0f31aea228eddc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f2055f1c43bd0266e8b7ee98fc1e230f3597852049671ba700290d5a4313456`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd8937d35bc573efee341f2214311a830a434e114f26f062bc51666b8668475b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc36d4aa5e33a9bbc5d3736e0a63a4b2f417e123f036e082e27ea0fb6a8db0d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `263bb3ecbddad444cf5b36d3cd79ffb0923aede4d89ae0eb10025c7c189289d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b16e6c41a8983d0e4f74192f2f2ec7cf4c4f66bb89e678eea6ca419d49e507ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ee253f40f612dbed0919ddc52873e1962e2844da106518be959c6374bea5752`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
