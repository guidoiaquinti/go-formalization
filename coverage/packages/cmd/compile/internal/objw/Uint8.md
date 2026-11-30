# Independent review of `cmd/compile/internal/objw.Uint8`

**Verdict: FAITHFUL**

Evidence SHA-256: `fc075b9b22e90ac2d4a8ab7ea5308c548eb5c19c1a9e6dc09e6803c81d545c41`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `df3058f2efd2876d944ab0cc2ab3920856d147036dabef9af9166ad2e770d59b`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `c0e50ff02567cb747c67c7ed9ccbb59774c947a617491eab69d8c0c4ebe70596`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `1738fb98b0438efda1f1bb16b955eedccda58c874526862c40512c9a9bbdac74`.

The wrapper widens a single byte and calls the writer at width one. The model preserves the low byte and the shared write rule updates size, zero-fills any gap and leaves the unmodified bytes in place.

The current replay passed 1,200 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 2 fixed reviewer fixtures passed against Go and Lean. Failing to advance the return offset changed both controls.

Previous fingerprint `f28b0ae7d2a05981cc651048755760248472071285531402958fbe57ca5b30f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb045292a014b05a64a4ffbac611740dc051d27cf6402575b5cf52635f994720`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bd9ed3c475536ed4cf664e45b38a18e851039c10dda827bf2f013cdc7572e63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82e73d934d82cdcb66f499dfa832fd526baafa63476bd2a5350bead3c4257289`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d375ca39808c5f8cee04c41d933fb01328ee0ff7267b2d40b7cc021613d8df9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bd3a0b9fff18c61e0b63c6afa2190eced2ab82a42e18e67780c66314c33d54f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03ec2ddb283fea3f0a67c84464e005aeda5f06e05d2d704fc30283edf7339ffc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67b13b585ba915eb20b8d5ade10c74fa4d1550b1445c9fe4dfa528b100dbc85d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2df88a8623114b06a12f9be82fb95bef998b2bc411274c7d19359642863d1ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c381861fcb72b5f206aa858fdbef87facf427d053d752b125e75f145b0eb41bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4dcf302df168dfecfde2f4347b0fa97a9a8cd5837a9bfabd51214cf4d0fed21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `483ae994b14d8feabcb8cee75b1d82d8b5ebe45c6841f04425a562bea50083f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27c403d9526e8c49027eef180175c7146265083a5ccc9a95c078f09529b71283`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7f5f4f8f43833012e05f9ab9fa0819470d5c139882dcc40128d1867f19cb018`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3a89782823afc8af640970628bbab8f67313ff8948e6dd7d24cf282342c0786`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a587d197ae2223a0b2483debcaa62079667cdc66f302361f96e3c447251d88b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87d3858aee623239752488b0c10037e726157b3835e1bb33b3f343b153ef2c94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4fbf14c99d0207a7ee8f55e26facd6bf8c6ee7a6561ba2b464a6476f9ebc928`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5605a3e1903c57db808e64ca5ab4892b96fe4cc8cfdf2fc501bbd88c6bfba89c`.

Writes a single unsigned byte, extending logical storage with zero-filled gaps and returning the next offset. I traced each wrapper through the ordinary integer or byte write path. The pinned writes advance by the encoded width, preserve bytes outside the write, zero any new gap and promote BSS kinds to data. Integer byte order comes from the configured target, while Uvarint emits low base-128 groups first independent of target byte order.

Pinned Go 1.27.0 and compiled Lean agree on 1,200 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Two independent literal fixtures exercise opposite endianness, both pointer widths, gaps, suffix preservation, existing logical size, BSS promotion and the varint continuation byte. The reviewer checks reject a changed result for each declaration. The claim covers ordinary bounded, validly aligned in-memory data with the listed symbol kinds. Relocations, executable objects and allocator identity are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/objw/data-writers/review
```

Evidence SHA-256: `Evidence SHA-256: `f0da910cac2f2d5ad4fb07aabf7b6e0ad78dde5324595ff001ce6afd480a1f66``

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
