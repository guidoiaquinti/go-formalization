# Independent review of `cmd/compile/internal/ir.miniNode.Type`

**Verdict: FAITHFUL**

Evidence SHA-256: `81b0e70e4204b2cefb80eee1a86e0705683382ca7c9822cb92f4b92aa00dfc40`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `af400080e006d9b6ef6b42d43dc4d0386dc97bca1379bb16822d3f1436588f92`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `0eb61c93530d0719187475e5f271208b34a5c76dda07e176c0dc71d1e8be48d9`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `a1cc5256fbd19ade695dca6bbc93c08637e70f88e4691821cbbb38a12e6e821f`.

The source returns nil without looking up the stored operator or metadata. Lean proves the nil outcome and the Go fixture directly observes the typed pointer.

The replay passed 4,608 fixed and 60,000 sampled rows on darwin/arm64 with seeds 17, 2718 and 65537. Both literal controls passed. The registered runner checks that the wrong result for each declaration was rejected.

Previous fingerprint `6f3273777a4709452a4729da122af797f7741aef6d607e919b2cbfbaf3118ad4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a894d79cb767806b2914ad2bf6b3e952ebad04caa7a25bdc9f25a7dd98d1962`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39932423d015b2ff5159c768ccaf2adc74f1da8de4502a93935de98067c46b6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d04bb115a31e98659ff246bb540bf4255f56658dc1ed58772f74b1caea572d9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc676c008ba6dedde158e937571f1509158c975f536f2e29e6af54dec850f162`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dacd496394e22461ec7e4ea9fd499aa4b620055464fbe0fbdd63813f29948604`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e5b84dad2039eaf86e0dca4deb4236423c733b6e5d5f319d5dd85c25552e6ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d58bdfccd418e83a48eb1e6743b16a72a2c1212b09c379178681648d4391ba65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3b795dcf028f0769435ece75dab9e0ca930a73951542ce0191d1906bb0cf918`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d587c48347006c4875eccf1d7bec550fa8c8873420d717c8cdcf773c185b665b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6050770d61af19ffae947e4ec15ccd3f1f27558321a0444df98247ae79467a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe8cd7945b7d9eda3624f4cccf6c33d7b53678f42edba46d4592dfc70a0d6ce2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67252da55a5a960f56e8d4f28b3e0c1ba0d3a24bcfefd2e02e8c00962a3fab1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b583d4d90fbd6587dc58c8876abcf10bd71066c1eba1e98013ecf60d253162cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef626a0dcf560e4532a0650c53f7f77d0547c8ced6c99c9da457f035d01b0279`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e716bf0abd2cef35e337f4c1825ed7e6508b6458d0c11c9bdedd496d18d7923`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c453f4612fa6a0a2494e5992de3727c3bcf14881ad0f599062ef2dbb10734617`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50a7afa5fb8896b71cb7277a7aee2cd286e3eb68aa68e26131556a9ff45d4e29`.

Returns a nil type pointer on the minimal node. I checked the pinned field projections and per-field mutations. Typecheck uses the low two bits. Walked occupies bit two, and valid setters preserve other packed bits. The native fixture also checks a nonnil empty slice for Init and nil type and symbol pointers.

Pinned Go 1.27.0 and compiled Lean agree on 4,608 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Two independent literal fixtures exercise both directions of walked updates, valid typecheck writes with neighboring bits preserved, distinct source positions, and 16-bit escape values with nonzero high bytes. The reviewer checks reject a changed result for each declaration. The native scope uses isolated nonnil records and valid typecheck states. Compiler transformations and invalid setter arguments are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/ir/mininode/review
```

Evidence SHA-256: `Evidence SHA-256: `c20cebe149274d32703165f89842af4e719d298b9cfb1abff7bb300a86121ea7``

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
