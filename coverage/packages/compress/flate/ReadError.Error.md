# Independent review of `compress/flate.ReadError.Error`

**Verdict: FAITHFUL**

The source evaluates the offset field on the outer receiver before invoking the nested error. A live typed-nil nested receiver can return bytes, a nil interface faults and a callback panic propagates. The theorem represents the callback panic with one call. Native Go controls directly check panic identity, which Lean abstracts to the outcome class.

The pinned Go 1.27.0 and Lean comparisons replayed 280 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. The scoped Lean axiom audit passed. The model is scoped to signed offsets, raw strings and the measured nil and nested callback outcomes.

Nine independent controls exercise all four methods with pinned native Go and Lean. Using unsigned decimal formatting disagrees on 4 rows. Replacing malformed UTF-8 disagrees on 3 rows. Formatting the nested error through fmt, which turns its panic into text, disagrees on 1 row.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/compress/flate/error-text/review
```

Evidence SHA-256: `698ac1ba1fac16afa0e6f71b48edd9b15435d13345c8a6cc8ba2d8f9ec09a1e3`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d384cc81d5620e6add25ca6005fd58745e816f0a49aafe6774ab3d9be73e5cb3`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e62ce7a7005f2d85cb7abc4cde8f1811595388ceed0f6da53641637638c622c8`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `5f446b564a2c83329d0fe312d370fe686d37a7c9c6a4b825d5571387e1cc9408`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `aacb46082944df206107d6a2530c84f6c17ebb3e5aec7f61570050a586bfd9f3`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `fbe8e3b1adfef72fc1ad408790657221b947e79bda8f4d69a0d1bfcef67e86b1`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4978511bc63d4770ddf32d491a8bc7ab2cce740b6980726e91a38f3496643d35`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `9e2341d68b2abc1b5a7e68f91a8aca0a313c496c2c12ccad9161fee295ff2b9b`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `65b92024224acffe3994e44c35bb69da0cc83238e960c8acea36f325c8477c79`.

I independently replayed 280 boundary rows and 60,000 sampled rows on Go 1.27.0 darwin/arm64 and Lean 4.35.0. Sample seeds were 17, 2718 and 65537. The registered reviewer control passed its literal fixtures and mutation checks. The scoped model, differential and reviewer control match the integrated files. Previous digest `fe3fb1ec84aa879eb590f24d467f40371e3ae80e9e914ea6d15160e93a8da24d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60fcf5c13d1ffaf488d3edcc44fbaccccefe75e976f068cbf69a20b81bf2fb5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57ce31485ddd279a73f197c05f24a6041819b4e95cccf4cc35ce7239e2106176`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1ed3018d9f3545d9b4a08a37f0a3a14703df7ce7f161a2ac5a11bf2f5356a67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `953417099cca1e4ffd23e74e5472c9ff68df229f431fe7d74692bd5c900ffa7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b83c343a9652bddf7ed59f4cddce16a152f4388ebf6682e670ecc6e0c4ce2a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35786e1a9a13a0db2f0962616ad4c3fc22ce677a33b5173fc055992542b9e13a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02e43c7663cb816b851138a08e82cb965f05d7e8b2992f16545bb16d5c48fc35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c08404006db47161778ceeacd8d3cc8b38f9b411b2726c0be67acd3d728f442e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `414856a2cd68df427ac0faf0e246195ce308d76a523fffb028cc0ee099587f46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6edb107ebc10d70fb63d4e02249c95872b1616bdd35f90f82175a47e1e1b11dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16937753eb408bdb70165b79caf0cf72d81cde84d9f3b9a7904a737e6eca9b1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d7a4d3bbe05dd971a69f82c784a74675f10d28b976f3781f3979223391c5e80`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd9ef5a9d4e5bc7c1efc945298821ef148acd0158ea0511a102675f10fe049ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a47d7eb7ed14d80593d29a34db9bda9c6384b3578dc374f3f9ac73f3419d3ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `296d4ed5168f47fd2912db29d937d822da9b83da323ed21ad35d9e4ab5a749f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a07f7f92b6f9e119ffcd1741d2e14bb41754f86fc05fb5f17e00612272792472`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbd451ae3b693fd43231bd21afa810aaa92365ba9650257e65c4ee19788576c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c664a0644556bced48528d8f2eefb585728140bd66d1400b2802cb42096a937`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adb2edc103d8aea0a039736f65542e16068449a169ec4e780781a73f91ae564e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a351564f47aa3b11116ddc382718b775548f5174a01030cec4cd311b8f749485`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c4dfa10dc416faf9641af8554dc3a71ded05ac0a3dc00bed7304f7fc20d082e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4a7e1e84efcbe9afb1ac9fbb86d6211fef1db5c60539926ddf2c8715bf04a3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4722ad81f50058317ff73a172d7b1dd021566d1d23358f3716cb72ac9408b37c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29bfe91fe0468747bb27807f1b881ce111f80bc2ee2d7ddfe2507bc37986bbd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b253de3b2f222a948130967603df356ec383a06dd368d20b4240d36526db1313`.
