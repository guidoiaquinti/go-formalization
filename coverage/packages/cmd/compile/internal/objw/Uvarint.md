# Independent review of `cmd/compile/internal/objw.Uvarint`

**Verdict: FAITHFUL**

Evidence SHA-256: `53df6d1fe57a2a204a21b927be27cbb82508f8eb592bce34ab3ea8fc76143529`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `a29218a1bca3095ce4450b7d5a758af74d77f57ae37ebaab0d5887116b52e350`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `129d23a2b73f8f75294ab83df3ff7d8fdec1ada69746f05d720dbfe2a4a38859`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `d842cbd4d52ffedef9545accc3b7d18bc8305c91cf47c5b5f2c2007871106edd`.

The pinned wrapper encodes with PutUvarint and writes exactly the encoded length, independent of target byte order. Lean emits low base-128 groups until the highest group, within the ten-byte limit of uint64.

The current replay passed 1,200 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 2 fixed reviewer fixtures passed against Go and Lean. Clearing the first continuation bit changed both controls.

Previous fingerprint `b01febe85c432535fde6899c0d492012a8ba8bb3d511c98985921000a3d4def9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64d80f26c51faf6544e2b7abe3c2eda6f8883b0df6926a40442aac833f4ba1c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0725e32478e9b96ecd0b5531a418daa130c652921a914389d8b920a88c0cfe38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be22577f857ce3084d9662b452f585a7a85f45637d97128f0592b7efccea74e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46fdb1ae4d33dee7ac710801293f7f02a8b9cd8b1b7979c9b274cd326666b3a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99e986af47fb7495324c8cc3a1042b794c54c0c08b76c26401ffabe6ec15c45d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3a5d75eae6b4bccd9724884ae3d61ec993a6f26f4a8f5cf81fa1648e04cd06c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7addb1238e4fef38b5f86fcc084325fc974e3e2ea77b8ffdbfe3b18750e05bf4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c744e8f2934284e2bfbb3afcef9956ae2351bd4bb51901ff5359cc61c6c72ff5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40f6895d0a90f19ac38e926f4346bc77df8071df1d6531d8bd7348679dfeac6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `905488987bb3c6b3915034ef876e18400f25058698c008d28bef65aaff5d51f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4631c2eaadfe7c6b2779abe1c2d90fe1b26aca74755bbae99bc3e00bcdda9efd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c99515190cc15719ca138215a3adc42fa4d58a852e414c1f8121bc9c0697a4bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3cb4bf0b8e448ee85f61f5708330d0ecd699a0f2987aa22f31f9ea46446edd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48538c3af1cb26900b9cddae99c06ca7a4cd6e68f447271c0ce68e840a35f538`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `017c1ce388fd822a96651d46a2e5f9f4c7bbd8f0fb3c0481220d8a1e5cc25e47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `995e5235b30dcbb9b3938ecb121fec0611f255d8b10c1e197e8c6a187a576cb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62c73de5089df1b3d01ec205bf44de8a1e7a08bf91c0a808cf7b719baeaf9a01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da1bef2783b05b826463b29ce427bb7b70797f906e86dfc0186bd87bc0c6f80e`.

Writes the complete unsigned base-128 byte sequence independently of target endian order and returns the next offset. I traced each wrapper through the ordinary integer or byte write path. The pinned writes advance by the encoded width, preserve bytes outside the write, zero any new gap and promote BSS kinds to data. Integer byte order comes from the configured target, while Uvarint emits low base-128 groups first independent of target byte order.

Pinned Go 1.27.0 and compiled Lean agree on 1,200 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Two independent literal fixtures exercise opposite endianness, both pointer widths, gaps, suffix preservation, existing logical size, BSS promotion and the varint continuation byte. The reviewer checks reject a changed result for each declaration. The claim covers ordinary bounded, validly aligned in-memory data with the listed symbol kinds. Relocations, executable objects and allocator identity are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/objw/data-writers/review
```

Evidence SHA-256: `Evidence SHA-256: `f3e2e007fe374a8cc9ce1c539a097d1f60b2f26afb21f1c0e533c27b883a7d9f``

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
