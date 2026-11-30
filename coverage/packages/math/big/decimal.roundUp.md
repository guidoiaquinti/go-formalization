# Independent review of `math/big.decimal.roundUp`

**Verdict: FAITHFUL**

The source walks backward over retained nines and increments only the first changed cell. Carry past the leading digit writes one and increments the exponent, leaving later backing cells unchanged.

Pinned Go 1.27.0 and compiled Lean passed 61,232 rows on darwin/arm64, including 1,232 fixed cases and 20,000 sampled cases for each of seeds 17, 2718 and 65537. The independent control passed four literal rows and rejected eight mutated field expectations. The scoped kernel audit passed the registered property. The replay stays within the registered decimal windows and output sizes. [Independent control](../../../../difftest/math/big/decimal-round/review/main.go)

Run the control with `go run ./difftest/math/big/decimal-round/review`.

Evidence SHA-256: `6ee9c08881f097bc8c2ab81510184114b5e3d81fb3fbbf51e3b1afc1d92c374e`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b3f35bb700046ff5eb7d66ef504f8046a285654890912fcb59e2a2b2c6b5ffb7`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c675d48e9f2b8e849d91c966835314ce0e277434f7d82342e99f2a004e5cdfb6`.

I independently replayed 1,232 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed, and the scoped files match the isolated evidence. The previously documented input limits remain in effect. Previous digest `dab3840a199997845597cfc1c195a2bd7215b9aaca8a859ecea74e539cc67eb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2df388303dd3959418bfc23f4f829a0676cb690656735fe00341b1eb9767587a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbec67232215c156307d1793581965981cc0442541238da900417140c2070ea9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3cd5ca9f280e55bae34af34d8c9df616a8c45f66f1b6814b7bd2a7f62128ee9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fb93ebae4ec8bf832773060d0a66d55628794c079a28ca6fe5aeb97f694022d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fec64d979f46ec74a1851cb3a92bc5a1da23a842aeedecd26f99638e1bc1910`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81df2ab73b72e39156973ee0b29dcd39d6d1778f07d1f2d6fd0e40a5396536a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1473c691fab6a4a289dda3ff0a1b4bd1ca8f4d727e91d75d004cbf4cccd0b4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4538f088d737e6782a4559e3f1cb3ff3a6d0604c0fcffc18f05b9f750c559421`.
