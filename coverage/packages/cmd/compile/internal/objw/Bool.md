# Independent review of `cmd/compile/internal/objw.Bool`

**Verdict: FAITHFUL**

Evidence SHA-256: `32ad435e2e2aa15b26b89edd20282c018ecf0ee001bad1f8bd86bb00772d8240`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `b849c8634247fd4f62199c8ecabf6df96a78bde73d3372d36732525d51b69001`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `18b998a560d6b8bb8fa46caf299d336c8ae900be0ed6c325e344974d5b67e83e`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `58c942d5fc168828ac17bce412401fbde88df9668dbfad23017ce0841390ded6`.

The pinned wrapper maps false to zero and true to one before writing width one. Lean’s false case and the two distinct Go control inputs exercise the resulting byte.

The current replay passed 1,200 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 2 fixed reviewer fixtures passed against Go and Lean. Inverting the boolean byte changed both controls.

Previous fingerprint `6a0c386a659f3fc40cc0dc61a926fef02549d9ce538ac5ce14da896dbcafa736`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10fbd4a0b076ab3339bd05b9ac30ff6280855ddb0ac75d08f1013bbd8139199b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c6eac08c1dae241b505e4b56a537f7a78d3da0a5af70aafd5d7237c11c9c78c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d9aa771798c2a38705fe842065b024f2a32d7eadc02aa217a60829d4f632dfb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `affec49b4c53e05f2018b5ea57abc7b57ad9b4ab1c957de98c34d036f7b32c2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b8c1410703007ed91733953a54d049dda1a6b2e0dd9613f1664c4dc0ee22e5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `287f5928ddb2bbd546498a3ddafd7edb4a755e1669070fb2284bba71196b97fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0dddb6c2aeb93b991ef9dd7696d8284cadbfd9015c77f1447428f3f03e531a2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13d84b6e9713fddfb64b2f8a313ae697946928af1252ca5907cdca9abeed032f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ee29ac008a0036d0c5c0bd364cb395535d16d248f8c2367e265139f7340be02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd4acd9110c59bf35d96e0d8cd069e23df2a400b76a2edbb44e0c54696d0c1ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb6df5dbff41d5d7a975206caad3daee4e206a30e01b0709e3e54518948092d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d788eb7a9ba1749545febce3361ff75f5fdaab5fc802be05360e7af43b320c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e83aebb4e521ce64123605d8cda07562699694dfcf1ae72de330196d8ec58dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e8b8b68d807632dd1e487ece3e1c9fed8d630875ab468fb08b77d3eb802dc97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acff74fb63a03f42ca7e9ea486cecb735352f217e0caef962465de38ed31d73c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `525f220a28d8eb0890de11da55272b017f4258271685485996aad4bcf7644b8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4839918b587c7e01c1bff5b1c138e4e514fa4b5a6763ef786f05f228e660cfa0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab4271117fc855bced08a7f042c5d228649301ebe11f9a194a39e439d2202e92`.

Writes one byte equal to zero or one and updates the ordinary data symbol. I traced each wrapper through the ordinary integer or byte write path. The pinned writes advance by the encoded width, preserve bytes outside the write, zero any new gap and promote BSS kinds to data. Integer byte order comes from the configured target, while Uvarint emits low base-128 groups first independent of target byte order.

Pinned Go 1.27.0 and compiled Lean agree on 1,200 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Two independent literal fixtures exercise opposite endianness, both pointer widths, gaps, suffix preservation, existing logical size, BSS promotion and the varint continuation byte. The reviewer checks reject a changed result for each declaration. The claim covers ordinary bounded, validly aligned in-memory data with the listed symbol kinds. Relocations, executable objects and allocator identity are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/objw/data-writers/review
```

Evidence SHA-256: `Evidence SHA-256: `d3a23bec6b3a0196d09522baad009990a528a793f1561ee9a153f7c97c8141b0``

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
