# Independent review of `cmd/compile/internal/ir.miniNode.SetWalked`

**Verdict: FAITHFUL**

Evidence SHA-256: `c061217b06ccb164c50ab61a73d824aa260749c268a24a49f3ceebcbb31fef5d`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `3b37f51897df0cc6b15059afec8226dde92eb2df4dee5c6e5bc89c816b9c2d17`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `1306f36d036f2109e097c138799b60decc597103957095fc08ce2f31ea3c8f37`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `d27e5f1e3f899fc33fed846c8d0285b5d5c2c3cf3668650c5a8cb1e197c63251`.

Go calls the flag helper with bit two. The model replaces only that bit; the Go overlay compares the complete word and underlying metadata.

The replay passed 4,608 fixed and 60,000 sampled rows on darwin/arm64 with seeds 17, 2718 and 65537. Both literal controls passed. The registered runner checks that the wrong result for each declaration was rejected.

Previous fingerprint `0e32e15c8019a027b75aeb445aa3a704ff4cfd1eb51b0f98326e28f037db37ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0ab5d9ee2a0e9b719bea9df8ae5f09d9df0533b66dc40e4b973f8e8e0eb8dbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19097f3cbe7011e9a8eaa5339b80b7afd4e6a6937bd4b11bc9917db1c11190e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb6d3571489bfbb83f33b7a7d347e4c690487c2fcc04440b71e29b16ca5ab16e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2700f7c35017f906767449f6b6046b7a23a447acb30ed92cc553407f08022b6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fcb49bd679d8395a7ed72dfd4b66c1b14ae98925345824547a6c9dab66eef58c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50df906c1099a8ea071003c238539cb415c098218d07d5ca4779e40fe4e68013`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `356b498a70a80cd666c44d46bd7de7f80840103ddff0fb2ff0f55600b8d3dd4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a667de62bc54e0d59634efc4d17f8a090a377f26f0fb83ad0dc1f0dc5dc597b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e0388aeec9d213b2bc4bc295aeb294b4271d6a972eb17aa92e7d19df2eb38b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4facdd2989f1a97a3ea5511ce2355e72a4cb48dd9a57bd1dc58e1addd331c5e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9706a9d155bc43a90d15f5b9399a4097fb06d3c483cf1a4a777217ac40fb2fd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35e9bbb7a6280b46c5e9096cadcdc880f37d436e988c60b29d835b958e77d78a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77bb20c97a3db49a63250a008775726a72bf48d3afe658fc558e363075722273`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cf311018ad6eb0358ba4c93a60fd5f5fff606d7804536e1a50dd696c6ca9132`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `538cd7111e4d495f6fb64dc301b2b3bbf160d719391704a78a0ad7d661ff848c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a9992b9890b21ae44dd2eb816ec37fd761d4a7cb257afdde65f01f0d8e5051f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49d5e76b503efd396f405588207ea8ef2e08743e477f28f6ee51b9d67c43d672`.

Sets or clears the walked flag and preserves the other bits and fields. I checked the pinned field projections and per-field mutations. Typecheck uses the low two bits. Walked occupies bit two, and valid setters preserve other packed bits. The native fixture also checks a nonnil empty slice for Init and nil type and symbol pointers.

Pinned Go 1.27.0 and compiled Lean agree on 4,608 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Two independent literal fixtures exercise both directions of walked updates, valid typecheck writes with neighboring bits preserved, distinct source positions, and 16-bit escape values with nonzero high bytes. The reviewer checks reject a changed result for each declaration. The native scope uses isolated nonnil records and valid typecheck states. Compiler transformations and invalid setter arguments are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/ir/mininode/review
```

Evidence SHA-256: `Evidence SHA-256: `4b99ab235a1ec5973ccecc5f55a5014890a2fda8d87ff07eab2d6b6e0b8784a7``

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
