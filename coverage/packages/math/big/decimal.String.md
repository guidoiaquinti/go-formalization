# Independent review of `math/big.decimal.String`

**Verdict: FAITHFUL**

The source places the point inside the mantissa, pads before or after it as required, and emits zero for empty digits even with a stale exponent.

Pinned Go 1.27.0 and compiled Lean passed 61,232 rows on darwin/arm64, including 1,232 fixed cases and 20,000 sampled cases for each of seeds 17, 2718 and 65537. The independent control passed four literal rows and rejected eight mutated field expectations. The scoped kernel audit passed the registered property. The replay stays within the registered decimal windows and output sizes. [Independent control](../../../../difftest/math/big/decimal-round/review/main.go)

Run the control with `go run ./difftest/math/big/decimal-round/review`.

Evidence SHA-256: `ebadd54d586e41d2d3646b51b801c7f6538aac61570f8e16a48f8a051fd4887d`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4c02a1e4c338ad4f6fcdf030290fc8f672119c88a543e04cae60906077512808`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e397b8cdd5c04810c02b3b6d8213bb11a7d316306ca37622903c4ae42c3bce1b`.

I independently replayed 1,232 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed, and the scoped files match the isolated evidence. The previously documented input limits remain in effect. Previous digest `e4e4d90e40c1cf7c81dfe201a8a1cbe7475036dd24c577e6ebe336021e5266b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0e2f4865d6be71a88f0e92647b9322495be59f19b2e7956bdd81f0c4d8eaf33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b11d93a6782325800459c636fd2fc3350be9145010228e552795a524df869ac0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e56e78abc2434dbc0f692f1925ba66c6c8a52484ac23f4f44c34478302da222`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96c9a5a026e81b2a1d486991f6163965fa96995826319b6ea481be2ef47f6db7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc994e4aa3ab708c393b110fb682facb97f8ad010c3c000d6df3e7a3225d9398`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `955791e79ffe1afea1fcfc87b30f34d98e77025e35b69404818aa399ea5005ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0329b3191a8a28dafc7f87c45650156b739fb41cc682086ec773f543f2b50177`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32a2b004218c180df108856c6ba2e5dd42859c56dfaeb69504c2175497653578`.
