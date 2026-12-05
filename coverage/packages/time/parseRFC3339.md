# Independent review of `time.parseRFC3339`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/RFC3339Decode.lean) · [Comparison](../../../difftest/time/rfc3339-decode/check.go)

Evidence SHA-256: `fc895019c2761fb66d0388cddb490395c24ed73372d4d009d02bd056d4550b2b`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98eec63040842451b92a84f4a99aa4ffae2c091c9dd2d28d5e912c03c0b0bef3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9348f09e432f2b762af44433fa20fec96e2a6c10ac8d2f5aef198f2ed473e7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b67e6bc603efccf0f47bbf51836ef9137ff9f8cc43bdd32d0f42877ce7a94767`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc414b8993429432f9eca7d55e658669df1689ac5dcd632457ef3cfc3b10c927`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa9a3a69107dbaa17ee91802d7e23da46fa1f467dac6b6c91f771874bc8938f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f0f29dee90cadff715b3a222c30f52d9f39adc8c62b7cc86d6c74d40518c2ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d552c010440a2157ba2168e6d1a0422a5c4b6bb84f923a22e8d6cb4092192807`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ec426c68cae70f5a38284871e9bb9fd3c56b30282983f21edd831fc9a9bff6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b189fffa8813f3018e56b964f3bc5dc1949c492c822705aa17341dcb8ea609a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f5767437d9766867b27aaf9641e50cfba27ebbc3348bf47e855865007dafc65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `338b4bca41ffe58114b58683a8eb2dbfa030bc3842f27b90414af3a0ba1f7fa7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55094068dcb9de9ebd6d17cfe7d8104632fb1e8e4075d0bd5db5a1e931238d5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dab6dce2770d08dd9f6f1782ba15a6322e1d71e325789615c687b72a72225c60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d39bcd85583d8470c8a81189d8bb5fabde6ab1f29b9b7ec5073f9f70d44e9ae6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8721ce1214ea20a79b62fff1da4d7fcfd2ed01c5476f70b60e949344e2ba79f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb93a74d7d1fbb1d5d6b6b1db717a445b68595aa04e6b2841d454288ed2995f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `831b5ec7e3d5ab23c1b8efab54e5d8194a14f53933891efa84358a54117ceb76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11052e79503803a0bd424531de70668d7a072cf7cf68d044775daab7fda575c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ed67e0a32432461647da6eb41543663086b345172555cd13715fdc5b990fd0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1136850060e5480748e34993375e323c0d51a04eb4b36c3e877b9c5c40977c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `506bf4784e6dbf86b5488097c52395c9cf312918bcaf2f928763c088048bc0b5`.

I inspected the Go 1.27.0 fast path in `src/time/format_rfc3339.go`. Its fixed-width fields, separators, calendar-day limits and zone bounds match the model. The controls distinguish literal Z, canonicalized supplied UTC, a matching local offset at the shifted instant, and a fixed-zone fallback on a mismatch. They also distinguish scaling short fractions from truncating excess digits, and reject comma fractions, an invalid leap day, a leap second, and a 24-hour zone.

The pinned byte-slice and string observations both matched Lean on 3,105 boundary and 60,000 sampled cases on darwin/arm64 using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/time/rfc3339-decode/review` checks 12 fixed observations per instantiation against literal expectations and rejects eight mutants. Location behavior is modeled by the resolved offset function and logical location identity. General layout parsing and environment-specific location lookup are outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. Both generic native entry points enforce fixed separators and calendar ranges, truncate long dot fractions and select Local only when its offset agrees at the adjusted instant. The independent control rejects eight incorrect outcomes. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 3,105 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `47a792c4ba81f1b396d338d6bc48d92d39d129c0d22b9c14db0b68f1a61e0315`.
