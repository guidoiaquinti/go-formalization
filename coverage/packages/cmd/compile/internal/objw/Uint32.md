# Independent review of `cmd/compile/internal/objw.Uint32`

**Verdict: FAITHFUL**

Evidence SHA-256: `122214937af06c91df515e71553ab9bf4dd0780f50ba5384dba27ecc38fee318`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `e90a8ea42f2aeaab9b0873eb38acfb4420e8e5c734d59f3e573ab7c3f889da32`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `212c3e3b0496c1542475b2eb2c0abc59b52ce59f9a6aa3e6d08566479a4e134d`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `f9ae0a2b3c427bc39a3318cea0ee0bfcaeac0b2cb02e1193ee95c866afe03d9f`.

The wrapper widens the 32-bit input and Go stores four bytes in the configured target order. The model’s shared placement also preserves existing size where the write ends below it.

The current replay passed 1,200 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 2 fixed reviewer fixtures passed against Go and Lean. Reversing the four bytes changed both controls.

Previous fingerprint `72f969a80365916dd25d8a6e4aa812499390b83d0faca7ce1697aab517be01ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3959a9fe0f7289958df3ec30b9c1a4f49de2895048ec84ca0cc4d29f66a8065b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f91cc18732d1c43410406f2dd70c33d28717d46737b2bfdebf9d6d48f80503c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86c92ecf34db7c7d0db106f93b835cd49721248f5c33e41804f7be0dc324dfab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea68b061dd8c3ce750bd6c5686a21b3f301e0e805d926b8197fdc680f53fbeaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b0abadc00c1ef5b1a4671e435fc8850e6693072d42cefe6ab59ff12fb9625e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba48f28fc941c22b9499ab8d2d9878b5cc8b9f496e376403ebf44121a4102929`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58a53f5a0b7f9580c9a6523d0876c9d1a3cf1d695d7c5913af7f8ae1b5331249`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be279675aa2a068f5090751e3d4415d1400a21d6e986bda7752ca25e205f3dcf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd0cc616277ea66b98bbda47068e637334dc48095bd8d03f248682969db278fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e64491fa39f08323cc740b18a573b62297d2d20e9e0270607c3aeb38890c0b88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `308a0e0c1dcb0a60cde7c9903054cc08e7e1b41813f7252b65409a458064d5b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee47b24a78a1320f1af82683dafd3e908f4a6f4b777e1792f12df9dcb786b2ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdf3b5ba3b2278ca56c03dde722a5f184080f05518289d37b7062f42df54a9fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9f2f30ff0a8f5828f3f2c6d4a81d7d646e0fa40f60739c0899def36ed128ada`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25c8cff081481f53c6b330282a0d186f1785911a18b1e73b4e766641c546057d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57362070a12f80e736f3ef375093c8c41700f6f96c4157af175e887544c6dfe0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16ac182081944fdfbf09a3c66a87d0c401316e324435a5ab129771901ffc91fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fab422c7620ecedd59207fb13063b88274419bd041cfd5a61d9937008d577f4`.

Writes four unsigned bytes in configured target endian order and updates the ordinary data symbol. I traced each wrapper through the ordinary integer or byte write path. The pinned writes advance by the encoded width, preserve bytes outside the write, zero any new gap and promote BSS kinds to data. Integer byte order comes from the configured target, while Uvarint emits low base-128 groups first independent of target byte order.

Pinned Go 1.27.0 and compiled Lean agree on 1,200 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Two independent literal fixtures exercise opposite endianness, both pointer widths, gaps, suffix preservation, existing logical size, BSS promotion and the varint continuation byte. The reviewer checks reject a changed result for each declaration. The claim covers ordinary bounded, validly aligned in-memory data with the listed symbol kinds. Relocations, executable objects and allocator identity are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/objw/data-writers/review
```

Evidence SHA-256: `Evidence SHA-256: `ee37613316d8644aa7b0561e12050904a954d79b1605701ed3809f89dbb51828``

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
