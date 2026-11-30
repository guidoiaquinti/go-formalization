# Independent review of `net/netip.uint128.addOne`

**Verdict: FAITHFUL**

Evidence SHA-256: `be5e66c1516396dee52f8de28010fba5e594b8061b923dd97b08709959529fb8`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0091011443df8980fbb901050c04d3feaead35e0aa97d8fc687ecd020b9be14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07deb90c7c01cd5ef62ed16e1f4317fe819213dc81637522031b7a02e255e55c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b7f84fb6ed52eb9ab959f9868454fde58dc442a38956a91ade4481a9b77de23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fd73c2cb7dc80ea9d8165d6ca2a75ab624c472d6ee477e500769a86418ee2b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5eba44dd13ffa3d56d9ec53d826936422a2b456aba8526c0971fc6f66562a79f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e00dc0cc07eefaf97e6651c796bc17c83ee17570d4a9f4ae6fe896b0038720a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bf8517ca4c85a7a3f22ab7f3fc4889a4eaaded7bcc987d1e407a941787f8dbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8443c21638bdba3222dcaf3fd82f3ddda5a5d04e7f50f751a58749ccf24855fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4db3bf3decd8ec1c4b610f9ba74e5876ba61ba17e1956f2c1cc35c9bb328575c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55948f82894fa060fd7d5696baf1e4136958d8524731bf57098de07256d6bb07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `716fb693c446e45f47a22797a42b9675ba490da93a54a6e53b1ce101a6834982`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd533eb06c8f3bf0831b8c86dc96e24d82ac92216203c4a029ba2855487d78db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d85627abcf2be48767135ef4c6511b9a2eddf379cff132234d917be311f59725`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acaad2fefdb5af0f6b2610eb4adeaa6309bf597f20692bc70ff316c73952297b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7a1abfb39cdec288feda06ee8f75c0a2613cde17b2113e657fd51de7a48f80d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4d2f261450983852956aba044c20ee6726f6deb1287573f4eb2238bbabb7747`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a039a4d1ad6d71d1510943833ab01b477b8d4ade9b4e3268645cbc5e5e9c56d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc4e6dde96874b664f78b87011fb44d48b93bb696648221edf02097e6baf3a76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a349f44deca90f203899b980f7691deb1f6bcd83070f415861a6d0eb65d9580`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0354737d1ede7f078da15ad5c1453b77b6cebd84882b986cb17158cbf155fd79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b45895b5ef2f0fdc0ae91e8355e5913979ad5773c93c8e1aad86d0fbd7e821e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e204ccaeab7085d0abef86416d559f8e28bfa32d2ca53aefef381ebf6e7a62e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79385412443a9a6f5d24c36dd79f8db090f27228bc0b71ffda5feae35eb3f731`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9efbb8da6f61d24f7ff0f3e825f1baa3351845dd1c3d3e3e1b10256f13d64e18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e900af5492d2c9311ac78c371f9159df3c52e91f7a3d72089d9aa79a7ba9acad`.

I checked evidence commit `ab8244f` against Go 1.27.0 `net/netip/uint128.go`. An all-ones low limb wraps to zero and carries to the high limb. The independent fixture checks both the carry case and the full-word wrap.

I ran `go run ./difftest/net/netip/uint128` on darwin/arm64 and reproduced 1,796 boundaries and 20,000 cases per seed 17, 2718 and 65537. The compiled Lean and direct pinned private Go observations agreed with the arbitrary-precision reference. Five separate literal fixtures passed both engines with `go run ./difftest/net/netip/uint128/review`, with eleven fixed mutation checks across the group. The scope records panic classification and direct field-address behavior where applicable. Exact runtime fault text and concurrent unsafe access are outside scope. [Independent control](../../../../difftest/net/netip/uint128/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. Overflow in the low limb carries into the high limb. Discarding that carry failed the control with an all-ones low limb. The differential replay agreed on 1,796 fixed rows and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `ef94ff27cea53f8eb7d7ef94d5ab04970a8bbba210ad6804a824dbc177dbc043`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
