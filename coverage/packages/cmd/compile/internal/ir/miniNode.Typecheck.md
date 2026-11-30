# Independent review of `cmd/compile/internal/ir.miniNode.Typecheck`

**Verdict: FAITHFUL**

Evidence SHA-256: `dabe2b4b605b98b3fcbe43fe1f74a642538b93c1778241bd99419c9a94b20575`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `1cb5cb512cbf514470b6a691551ceeb4620e291a874792f344f608c0b3c1928c`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `4781aacae77f5ccc342511b1d42795219b4ee9f8731d162769c62647c18569e3`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `ed1c2f0fdbd81dfbf5666140a9959d550455f4451020f606a79e2e738d7f6634`.

Go uses get2 at shift zero, corresponding to the model’s low two bits. The Go fixture tests valid compiler typecheck states and opaque higher flags.

The replay passed 4,608 fixed and 60,000 sampled rows on darwin/arm64 with seeds 17, 2718 and 65537. Both literal controls passed. The registered runner checks that the wrong result for each declaration was rejected.

Previous fingerprint `882d31f483e46fcda43edf29cb573e7971db87e8ea4b7af3b5f12efb1a83fe89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad7045740db25c49d9cf05d2b4eb91ad333f1f50170c32b187585c43e4e44816`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `678c58355c701eccd1a6cffa94c39dfd23a5093ad55a3c2674df90b08b2ea097`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d215b2a44edae26b43e937feee63acaf4227f6048bcac0c4732021041ed1ad2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f07faa3da77d8ca968e903a9514f5823c60baa496bf207e0c548d16be30b308d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0c76f14332a7b932805be268766b5a08c43cd549d987707ae02e5f43d9ecada`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5daa8b1bbec3a0d275aad282cf35ec0496d71afb532c60b9ef0f4475e0e4350`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6081ff41a64a4c5011ceb553516a0b97d4c709ca9d99a7b44545c498bf9e6d5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea4cb3f863d8212c3c479fabe2ba3a239b33c3529e0d97ff08b71403d7d6ab7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d10d990a9b64570f4e7eea92b80bbc72af944c8ef33935c097277e69d19da266`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d2d55d47a0879b1ba22aada9e6b961f7c03e3d8685fc153f1e638c28e286fc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fad6496b3b4108f823402900ad6455d414698a63323dcfd303e220028894a09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0713672d9504fc22273a704f0abd9b56854db55c9e4e109dce423a3075399688`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `362a658c61ff2d9b618446cdf42caea8e44578dcdd416b4c3cdd0ab46adef6c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04033eac3743d18a9fbce767a25a4c113c3f526e6d300b2851b2f12ea8cd0acc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2a00450a712537457ba7982753dd88e184144ae0a5bb1b9a70271c82d167200`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `feda17dc527ff0de5ed3559fe19a4c57adffcf39a287cffebf3272c256fb4465`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42d5eb2f5e8291bc260e324f161a35761a8b8046174fd9dab0ce69adba67e4f7`.

Returns the low two bits of the metadata flags on initialized nodes. I checked the pinned field projections and per-field mutations. Typecheck uses the low two bits. Walked occupies bit two, and valid setters preserve other packed bits. The native fixture also checks a nonnil empty slice for Init and nil type and symbol pointers.

Pinned Go 1.27.0 and compiled Lean agree on 4,608 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Two independent literal fixtures exercise both directions of walked updates, valid typecheck writes with neighboring bits preserved, distinct source positions, and 16-bit escape values with nonzero high bytes. The reviewer checks reject a changed result for each declaration. The native scope uses isolated nonnil records and valid typecheck states. Compiler transformations and invalid setter arguments are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/ir/mininode/review
```

Evidence SHA-256: `Evidence SHA-256: `97a5e96ae675f85c1c43b0b13a4b83784c85a2dba2b9fcf40c4d4d28e60bace8``

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
