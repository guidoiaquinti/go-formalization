# Independent review of `cmd/compile/internal/objw.Uint16`

**Verdict: FAITHFUL**

Evidence SHA-256: `05b8faa4cc405c924e73da7c13af489a2c098b75e515a9734e9657ebec176252`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `faa9ae882d6f5154fbfcffc697eed5e6b79b49ce79b33ee2cdcd810fe5d402c8`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `9dd1d29a753944137e8b32e532f197058f4c91229c1f56a877060d45e8c3ac97`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `7fcae44c104c178f4e10d1f2e56da619ed4e061b960857a5e4a9c5b4c54b90d3`.

The wrapper writes precisely the unsigned 16-bit input. Go’s two-byte WriteInt branch selects the configured byte order. The Lean theorem fixes the corresponding little-endian layout, and the oracle checks both orders.

The current replay passed 1,200 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 2 fixed reviewer fixtures passed against Go and Lean. Reversing the two written bytes changed both controls.

Previous fingerprint `9cd64e403194f1373d1766187c6e6a03eb0178bd158604f92d4935d273bc327f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f431d9cd332cf241900d08e824556cbd536c5de6e730cff836438e3a0fd26a9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d06cf103e71f76dc1ea84d39a75996430286a1ef6ad2688a2df2ff6c62fea994`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43aada0a97e69de8111349865b5cfc5434ba6cca00830dd5115b438e02af5f76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1aa473427bc0bbb0d03b8ced45862fb1e4105510945ab7d37ab5b6e390929810`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bf7779dc72db8a4c0c543ebd2d9ec3d7224a76fef42632cb89e66e0113a21f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e46c3dba4968b719b1888685f386312d8197c30d99bf6a1ab90c6787986b270`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2e97143d1bb8bda58709551d2cbbff4ce10bcb9688419f323506821f0323d86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a1e2007dfb69feb593460b6c0aff559c2ac463aeac74b2d393d857ef7274989`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a8348cd7fe5ba31d01ead29084e38a92a4ffeeb2488d6213928db4a0cd686eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `747ecc27aa90f123ee69755513d8753bcbd7a3fb4d79b1c7b570faa71e706d8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a951013e76512d138cf4b19e262030e0556509ad35dda082f681b470d7ad697`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb2a140badc9bae1b555a7421b1a1eb204e360fd88ea23002562a3485aa1f292`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b76e085b58074978a40fb722bbe80db7913b7791f5e2a20eb84a08d5ee64057b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15f9d96c7a6cbadc6797a795f1521f20745f758671a0172d4d7ff2b1fde0aed3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59c39022e140f67b3571c82acf89dc7d08bdefc51d7af7e840e11d1abeeaa1b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4eeac6d16923c5010b4ca9505f3cdaa89073208c9024da090d0582548793a78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a907ce697aeffa533ac19375c1e76f182c280f015ba2b1f9054ae10914dab995`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56334664694fdb81ed147d7cc85e7ca9d888a152b4de83b9dac6451a8244ca9e`.

Writes the two-byte unsigned value in configured target endian order and updates the ordinary data symbol. I traced each wrapper through the ordinary integer or byte write path. The pinned writes advance by the encoded width, preserve bytes outside the write, zero any new gap and promote BSS kinds to data. Integer byte order comes from the configured target, while Uvarint emits low base-128 groups first independent of target byte order.

Pinned Go 1.27.0 and compiled Lean agree on 1,200 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Two independent literal fixtures exercise opposite endianness, both pointer widths, gaps, suffix preservation, existing logical size, BSS promotion and the varint continuation byte. The reviewer checks reject a changed result for each declaration. The claim covers ordinary bounded, validly aligned in-memory data with the listed symbol kinds. Relocations, executable objects and allocator identity are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/objw/data-writers/review
```

Evidence SHA-256: `Evidence SHA-256: `636e47508bffeb0abb289be82e532700ebaaabaee704243a5304c98310363e5a``

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
