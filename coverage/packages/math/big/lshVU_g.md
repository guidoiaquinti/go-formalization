# Independent review of `math/big.lshVU_g`

**Verdict: FAITHFUL**

The generic body copies on a zero shift. Its high-to-low nonzero sweep takes bits from the next lower source word, allowing the exact in-place alias.

Pinned Go 1.27.0 and compiled Lean agreed across 62,304 shared rows on darwin/arm64, including 2,304 boundary cases and 20,000 sampled cases for each of seeds 17, 2718 and 65537. The independent control checks five literal rows and 512 cases from seed 379 with an oracle that routes individual bits. It rejected six altered observations. The replay checks matched lengths through 16 native words and both exact aliases and separate windows, including guard words. The scoped kernel audit passed the registered properties. [Independent control](../../../../difftest/math/big/vector-shift/review/main.go)

Run the control with `go run ./difftest/math/big/vector-shift/review`.

Evidence SHA-256: `117421eaf9503f8b05c9e63be349c64cb90388d97a8efa26eb5d00d468fd6307`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `64ef664a03280fa17ca3b8cf5c8273ca4ddb2b0596dfeb9f7fc862d093e31d85`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6f59b1b58e462aa7c7a2b04323eccbc833bc7ef70a746e9f41d30f2ced90c087`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6ecf17a27d4681a7eb590a25728949ae80f9eb6b493502599cafb053ab8bb115`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `77adb9b01d68fe6800ad3b7fa977e704fedf1f2ff8a0382a10da40faf43a127d`.

I independently replayed 2,304 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered independent reviewer fixtures passed. The scoped files match the isolated replay and retain the native word-width and alias limits recorded below. Previous digest `7a2fb95bf7feda46acb6365da7f92101bd1f88292dfbfce57c950e624f994a98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f89aa1365a2fa56ca0735346200fc00c543a3a7019c315934ff9709cc39e0396`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcdd528e67a5574fdf319c45173f7d1e4c159c019d987353772f35991506d0bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8775704c4af3e5814d56b0199817c0d87edd7efdba757e90afef89717a6a12f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd9ad7d7946a978e91c5322309b43caf6ec6259c0a81bb598322042dc009ec42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98ee0db16b7fca4318400ef23dd746cf25c4c1982975aa5c5cc47a994b73eaf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75a18b7466b641aba738da0f7881a460f49192c523fdc34ef329a0e7fd29987c`.
