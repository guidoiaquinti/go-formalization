# Independent review of `math/big.rshVU_g`

**Verdict: FAITHFUL**

The generic body copies on a zero shift. Its low-to-high nonzero sweep takes bits from the next higher word, allowing the exact in-place alias.

Pinned Go 1.27.0 and compiled Lean agreed across 62,304 shared rows on darwin/arm64, including 2,304 boundary cases and 20,000 sampled cases for each of seeds 17, 2718 and 65537. The independent control checks five literal rows and 512 cases from seed 379 with an oracle that routes individual bits. It rejected six altered observations. The replay checks matched lengths through 16 native words and both exact aliases and separate windows, including guard words. The scoped kernel audit passed the registered properties. [Independent control](../../../../difftest/math/big/vector-shift/review/main.go)

Run the control with `go run ./difftest/math/big/vector-shift/review`.

Evidence SHA-256: `d899e52e4029eb1cb85b4afb4267133bccc5765142637edcd9e2524953868b7e`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2b90c420c223626c6f000a21a3b7a3db8557496f350d943398a23ed0f58008aa`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `899b13aa1c7a3ce4d85a1773f2c6a1885d73b069a2ce0ad1103223b6d57a827e`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `22a6f3ad32e8a1fa0216077f6a7142a803178175f468a644151068782cca7015`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `cc6b1a1f494a4e771820297ab8c69977e341045cfec6afce4dee9d009c2a4377`.

I independently replayed 2,304 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered independent reviewer fixtures passed. The scoped files match the isolated replay and retain the native word-width and alias limits recorded below. Previous digest `77e5766328a684e5fe39f4e317f7d8640000d3030d2b213578dbc706c3978179`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2287a9939176603a27cc7472e105ad6fc5ec3af56a6e8f2728ff1281b726dca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f400578d6b95bbe34a00913490068021c021734b54dfd81d1e1797696d7e86f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf2fbda4a579218280e5b03185c8e2eb5aa0b944cf6638320577921972e2d517`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fdf9ee2bbcd084e28e7018962df2e5f29ef34a123fb99f146f81004b104208f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd6a8819fbf6e48fb2b33ab7cce675b768d98032a430882f275908d836debb9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1038348caa988621b7bd897ca242c59700145f271807af4dec96a47692a67cb`.
