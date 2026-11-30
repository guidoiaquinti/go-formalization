# Independent review of `cmd/compile/internal/ir.miniNode.Pos`

**Verdict: FAITHFUL**

Evidence SHA-256: `293ebdd42b0748592590b1ce3340d5a47c307be8c6904e76dc8105b71c42386e`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `fa3bfb9f688b619e2a49bf6ff59a328f5a4e22fff7eca7fa11cd54f0d2dc6d31`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `7d0b278ec879997352958c3860808cce3de3d33928b5dd7da5c2c510d75db003`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `d5b02a40ce202a3afc047415791b6343ca7b0349459388b3e543d8cd96b436e9`.

The accessor returns the stored position. Lean models position identity and the native fixture distinguishes distinct src.XPos values.

The replay passed 4,608 fixed and 60,000 sampled rows on darwin/arm64 with seeds 17, 2718 and 65537. Both literal controls passed. The registered runner checks that the wrong result for each declaration was rejected.

Previous fingerprint `7776c94a0a06fc18baf4f71c4b026170fb26f05c7706ef09bb30f227714b27cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d80039e93ea91f8be067355fadf59ec4c874d3b8574b0f8272f6d0a7f60b672`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a711b0a77ead5cd1a8fbb78a7a3865df801be610de5cf94240f37f4c19e02e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15f39e2c6bc8372b67e318c4a0df6cfa402deb668744619e3a994904eeb72460`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9b9f931a57a4b8e6763f117763588e763c9a21bb744fb258635a6a03028c6f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `043fb0a82f886cc219947b42c9d9fdbfd3006483436d5e6c85b9365fc42e6921`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb918174ae636e8acc46bf5a37246e09da5239a09a51e2765392ac9be7683f90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5a7594e651b681353311a919ffe174c2ac88d0e550829a11e00be1554a3e588`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76af883fd90aa7114b6c073d0864a17dc1e24d33b6a5f0dbc7059c0a96dae12a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aae057c9826e8ba254db14b33788838ea2e7b682df007850e36f6212e1bfd8a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88bc5ccb1b6b109e550c82db986902bbae6a6dd5b4d62cb26acdef63f476b625`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e80c11faa3790863a20dc32a2ae164a1ec41a703c2f00b335dd30c46dfb18e5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2d314917712b03a0d0d07309501dc0986d97a601fa72528790d1458199aa3c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67a9c500d4b4ce7e5adb1ae5de6c2b79ffe49bccab62fd9632fb28d80b5c5422`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2e864b3c7f78ed8758c92ebd5c1299c1fdc7e55eacd91b04c7972512823101a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1fe3f798167c49b291f0cbb6c47ee1ef84b25df498e265fffb80ff7960b49b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4915cb77b57e83bb725a22b92f188652b8c011ec1639849c8185dbdbb3dae339`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ce309f2333086b58b54053732292aae5f7548b02f3404001d3a7af5a6695689`.

Returns the original source position identity. I checked the pinned field projections and per-field mutations. Typecheck uses the low two bits. Walked occupies bit two, and valid setters preserve other packed bits. The native fixture also checks a nonnil empty slice for Init and nil type and symbol pointers.

Pinned Go 1.27.0 and compiled Lean agree on 4,608 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Two independent literal fixtures exercise both directions of walked updates, valid typecheck writes with neighboring bits preserved, distinct source positions, and 16-bit escape values with nonzero high bytes. The reviewer checks reject a changed result for each declaration. The native scope uses isolated nonnil records and valid typecheck states. Compiler transformations and invalid setter arguments are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/ir/mininode/review
```

Evidence SHA-256: `Evidence SHA-256: `202d6dad6aeabb5e0df1547ae0198dd98115d93da9ed17c0aff3e51a32fbea70``

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
