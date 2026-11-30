# Independent review of `math/big.Float.validate0`

**Verdict: FAITHFUL**

The pinned source first checks the form. For a finite value it checks the emptiness of the mantissa, then the top-word MSB, then zero precision. The literal checks include a negative number, a normalized mantissa at the exact MSB and a two-word hexadecimal diagnostic with a trimmed trailing zero and explicit positive exponent sign. The replay covers nonnil receivers and normalized nat backing length with a nonzero top word on the native word width.

Pinned Go 1.27.0 and compiled Lean passed 61,950 rows on darwin/arm64, with 1,950 fixed cases and 20,000 sampled cases for each of seeds 17, 2718 and 65537. The independent control passed six literal rows and rejected six mutated diagnostic expectations. The scoped kernel audit passed the three registered theorems. [Independent control](../../../../difftest/math/big/float-validate/review/main.go)

Run the control with `go run ./difftest/math/big/float-validate/review`.

Evidence SHA-256: `373a230e889bf10c4fc67541cbc3b41fdbedc1298f7ba4c4c4f169b7842dc103`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `25275fffce1bee3703c2d5d693ce1718e26eeb1c7532cc08f4a7ac3d80b5e70d`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6ef328a2ec3db73a1a990db6c219c051b8cfbe1585a22e5f5168328e5d9ae16e`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d5c2eaf7dc3af71beadde76b0140adbc89fd85a6593779999767aaf60460bdf2`.

I independently replayed 1,950 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed its fixed fixtures. The scoped model, Go check and control match the reviewed files. Previous digest `171d7b2a79d2de68e74e44264503b4ebf5e8d0a9ccd9622e7f14e25059ebb6bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a18a87767530080d4bedfa07a360e2b37adac95b0594d091e5377f38e145fd86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e4125c6645d758d8c20d8215838f8f10ad3c872e6db6c00418d8bc47b24fba8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98f914ab2eb36273fc8eb169ae0473f03fad67e7beb2a18e0bfe2331245374a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `091811323812faec8086ef8dd246a29654856c6a68b3a9965626a083b6cd5f33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90c69d93f887361543720c3ec39690bffc44618bbd4e1fd6e36f60caed098783`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf590ae18f40469f2108f847a7dd0723bf53ce8a56201d1bb0d5b0f4091be7c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9faa4a5eee5e4ed8839ac805fb51a94b53e5f89c725f3c422c5a8728898e56d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae0cf375eeef565bec0574f34af34c7ffbc250990b14dd70fa6d18d7b23fb009`.
