# Independent review of `cmd/compile/internal/ir.miniNode.SetTypecheck`

**Verdict: FAITHFUL**

Evidence SHA-256: `afc8541e2e686aeb3d74d4a85410f3b23c565072a338c2b8d3b5aea5d51d4ab6`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `a44021c125355ea22b24f928b9d90eb2644e9d1a254b383e7b27809c75a8ef94`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `a698cb2e74ed4e63cde1a5a402730e8fd62906287ca450c49efd1e45f386d9c4`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `9159c7a706dd052a5074f1f2c167f09ab92747f25a1e27defe82075b3e6bc0d8`.

For replacement values zero through two, Go clears two low bits and inserts the supplied state. Lean observes the preserved high bits. The range-check panic is outside the registered scope.

The replay passed 4,608 fixed and 60,000 sampled rows on darwin/arm64 with seeds 17, 2718 and 65537. Both literal controls passed. The registered runner checks that the wrong result for each declaration was rejected.

Previous fingerprint `92d7fc3cfe3ee18b22f7a6b8cbed79630a6a6373ba4b1822dbedfd7634ad8d70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3da149d27ef65b11a00c39f87fe4e16df6fe6ee17fae41385560c97b14490acf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02fc5579b136c3c4642f9f070052a455082cbcba47462ec7b3134a17d0712209`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0109b00c9eb05739843923a13728ba44fef2b80a8b21ff0b00de32bf83270d88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33f8003dd29cfdabfa659c7482376f2c5cd0e1924e0a4e2e8ca12625d86317f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e789359e8b00ea59052f5cde9181092fc4f1e1915278dc8797a7a27ea1430a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `444f1bbd90e2e4485920d43323ebe2be6edd08dbc18124dc003f84e863eec7c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0739e5ca7d7f33302ff735731416b4d51d9b3eedea678f0858a0f575eda11f85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae770ad1f850526e239b5f4b29dfb92cfdee92ca6995af35cd3aa4868f01782c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c03c482116765a27c7a52af71f144e9a65af5db154375d2d9d090726161612c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1075045de3d94ee3e20806b494a25f07ef2349fca72110e087db76ea38244ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5380ecd320298733cbfab8c9ef6d9b508e0211562a54e1e894cac205c1762e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ada7de595ac82a81f2e772d993355f8d0d001babef22b2c4bd8f45535c27a266`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `211d63d911c925d4b532547a5008e6c07d4f2b2cde5b7ebc41a0d897ce67b163`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `468d30b61e16766f6a828a755d786395a1508f66ccb29c5ba7bd5534c3add25d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24aec2edeaa7e962da4281007c3efda325882f32e876acbbac5ac87631437ab0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7718a3d0bdae3976dd13c611020345a1573793f9957be656755401ce677573fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5920b036d22dc54b05170cfa3a5199ff05a68964982c91562e1d912d6f2e3e7a`.

Replaces the low two bits with a valid state and preserves the other bits and fields. I checked the pinned field projections and per-field mutations. Typecheck uses the low two bits. Walked occupies bit two, and valid setters preserve other packed bits. The native fixture also checks a nonnil empty slice for Init and nil type and symbol pointers.

Pinned Go 1.27.0 and compiled Lean agree on 4,608 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Two independent literal fixtures exercise both directions of walked updates, valid typecheck writes with neighboring bits preserved, distinct source positions, and 16-bit escape values with nonzero high bytes. The reviewer checks reject a changed result for each declaration. The native scope uses isolated nonnil records and valid typecheck states. Compiler transformations and invalid setter arguments are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/ir/mininode/review
```

Evidence SHA-256: `Evidence SHA-256: `089d6e95fc4f84e49b7661812058c5ca5294b54cc8693ff823102faa5f3537f1``

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
