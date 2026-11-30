# Independent review of `go/types.Package.Path`

**Verdict: FAITHFUL**

Reviewed author commit `d2dee3a` against Go 1.27.0 `src/go/types/package.go`. Returns the raw path exactly. Nil receiver panics.

Pinned Go and Lean matched 150 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures agreed in both implementations. The control detected always returning an empty path in 3 cases. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/package-fields/review` after building `godiff-go-types-package-fields`.

Lean uses scope identity tokens. Native compares actual scope identity and observes the constructor's scope and imports. Covered receivers include nil and live packages, including a synthetic live package with no stored scope.

Evidence SHA-256: `8d5860436a3e1848ae05506afba4ccf89b904c94675a5ef5dd1a17aaee8e0bb2`

The current Go 1.27.0 darwin/arm64 replay passed 60,150 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 3, 3, 4, 3, 3, 4, 2]. The comparison checks raw package fields, absent state and the Universe parent and fallback identity.

Previous fingerprint `2fb8c11cae166db434753760b0fddad773ccde72ea811ddf6ffda1d3818165a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9acb1ae40569a3cf0d3460a9d9c98840a391b244813b9401b12c058153200a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0a52d3830f4dab9f75f1b64da2258988baf1aa59bc29528189a005aa84cdb2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0245dbfbad3aa7465035af07ad418ef8f2cc17be869e5bf6d2478fa1bc82435f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2c37af45e394237138276bff504891cb632a1b3833b58bae53b749f811c3049`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d2c12a23e09305a927b117680ed2ba49228f3ace7ab0eca26abcaa9d2bc6ef9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d8b0edded294e88615f5e8445d57d7292321e1ef42cdb59faabd29d9d7dc149`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `350bc9264a28fc10f7bebe34e0015e09e15ec420de17187752fec92e7c8fc028`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93eb59db8872bdad77d9c53eb7e2af7dc582d8cd70143fe4bcd9e673a587577c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9df9538c3c138fd66c7160fba37d98c8c26caa177dcadf607104be5a7d9ee20a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ee2e17a292b9aa3759f12eabcdaf4681f91962a9d026b41c4bae0b163094e95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b7f638a3b3c781bec405ecf7d2a2ec7a6417d3bb1dab874c5c04006902ccd69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4235093eef50e90365b6ddeda3c93a510cf0f1644fe8a5747dabc2881995e1e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94635ae73d60d4f77126a5a672943cf92b14a41eac13264873f98e9e6d26a9ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae5bc8c706236a7bca01f607e0039e0753622320341e99fc2341a17afbf9fb18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2182862c7fdbb1537f9e7b1709f93baf2899e4d69bd6b860cf6226c48918cda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `369f5e856b42000c038c0e35c3f72c815da33186d6dc8324d7bdbe0d330fa119`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80120f99019934f71161076b17eb9357fc5dad7746de6a4a23f834a4554d4bb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21598fe9a84bea143e16f76828f295003d9bd135a3e9cfdf31d9463691a5f042`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `906674fde345f5b68933f256bbc2cf063eca4c90f4e316f196c972f60392450b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `342846dd2d810bbb8c5dbb28809e052511607e45df21fc0c0ed4976c62b2e744`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03c4e279ffa2018041e9624638b0a11681eb0d9162c7eb3c3468270df234eff5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c6e68866ddbc2b6030abfbcfcca396a33078d20a7b92718145c7fe91c139d33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ca42c9855c405cea8ede9b0a90df7d5666c1cd284f90c20e3202c3da2447552`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44445f1ee23f6f453c29f3b4ab923aa34c04730de8e4f1b2910384d46ad63b0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `408d6ad933f126b6b4aefe423a24cb41e7d436756fd6b2eb7e4a16db5b0dbcb5`.
