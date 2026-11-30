# Independent review of `cmd/compile/internal/objw.UintN`

**Verdict: FAITHFUL**

Evidence SHA-256: `8128728a0d16dd3f7f8be6d5c91902f55c2c98896f296434055c2ca23580bb02`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `602db9e367402a186844773546175c1fd579e363461ae73937d5cc93f19be0f5`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `fe78fff6eed3a5e67038242d16222a4ebef21c7f3d4fadec801ac12e7279f7eb`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `03668522b73b210ac3a44d3403e37d4fe055ed4689b27e331f031fc3ea2bcefa`.

For valid alignment and widths one, two, four and eight, Go delegates to WriteInt and returns offset plus width. The model computes the same low bytes and preserves state outside that write. Misalignment diagnostics are outside scope.

The current replay passed 1,200 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 2 fixed reviewer fixtures passed against Go and Lean. Reversing the configured-width layout changed both controls.

Previous fingerprint `f1a8b447bd1140d0d3565209b9f75aabbb8991c44f15b2f4aa191e73a8739635`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `314d116e6681c7bb38b3210bf9849769b231da544bd1eb35031a84a52696ae3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb21eacc2e8847ba830c0085262590ef2208b236fbb90e86f66030b25edde624`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `591489563293a0b2ecb6388bd45ca84e7da2962a263e94a64f24834abcbcc5fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `251912f5aed508f538ab784db4d0d8f34d67f1c77071433383778255d549c253`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b23f33dae8371fd09497953c77e2838f2252f6e0a4e61d0df4e08a3c6e270ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd94953f81ef0380c18026da9bd090092118318ea441939d760dd271def49bfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3aa11c5221bdb2eb04b0e0a6ebff73e17a55033a4e4f35238f85eab56bfb5d0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fc61f470e586a1f39f2f53f1607ad898e92c5d23d4fef5d37d39dc1957d0731`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26beaffceb8f7a529cc4aff329c0c73b67fb3bca0af247198ae2e196682acb64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0499a23bcf0134b32df5f6c2304d9133825b5b8ece8865a4b8d408563563488`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c050c7178dd45bffb7dee7e1400f40f60e90787b79a74b19a80061e54515d371`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00a052619935031ac05f825f276ebc5f55da6f0996ac5b25b697e15a8dd494bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45b34a2375127b09434b9d22e5403d45f366c63487e8cb6aa6db251c4d66863b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed2b6310768469be61603aa54c1daee0ce9743c97caaaa5418cb93c3e0295d83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf6c4444e6e2ecb6dda83dd6b2d5a752c2c71c1d82d4304977252a2b247e8d42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f211ae2462f96644adb29e045c599b235a7a3d662d1fd7022699d23a7a35a607`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bc9ba519ea811e56a3dc39c3caf13a907e959076671b37feedbe49ccc3cfd61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfe24195f548bf26bc3ef3bb2274eeeab1b4219f59ce59ef1317a7373178bf2d`.

Writes the low bytes at a supported width of one, two, four or eight with target byte order. I traced each wrapper through the ordinary integer or byte write path. The pinned writes advance by the encoded width, preserve bytes outside the write, zero any new gap and promote BSS kinds to data. Integer byte order comes from the configured target, while Uvarint emits low base-128 groups first independent of target byte order.

Pinned Go 1.27.0 and compiled Lean agree on 1,200 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Two independent literal fixtures exercise opposite endianness, both pointer widths, gaps, suffix preservation, existing logical size, BSS promotion and the varint continuation byte. The reviewer checks reject a changed result for each declaration. The claim covers ordinary bounded, validly aligned in-memory data with the listed symbol kinds. Relocations, executable objects and allocator identity are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/objw/data-writers/review
```

Evidence SHA-256: `Evidence SHA-256: `ad595b21b002bea5e3180aa231684cc8f01453ba64900d471c0cc8e0a613ef68``

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
