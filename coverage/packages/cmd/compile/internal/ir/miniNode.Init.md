# Independent review of `cmd/compile/internal/ir.miniNode.Init`

**Verdict: FAITHFUL**

Evidence SHA-256: `59a4f714b43e05d49993f2e92fec7453010fb557bf3ddc42bbaebb7564afc4c6`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `a506119f48ebbfd8e894ddb8075855dbde6f23530ef5b797e75bfbb5246a0c0a`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `6cfb984258616db181486732f0944370f238d3d92eafffb252a8b64c566b9f8b`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `2f0f41a66e9e8d374f408b99f4a35da308ab198c098d1d840b44c06b417451f3`.

The source returns an empty Nodes value. Lean models its empty contents, and the Go overlay also checks the nonnil zero-capacity slice.

The replay passed 4,608 fixed and 60,000 sampled rows on darwin/arm64 with seeds 17, 2718 and 65537. Both literal controls passed. The registered runner checks that the wrong result for each declaration was rejected.

Previous fingerprint `fcf23cc732d5a2b721bfc3db4f846e73433fd5a62a5dc7f53e09a54b6d5af48c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3250a214e6bd9dd60ede8ca288a69a17fedddce0264c1a3cad2c457dad102343`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7aa06c14fd7f15295637dbd57726c76dd14a7e0bae7cb910e0ff4ba14d8b4d3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `848a433161a947044181b0d05718fb7530ef37c9d03566d4e218ff070bb9ef61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61dc0834e9e5741b130e994ea86ff90b7a74f00425513fc1ca804f340d704b0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3c3a65a797f82d777e00de5d4a85998119c8cf753f849706283d6be90a6fda3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `caace5f70743665f9602b557f2404aa82de884fcd99211dff642757b64bb2b03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f35e0afda92e68ec687de175966b8acc49ab03c858ecac75aa3d4d030bfef94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4aa4c790e4abe993bb8b12a53831662447224bae0eb151d58d523c946f83bf07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7431803afb811f362c694aef68df6f129b3df41b184c1e6a9566e8afdd3fc13f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54e37620dc6dbfda819a299a34af4e2e1f8ed851821ec4aed5bb5f4ab6deac85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aadc90a011e339f70c068e6a95a81e27af6df2f00f646c3daec72a9b6081aa34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66eda92b515214227ed90b7288bdf5153e0b78f79cb5262f4889544f4cd0b07d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0e7cb03176a3effaf195f2370fccf83fe5f37a13a58a65979b2389813fbab5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7240f758cfeeaf6d37b9c4574b2a034af4040b08bab488b01ad9522e0994514b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `106db6158edf3ec50da98d523c2071075ca5c899e83bd4157e33c53d17caaef6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae9199c6cbaf87687a35c028d1398d076d6790767f9391251ed9b81429f659cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d26b6789090320df98172d5149f51074c699c01f5c7bfdfcd7857fe6885d5c3b`.

Returns an empty initialization list. I checked the pinned field projections and per-field mutations. Typecheck uses the low two bits. Walked occupies bit two, and valid setters preserve other packed bits. The native fixture also checks a nonnil empty slice for Init and nil type and symbol pointers.

Pinned Go 1.27.0 and compiled Lean agree on 4,608 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Two independent literal fixtures exercise both directions of walked updates, valid typecheck writes with neighboring bits preserved, distinct source positions, and 16-bit escape values with nonzero high bytes. The reviewer checks reject a changed result for each declaration. The native scope uses isolated nonnil records and valid typecheck states. Compiler transformations and invalid setter arguments are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/ir/mininode/review
```

Evidence SHA-256: `Evidence SHA-256: `44f543884e98ba4760233b78a8734c24b33a4ed28f56d9eed4c3c52f5a38b107``

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
