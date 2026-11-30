# Independent review of `cmd/compile/internal/objw.Uintptr`

**Verdict: FAITHFUL**

Evidence SHA-256: `f17a355fc71998b8a3b2387dd3e41a03ed99a958307452f462690db328f17316`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `29770beb886635049bee37c9d8171cae918126bc7936704ec0bbb797252b8092`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `baff7df5ce357373606dda34b83d9b801f763833ab6d8b984ede150945e60484`.

I checked the integrated URL parser, ZIP registration and open, and additional reviewer-control changes against this declaration. Its model, Go overlay, and registered review control match the evidence replayed in the preceding review. The pinned Go and Lean comparisons and mutation outcomes recorded there still apply.

Previous fingerprint `85046be603b2e106a06867e2262cf87cf605ebf98dfe0ad242889736008e22dc`.

The wrapper delegates using types.PtrSize. The model selects the low target-width bytes, and the overlay configures both four- and eight-byte widths without assuming the host pointer width.

The current replay passed 1,200 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 2 fixed reviewer fixtures passed against Go and Lean. Reversing the target-width bytes changed both controls.

Previous fingerprint `2592ca6cf9ea4da58c82fae413b8e15a5c4266144d8055f78904fbb52214efa6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fa06885c8cb6ab71b5a23fa09cea40e81e64ca29e3d2df51b25b9385b8bbcfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15885bfdc16ea9bc7de994c582196c2571553e77463ad2097ebd8811e9595fc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `999d441a1e9636c4d842b8327fdeaaca0d8b1882a8ffea5bbb12207e2a0e934f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e50b36806530a05f3a8ab7196c927ee77e1466a825547603ee9b66135878146`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `239e7eb16b4d271786e0ca0200f8a1e66b5d40c0980d94166e80e60848e96f76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5369dbdefd4aa82dead79baaa0f9b3cc373015e7498d4b39ad296dadd065532b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ef7696ffbdb23f40e0e35a2f4a3ca9894bfe368f5f0de04752a4883ef9ae1b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19edd20e3acd7449d6a2c34938379bfcbc7d8ba6378e44d833ab4c1358aff268`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4109a0ef6ca2d12ca440c040e612b555d5359fc418418b2be1cdf290ade1eb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `614d0ce4c7f7f08992c331a3140e5c007ed6e6d9dc65e1dcd84889f4b781ab9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b234fd0eb6d08dd772dc2d0709aed58590bd09dd823c901e65d5bb317e37d82d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `545fb2ff2230b003ce19d0512af1310b10c15e0028fc43e2abe721d8f4a7dd6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7797655de0590a13833cc401fd6f26bc237c23fc4b4efe6bf48ab61203eac3b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b777f0753783554bc60768b215b753e3added55bb256e94e45e256fd11c1aba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e42844bf496ccb1b9a9fbfad0e418ae2df0271ffa10efba5e4d95ba11eee465c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d9208bcad496a011e2a1cf61bfe5a2997ab560f914aa0edb02a7d12779f7ec3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1aa8c83bacedfdacf6ba08f5b52f25e198f42efd596f0a07c11e40fff880e155`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e360737e06f3cf0a9ac66db84afabf19c989efa5850bae8fb43e82f4529f3ae`.

Writes the low target pointer-width bytes in target endian order and returns the next offset. I traced each wrapper through the ordinary integer or byte write path. The pinned writes advance by the encoded width, preserve bytes outside the write, zero any new gap and promote BSS kinds to data. Integer byte order comes from the configured target, while Uvarint emits low base-128 groups first independent of target byte order.

Pinned Go 1.27.0 and compiled Lean agree on 1,200 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Two independent literal fixtures exercise opposite endianness, both pointer widths, gaps, suffix preservation, existing logical size, BSS promotion and the varint continuation byte. The reviewer checks reject a changed result for each declaration. The claim covers ordinary bounded, validly aligned in-memory data with the listed symbol kinds. Relocations, executable objects and allocator identity are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/objw/data-writers/review
```

Evidence SHA-256: `Evidence SHA-256: `9301fefd37f537550c208f9a2ee66323f5766432bb568344216730b16c6eb9ca``

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
