# Independent review of `net/netip.Addr.UnmarshalText`

**Verdict: FAITHFUL**

Reviewed author commit `0dfd0c8` against pinned Go 1.27.0. Go writes the zero address on empty or invalid input and replaces the receiver on success. The overlay starts with a nonzero zoned receiver. The empty-input control distinguishes clearing successfully from returning a parse error.

Pinned Go and Lean agreed on 374 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. This includes 48,000 constructed addresses with independent expected bytes, of which 36,000 are IPv6. The scoped Lean kernel audit found no axioms for the four registered theorems. The independent control ran four rows and rejected five deliberately wrong outcomes across the batch. Run it with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/net/netip/parse-address/review` from the repository root. The unmarshal receiver is nonnil. Zone interning and formatted diagnostic strings are outside the claims.

[Reviewer control](../../../../difftest/net/netip/parse-address/review/main.go)

Evidence SHA-256: `cb4d837c769bbb0d1c2fc763f8698c1c0ed0484c4a46e683866ab63af479f8ef`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cae276bbd0110f26403d064ad39e4b6b20f4f08206f2cf5465d2541d457152b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a91681107398a4e946811242a8e7581e7136b88a856ac4b2faab4a4ce300273c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e50f8bd4e65f7e7e7b780b85a2165aefc5f0bb46059334e7df70acc37bf088d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dd907cb9f655e61b1d2273e422a289038ca8b207cfc004f3d1a9bc0c48c9e5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45b13e18cf58fad849745009b92e218972ca8132ba07a27557a7a8ea94b456c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `256a75a00b6c3823d545430f1e70facbbfcf1afe0c813be1defe18bc8df8932c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8de6e331ae23897234ba6cd85d993ed5b3830a7ea5607333906b10701a9f940c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `752f15761e3f33c7a04e63e2b31d3f7da8120b89626737f629a8e41734d0a43f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3eb4efc779e27d3c15d0934f9a5eb6c98ca4486a41af0cb447196ac5c25420a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae9c8d5088ee661bcc6df5a5fc7bc494dab1b1fd11fbcb8ba2a95a0b371e059c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96ae7a60d3fac95ee9b565408cbc770b5b6083e733e8968642dd9c4a91a5a9b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0389e2cd556069b482fc67e92656bcdffa9d64810272dc26f79e41c01a0f772`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ef52f5cce98aa993b9edbcf733d461e0cabd55355d1f5d150963529bced060e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `893b23540607bae16c512ff25d36ffbe65cf59016d86388b4af54780962de119`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd9450ff84b69bed857fd2b36f4141fe5bd279046d47e2e3e51b2765656946da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44bd6eb5125618bc90f5b1e412768699827202d1d7624b53949a9e19783a52b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e6fb967b540a606b5453a0f1145318b682cec52feeb804cc85472776470acd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d59151e348377e7a012bcfb11ffe7f8bd09621764b55854d802fd7136583b1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8128da01ac61ebf4d3b52d0305b9d94b2f5dd7fa96cc1fe067cdc95bb51d5e3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `444e703d9b23a21760a12a32fbfa7c8a0cd6c35bef29ff1d9b70fb559a2af435`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d27166b854b978f9846df288ce3ffc7ce887f7093e2c7c2b32b38e646f42d52c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77bd6006c71a753fc2dfff85c5580c853ec6cf8bb01d0ae3f038a15558eac322`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `691d58766b8ab711e2d264718bd5486ef93de554ddbf61fc680c5badd1b86c72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b116addea4a137026ce0e7cd49c8cff60150c487c82a6a7576b35876aff94ef0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b999034a6bed53719d703f0a33c5d3a4043856700183d93577076755e8b0556`.

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source clears the receiver for empty or unsuccessful parsing and assigns the parsed value otherwise. Parsing an empty input instead of clearing it failed the control. The differential replay agreed on 374 fixed rows and 60,000 samples across seeds 17, 2718 and 65537, including 48,000 independently generated known-byte addresses on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `c011ff7f240d5c85cc2359372aa5cd61ccd7e41be822e22618f8a571a4611f57`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
