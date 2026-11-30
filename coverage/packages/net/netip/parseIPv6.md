# Independent review of `net/netip.parseIPv6`

**Verdict: FAITHFUL**

Reviewed author commit `0dfd0c8` against pinned Go 1.27.0. The eight-group bound follows from consuming two bytes per hex group or four for the terminal IPv4 fields. Four hexadecimal digits cannot exceed 65535, so the Go accumulator check cannot independently fail. The control verifies that a bare double colon produces sixteen zero bytes.

Pinned Go and Lean agreed on 374 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. This includes 48,000 constructed addresses with independent expected bytes, of which 36,000 are IPv6. The scoped Lean kernel audit found no axioms for the four registered theorems. The independent control ran four rows and rejected five deliberately wrong outcomes across the batch. Run it with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/net/netip/parse-address/review` from the repository root. The unmarshal receiver is nonnil. Zone interning and formatted diagnostic strings are outside the claims.

[Reviewer control](../../../../difftest/net/netip/parse-address/review/main.go)

Evidence SHA-256: `eeb14e1539eb888a94bc93c32478b2f96189a9c9bbf7dc8398971b29bed386a8`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8edd29a267a7a474d7537e632488fb89fdb4c05cf41e9bb2272a536bdaacde64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a92ca0f06dc8ade96083844d3bb1b86f82e6c218e8b36fa43f586ad24f4f4e23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f0b41dc80c8dd1285662c902bb647ac5899102f7d4b6ac9cdad462ded589f5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c30fb53982e21f0088d34333f6c3e3c5feef91eb161d0869baf2c598ded6fd69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c40b31e9086b3edc7735705a04e19290b20544a8f5c0c5dfa3b027d218da6e13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05c1dce9b2ed4364680e24d075a69dec27012dac4fe7465c63cadd01394b0a1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67757d9b9a45bb29363819fc338c911f575b4862f62bdd3afe51c1b5d262e001`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35f886ddc5c5b69e31739c0dffbf3cc16dd8527fc50661f87db4e2e864975a69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3795e021667254514c770b0b09cb80814429afe7b3bfb2ef6e536fe53082cf43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e8500fe59cb5c76326a1cd2928ef1deae1c8817fccab02aa9e0ae973fb1eb8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66c63f4dfe33d0ba899f0ed0bc1dec6590e34887068b68204db97d2eba43aee4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ee7b8cd2fdc366c05c265a3571287a5d88ef73f2592e2b29496b760d8c9e140`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca845530a6f9044f238994b372d17d5d31c33b60993dc64f75b5d81379f98db9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5d10b8a36ba6d8316f91c53fa5818397db0a4897590087d2cf1a73d10a7daab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b03bd5981ab988cf152dbcef4e5b3ef3f17cc398fe622331e0073b1b6696be39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `012545ecd425eb2b5deb26b2aa65f52f34f6e41bae62f99fb28a8c29d97e8369`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dc27430b9dbb8afb22472c3a10f14f2358f03f094fbf9c7f240b86c3e66e08f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `892e042e07799167e340a0564b21d78f5c604d0e73c61ef27f0ac57a3ab7f2ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3b13032975d6d18050257a1874ebf4abdd5b2d3d5251b60a272269c64f34779`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d4da86b0e94fde2722ae2c3324967792f0c0e64237b3b9827c0bdab15b52800`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8e810f1dff97c7821a796963564f5bcacdcdfcb81f64bd91398f98e3b4ef4d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68785bfc856c0c1ed9ddc9a497fd001c8be10cdc145ac6867d6e453afbd97192`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d986303963b0fcbc0889d135248743b5beae86fcfa52be738ab08b1042916cbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9792ea7c34921c0d25e03650d712c65fceda6cb55a59b4cb58f518b6558c03d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8ef7ffaec25cd0111716d96a8f2f6f030e9309cf1e2ba8fe76a35f4ffb8b85d`.

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source tracks hexadecimal groups, one gap, tail IPv4 and a raw zone. Returning loopback for the compressed unspecified input failed the literal control. The differential replay agreed on 374 fixed rows and 60,000 samples across seeds 17, 2718 and 65537, including 48,000 independently generated known-byte addresses on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `677ce3b7030e1f2dafce4b1df7d269323592ef15dc9b48830d115a23a5d5f4fd`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
