# Independent review of `math/big.lshVU`

**Verdict: FAITHFUL**

The native darwin/arm64 assembly is invoked only for documented nonzero shifts. The left carry is right-aligned in the returned word.

Pinned Go 1.27.0 and compiled Lean agreed across 62,304 shared rows on darwin/arm64, including 2,304 boundary cases and 20,000 sampled cases for each of seeds 17, 2718 and 65537. The independent control checks five literal rows and 512 cases from seed 379 with an oracle that routes individual bits. It rejected six altered observations. The replay checks matched lengths through 16 native words and both exact aliases and separate windows, including guard words. The scoped kernel audit passed the registered properties. [Independent control](../../../../difftest/math/big/vector-shift/review/main.go)

Run the control with `go run ./difftest/math/big/vector-shift/review`.

Evidence SHA-256: `8a76af0a5411f70e199d001946c0d322ede1efae5e9d6934a844d7e94dcb53b5`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `873e371f1a1ce7d6398cd3814454b75decfec2da186d4fd3c7572aa7516a5a7a`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `84b1d21e9237a78b2f37ec7793e2db24bcfce1492f03aafffcf553d885415344`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `776504a594f4e1505cd3c383050ef7d265d8b4bcc60d6e42b6e5901ee4e6e737`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `117cb041fd9cac5ce95dbff27bdef845006439f711345442b3990077ec12bf78`.

I independently replayed 2,304 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered independent reviewer fixtures passed. The scoped files match the isolated replay and retain the native word-width and alias limits recorded below. Previous digest `0b7ec1cba477aa0a9f60ce2b2937c2415a7e7f53dc3219567fe59b9398eeda6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33ee19a6b390ad6e3f77a43841acc38fe15600c4e860486137befba45eac2dab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `274dd3dba8ad1ebbf56a02d330abefa733fef33f645fb7d9c860ce8f1bbdc7da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a927f97851d5a70bf851bf550e928e51327a163d85dd41433c99fe7ae5a46e47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a1ce0afc2359909496de50029b6fa5170cc3747c4e6229fc949226c5b47aae9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1295936250205b097c48873f7ea95934fa5e8833ea155cc74748464e251fff8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `021ec94a46983b8a3108e116f8fd3ad9a769e5f950ac592634e86c78f9cfff58`.
