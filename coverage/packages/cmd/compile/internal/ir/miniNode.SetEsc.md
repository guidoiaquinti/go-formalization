# Independent review of `cmd/compile/internal/ir.miniNode.SetEsc`

**Verdict: FAITHFUL**

Evidence SHA-256: `c4984b99a75866c931ea525d50badfd06d6ddec044e22f2936a815fdd921b326`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `fdee8ab9a40195e4843fcf0103f7fb2b6054496ca6fa1e626e7182faf005790c`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `52cc43a296b9093812aeee98b097a3fe915f47999db2d9ffaebbf6ef734ea7db`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `8e8ea572b867d3330354784617633b10a7457cb416fac998d2a9801f2dc3c585`.

The source assigns the uint16 field directly. Lean proves the escape metadata round trip, and the Go fixture checks unrelated fields remain unchanged.

The replay passed 4,608 fixed and 60,000 sampled rows on darwin/arm64 with seeds 17, 2718 and 65537. Both literal controls passed. The registered runner checks that the wrong result for each declaration was rejected.

Previous fingerprint `1c016d1f62dabebe25179a7663cf8da080482c933f7e2bc9afef4b62fbe81da2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d6acf61193233937d80823055b41eb07557e02bbec8996e5ccd0c6af2566162`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d272919c5fa8258ab784904d17424464d4e8bfa3b59be48efd1cf0074779c229`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f78cb7b34d46c04b1af19f1db41a5ca35697809b27f6d67fb7bab565c106d75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2601451bb4c10a019dae828e2be9183a22d09f0291cf743288ea6ca3deb9e603`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b999500159a1e64b160a12ad8f81160a5f674b8522403a0d04c8aa5f40d6402`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34ed9ca0f1263508d4ee4dd787500f3913d3953daf423462cf2394717333b3dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54c8443d0d0cd6985ce5139db11d3c579008bfd03de4991989b363fa9923d26d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89a58beb7a6a1d325a19899444111abc256ea65341bddd10dc7c8eae0bce0fad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b3b913cc28bdde35254f5a724f1c3549f34b39067c556d6cf744befc5c1bf62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fd3e38929bee74daa38a5deb57c90e21784087187a6b8c23de5de887bb1527f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c2fe0db12be6af928ce884d5c7b7a55bd5da3274dfee484d79b42856e3ef3ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e2f1b9449885ec6b2ab9283c46157f8c9646096335c172b08a43de2c61fbb9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d567945737e78eb812705429759595510ba15d91005cda655cc81c79d60e2bae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60da9b5bce431f45b4058770742b9000f69771acc5b7a4ceb3b6eab83998618b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9dbe9f6c63da125d0e306b442d9c807c012ea2dc1cdd922be0d5096da46c26c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10d03bed32d06dfecec09cbef8a45bf9c16941b8a4954f4baed95d3173364a5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef98805fbe7d726c1678e1037bcde301edae64a09cdb5afa3ddf5b240a15fd21`.

Replaces the stored 16-bit metadata field and preserves all other fields. I checked the pinned field projections and per-field mutations. Typecheck uses the low two bits. Walked occupies bit two, and valid setters preserve other packed bits. The native fixture also checks a nonnil empty slice for Init and nil type and symbol pointers.

Pinned Go 1.27.0 and compiled Lean agree on 4,608 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Two independent literal fixtures exercise both directions of walked updates, valid typecheck writes with neighboring bits preserved, distinct source positions, and 16-bit escape values with nonzero high bytes. The reviewer checks reject a changed result for each declaration. The native scope uses isolated nonnil records and valid typecheck states. Compiler transformations and invalid setter arguments are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/ir/mininode/review
```

Evidence SHA-256: `Evidence SHA-256: `8871516c2a8b233055001233b23ca6f5ba265b2a67433db3817b50578334b438``

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
