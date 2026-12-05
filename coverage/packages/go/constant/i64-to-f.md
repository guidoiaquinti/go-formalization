# Independent review of `go/constant.i64tof`

**Verdict: FAITHFUL**

Reviewed author commit `342afee` against Go 1.27.0 `src/go/constant/value.go:273–283`. Converts every signed word exactly at 512 bits without an intermediate binary64 rounding.

Pinned Go and Lean matched 140 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal cases matched both. The control detected rounding through binary64 in 1 cases. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/constant/numeric-conversions/review` after building `godiff-go-constant-numeric-conversions`.

Lean represents exact values, float precision and opaque identity. Native checks actual fresh allocation, rounding mode, zero sign and interface identity. Integer-to-rational conversion uses a nonnil initialized source.

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/NumericConversions.lean) · [Comparison](../../../../difftest/go/constant/numeric-conversions/check.go)

Evidence SHA-256: `455ccce3a9e9c9cf4eb6d236485fb8b4c6f9559510c8a60e272d1412b8d23bb1`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `a76e994f82782cf9da12353fb518e77e3fdab7aeab2456c0a16d728755aed422`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `ded80e3f105135d6a6fe43a3e12746cc76e45005299bbec2c98208eeaeeb29b3`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `cf59b33009dc6c612b2b3053e6a2a591f9fb553e7dc0e2cdf235367f35f299bf`.

All signed 64-bit integers fit the helper’s 512-bit float precision. Lean models the exact integer with that precision and native comparison checks exactness and fresh storage.

The current replay passed 140 boundary rows and 60,000 sampled rows across the family check using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 4 fixed reviewer fixtures passed against Go and Lean. Converting through binary64 failed the 2^53+1 control.

Previous fingerprint `9c3dfd207216b351fe21098279e8cdcc9459994b4b64f0e40c605a0d453c085f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c74ddfaaed5c9daee6fc3bf685560c39df2f54367cb6959d5735c60e694b61de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a9d61025791752c2d4a79391c31b2d28c33a6ba32892f87dc7266e7b44f5c73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e98064e7a0f68585f6b3a3acfd10904d269d91debcaf75dbaebb3582cf8ab47b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04d5e8dd7a7e2c81e6f4b1d2d1202894a14cfd459b7867b151f2fd188eeb1e1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f7c7fdf774c1fc4842e85e83bb9248218ec2ffec457d9a7082490c909ea3e8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e23371b084242ab296e2082bb8a5b18b9d2e8914a5092a1538d87ed1356cf67b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4901e45bf9958e0a1dd18a4a7ab241ebb9adea4128d10f9da767407c6c89fc04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2d4552f27f7a70ac6777ead2afac7002302a3868a569e22b85918da303bda98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6a5c0271d34d892813b53d173906c4da3dd0a6de1d1304a150a26de392efd39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1b603361301519236855fe2fc66f7a4a4c5d6f46e3224a7fc4051bba472c98f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d7da3c91aa8acdcaebc2d0171d67da078cbc5f7d3571c4b2901cde83f6a0f4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7b3c71cb33057adc7a1a1f5618d8d839a070ba2a348489b807527b97fc3e83b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `095a023709478617cee9eed0a66fec4acc676c8f1fc7e92d4536041b76efeb29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afa0aea53c764c63cfc8304690d8283080e5004c086c88cd0ea7c480e35492e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcb0be94637be19d555cafbef089c4df79a443e25da50b7649775ea90adbed1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `832b4a8bcc4d1c1faba18595d76018543120a4c934784952e90d106653f368a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1b04bdbb6d09fe9f0d495f1f0e8a85fe165f36bf3399185aa97f2a4d8a7afe1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71b94b63458aa3bc8fbac300986c36e5209ea877c01ff70e0bbc8c3a9f359a82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d172b09c1337838b00f8dddb1e289a273ac9eee3346ba87ef4609a3022840250`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `656491fc5cbdbc4faa89ac88b9b26e8b935156072cd2ed6a347dc0ed8859f7d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `019293a2a24042cae15c7aecd65cd121a0446e491ff9b545f67a626c38c6c18c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b1b9c694cbd3f76e01f2802e9c884ae5878e1bebf394b507f71ccd104b7dbe6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `434891ec441cdea37052010d3e6a0c385a4995aac8470bfce5952bb221a0a5dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ba8c18c9a9cb148c66420271cc32f3c0e86ad2c81024141c28aafe93da7166f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a364dd537d1da7f3b0bc22c75449772d77bbf9b7eeb844d8a32a0003f75a3be`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
