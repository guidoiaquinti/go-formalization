# Independent review of `cmd/compile/internal/ir.miniNode.Esc`

**Verdict: FAITHFUL**

Evidence SHA-256: `753843462eee53faef2e52baa97940622a80cba2579d7cb481f42a79534abeb2`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `631438dcd5a5a160070cfd6f76c2f96270a735c0ebb9b03b6beef741b6041b2d`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `38d92499c83f15a35ca66cd88b2b2ac6f19db899bbf10c64884e7f706e37edfe`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `09e281e8067bc1bbee05fc7e9c2c62fd8f9ca97c12be272b1a1449ed21e13034`.

The source returns the full stored uint16 escaping metadata. Lean projects all bits, and the Go fixture varies both high and low bits.

The replay passed 4,608 fixed and 60,000 sampled rows on darwin/arm64 with seeds 17, 2718 and 65537. Both literal controls passed. The registered runner checks that the wrong result for each declaration was rejected.

Previous fingerprint `f26f8cc0baadaa1d2e50d61961154c2c8e6aecc1b844effa462481a373cff4c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57fc0ed1772c0008cfaf0ad3d9f3ec847fd277e3ba74c7fd8984ecd9a076187d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5766f4953c3f6493790cc2bec970a92333e5b0b3a38fa24fabb328937f0218a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0400f82045ec51aecd6c8f4c489d2df59dd3f72328c8e5fc72d0e41ad6b86b54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e094d3b993987f4387ec537a78715480cc8b242ff9a762c689c4d744a6596fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a118e25fbeaa10a7fd11c734a9b9c9ca34da7d404d5e248e0f9d2eb7800a985f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98b41b599699cb1c6dbd2713f8046c556d7389a8a0316f2b7aee06a61c53fff3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42b63cc6449be32d05e3d14881077b4d0c02a2af22fbaa0733dd8f0a2814d7c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f246c7c240220cd697b64c4e69af5deb0b44101e4575980f69ddb5682b15a46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fef3de194600145f88cef443a4c5185e7ba9eff686c65315b191261926024aab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `937faddd30826b98b8fe1da95902c5e273e4c102056d1d2cd60be141247a0531`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7590e6a066cceb84e8530f03122ed92b5e03644392740ce0df42f81a44512857`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a59cdcda5aaa9a662af1f067e4843e31e867ceb5f56ec6c806b550801e46054`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f91fc513f795dc09040d74d2844a7f472bfcdeafb00f3fb8121cb2b6dca8235`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6e85b2f579171b31e0009a839c846b901ba9a0097fd4795bd4b47cbee133efa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `333eab0df256f4abd0eded81949116aa429716c61ec067725c42cbf73fd1a875`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `457b4addf6f74023140a2a55fb69d4d57955753d44d92e6e2abf4e6f70e0a07a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eaeef6b58fdd3c37f83ae58b1b09be6ab0e5ba7e0d6f203ea10fc58fd8d9d625`.

Returns the stored 16-bit metadata field. I checked the pinned field projections and per-field mutations. Typecheck uses the low two bits. Walked occupies bit two, and valid setters preserve other packed bits. The native fixture also checks a nonnil empty slice for Init and nil type and symbol pointers.

Pinned Go 1.27.0 and compiled Lean agree on 4,608 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Two independent literal fixtures exercise both directions of walked updates, valid typecheck writes with neighboring bits preserved, distinct source positions, and 16-bit escape values with nonzero high bytes. The reviewer checks reject a changed result for each declaration. The native scope uses isolated nonnil records and valid typecheck states. Compiler transformations and invalid setter arguments are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/ir/mininode/review
```

Evidence SHA-256: `Evidence SHA-256: `78fa146d352cac65fb11d5a72c9bbdb85a0f2a99bab757d59035bd31212cfe43``

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
