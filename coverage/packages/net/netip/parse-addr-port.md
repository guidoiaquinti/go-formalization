# Independent review of `net/netip.ParseAddrPort`

**Verdict: FAITHFUL**

Reviewed author commit `752e268` against Go 1.27.0 `src/net/netip/netip.go`. Splits at the last colon, validates the port before the address, then checks that the address family agrees with brackets. Leading decimal zeros are allowed for ports. The controls reject reversing fault precedence and accepting bracketed IPv4.

Pinned Go and Lean matched 574 fixed rows and 60,000 sampled rows using seeds 17, 2718 and 65537. Nine independent literal fixtures matched both. Eight altered outputs disagreed once each, and two separate Lean rows exercised 32- and 64-bit prefix conversion. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/net/netip/parse-endpoint/review` after building `godiff-netip-parse-endpoint`.

Failure comparison uses structured categories. Successful values compare family, bytes, raw zone and numeric field. Receiver checks use nonnil destinations.

Evidence SHA-256: `8ca08ac430d31f909eb45a3fed3bac13b210aaa3aae3906ac570ef242a1cc3ba`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ab6ee8edb43c4776e5e8392655d50ff27beb8795ab53146b0009116e66ef677`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a81e095780a0f5e6ea730e35893c8195e11bfa2f9362ce2995aff878d02a76ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `031044f17a601faa30447e041085493ea20e1bc8458cb4947531797d85814bc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48024236502b0119a792afdf7a19f046cbdd9ca77ad535afbb6c20ac62f88a5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `043908b7cf1eb509ed270e88e428f72b20822d81366dbabea6472961a30505fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32e1e5915c651af1e0166b65df337dfebe8210d56853b6b7658b8322a8d89dc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12f63f2ce5d4e07f1a8ab810bd7fa086ce7a344a7a9dfce75e563e535ec148b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c521d0dcc3e6581603fa0d6821e1bd75bcda3a73a69c42f064fb248188b48fae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33fbcceeeff3784289507f5ddbcad679d4f5039856914e60d8b19ea276c47826`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e5f993095a54a079ce8efd3b3f437c50f99f1ab1bf4473a281927968be588e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `645963f4fe45304f1486d4a98a55fb1ab46dc0e205470785ed6c6266ba6e2f58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42a8acb5bb4e06b860ff364ef2b27141f28aea0d9688990e9e9ad6963dfbca0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2398eb9576f5deb4f5424c01f657c4d18630a50c718104e5aa7d516e86f9ad3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `254560beb0630ad9a0d6375bdbe68320c72bb8f0c70b5257a913037f287ce306`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbe654fb2b0da7fd7de69b3a7558644feaae9de2bd15a752140b4bc986142192`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `083f5f865002773f66a3f7c448fe1e6cac082fb221e5020a026757611078b729`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8843da8ac8ed87a4e5877435e811dc8d6bd280841e67b368fde546cb880f2acd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e321dec8e4519c10d83cb83a0da9696d6bf7e21023142d09e2603060c606579b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d27bdb1e5361e85b8f0d4df3de78a6e5f0970dcd340e7abf0a00b74f7fa15d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a99cd6aff6d2206aa0081fb7caea9862112072b00b1a404d191fbb56a13c8b72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0cf3768c71af09619de6b6527bb526fa20727ddaa19cf0711cb5f63510cb884`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53ebbf021ca093d3f67105e04d00537cf8b4ee295491bf19c8a260aa1204f1a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44b384545656f516d03ba95885faa0f2ac499340a78ae62db810cee3facb971e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fa804e6c636b37c59fd9e0efa9d51a7cf0e89bffff459aba1931d78073fd6b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dae2fa4378d0f98f28e6bc67acaf00073dbc2cf741f651a1fa2fff98b3eaaa64`.

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source splits, checks the numeric port, parses the address and validates bracket use in sequence. Parsing the bad address before checking a bad port failed the control. The differential replay agreed on 574 fixed rows and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `f3f1c53e2430d603a7fa10685bbc785d9badfd8a6e664bd3c857c0d5b4f72b38`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
