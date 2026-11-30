# Independent review of `cmd/compile/internal/ir.miniNode.SetPos`

**Verdict: FAITHFUL**

Evidence SHA-256: `45283cc2a5922c6d0a85b8b17ceb0e45b506234f901fc63a68b80119bda11435`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `c864d08d823fd65d288b58855115714df3d520df01aa2a79e9551e76c9e7feea`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `e42a6e0be51237af06ef9e1208857cb8621e80a4abe075af16cae5b7b1182d7a`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `1d39e2ff8bd98255d1473cc52f97d87b1aac12e638e2e1e455275a1ddc7c9bd5`.

The source replaces only pos. Lean proves the position round trip; the Go check additionally compares the other original fields.

The replay passed 4,608 fixed and 60,000 sampled rows on darwin/arm64 with seeds 17, 2718 and 65537. Both literal controls passed. The registered runner checks that the wrong result for each declaration was rejected.

Previous fingerprint `6b627957079eef5dab9090324eb9def2e7c6cfa05ddabca580e13b2af6a41350`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb60bb7fda7943392c192acd4b964ccf07d97164661f84a01f72db33ff1a37b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cd9aa571aa4f325ba52bf982973683fe88a508ea5edb7db86adc84088dd9213`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a7539d7c4b9f0f376ce41be25ae38a47e999c42954cf38fa4ef6c763d7b8990`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02494960686d55c169f2a57914cd0843867008f6798c788cd5402887092327de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26a504c874fde7d96b31be5b0be98a1ed4e8a35d7e209bd1e459fb6ac8e74426`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fd1ab81cdf098688ea0b93eea7e91796fc685ae090fee782b42017b65677427`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a1acc55ba30907301817085a0c856c405d416fa67527d768495bb1dc39b54d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf8b0dc03e4e528e53b8114001167d31230b837e45083e5d719b6848857c03c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c1622e4c9632499f2a5672b4e8365dd27cf04805a57c974e09940683c81caa8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42c9e2b57a27e06225829816d446f1fc9f746caa80a60dca3accd956e9176faa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02cd8417b46d2fccc1515b1a39d47f178115a5dd1fa11795ed7a2cd3fff095be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f92902bbc1d30a02c97f0d734fa6513a24fa9314d883e5baca8824605c86be5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6a9db332f8e20beafaeca252f3fd58566063d163fb3bd3e9c34faa62ca9276a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c826fb0cf71111374c8ceca2caaeda324a314fbcabf446feef9735e52be41174`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `316939e00d27988afbfe983fdc622569b62ace050c094a40c3473d2f88f7bba9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7812415a677774c12d7c0e0e59ab7916b8b48786b5bf4aaa8b6382c26a1bd4ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd042a6bfbc5d25a7b47c833f84fa3cfd0ff292e93f26cc060da718582ce013f`.

Replaces the encoded position and preserves the other metadata fields. I checked the pinned field projections and per-field mutations. Typecheck uses the low two bits. Walked occupies bit two, and valid setters preserve other packed bits. The native fixture also checks a nonnil empty slice for Init and nil type and symbol pointers.

Pinned Go 1.27.0 and compiled Lean agree on 4,608 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Two independent literal fixtures exercise both directions of walked updates, valid typecheck writes with neighboring bits preserved, distinct source positions, and 16-bit escape values with nonzero high bytes. The reviewer checks reject a changed result for each declaration. The native scope uses isolated nonnil records and valid typecheck states. Compiler transformations and invalid setter arguments are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/ir/mininode/review
```

Evidence SHA-256: `Evidence SHA-256: `2bdcd047d7f32fb8cf4dec6ade57cee500201793d184bd9b9eb91ea11ad505ce``

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
