# Independent review of `time.Time.Sub`

**Verdict: FAITHFUL**

The source uses monotonic subtraction only when both operands are marked. Otherwise it forms a wrapped wall candidate and checks it by adding it back to the second operand. The native transcript distinguishes exact MinInt64 and MaxInt64 from the adjacent clipped durations by round-trip equality. A synthetic unnormalized wall nanosecond field produces a nonroundtripping result even though a naive linear subtraction is representable.

The author scope follows raw signed and packed Go fields, including synthetic words, and represents locations by opaque tags. Pinned native Go checks location identity where applicable. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 5,184 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Twelve independent literal fixtures and a separate native boundary transcript passed. The controls distinguish unconditional wall subtraction, unchecked arithmetic on the monotonic word, and skipping the wall round trip.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/clock-arithmetic/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ClockArithmetic.lean) · [Comparison](../../../difftest/time/clock-arithmetic/check.go)

Evidence SHA-256: `4a9165c1c89e27c27b2966b29aed9f4eb971bd9860d9798469d789e7b30f1c90`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b0538702313af477d0d2338dddb9e1df4f3ad7b3cc1937aae364ffc8d439afd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b27c42b8f42434a41fde77232558fa1c3fe4bdba276884ca8d8f5c1af251925d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40981f785ce40318bff66181d7049907bb3ca33110473df59f3ad57f286cb153`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a257d09ede3003368b10cd7b512108b1cf932c7f4bac4e6510af9b77de34ce68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f8e7b44b712034c553fe3a908a1dc93704f10e7943e20d1e67542af571ca84a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b555022bc5fda56c34cedb415441cc26169b238e517d93d49dc8f9e376fa1d6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc732810d8325cc864b3e3b7b694936977d0fcb52ea476b56c9505f0cc69c7ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bc01f743c9de2527c72aa1623c38c1a2eb6b765f02fe4c19c4f46fe4d22be3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4534df5861f964f3223f4a8fd5ee2ab226823a0a9c2f18003b3039e37241b082`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9085c1f0dbbc0ee8cbd9b300f502b59a94227d0d9b226c8241fd1999f682d026`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23e0993c11f855c54aaf98e5496e8fe5e6d3b36c520c7feb8a14df4c1623f7f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5dbd0f20f13dc3056e6935af785c0880063cf4da38a394d1c2cedccdee05a483`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0094cb0ec04a35908129ec7a6643ece5f4850a66ebcb121999cf294e01fa3550`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7590f686d25f1c79543d2b014e17d0c6335a915486276dc27dd703a56b8859e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd920f4f75126a3d8adf5b81d29618a18632ec30c66b104c8b4350915669994a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7103c164deb5dae0271623c17b0554c390170741a0cd93f642b92c21ab980e33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc712b2f4000951117fd462be944234dd6f085d3ae1ab22f6432d3117d434e75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `460cb71cbbb504642cfa9a3628ebb667d43fc157c829cc5937836c3a3369b91e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffbc708a26634894e462c602c566b44216ce7e74f9b078499af4eb2d67acf629`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b338897a1c25633fd5a1a9e0f713568370ea15349f454a6c85374c20ac6f08b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f03f5ecfef794db478ca8419ff4afb97e66c8863c883643638674bba8228e2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06e70a5ce0265248324063b15508a43086cfbb4220c2ebe2444f28940b612deb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be22c616cb8db9bbecd5e1f46bbddf21bb232af1c65750e795484e503f52f7f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f3a6123ea6605fa87bd65147a31801d93d8ce0f944de07f4b0e9d91872a53e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14b24156c3b257ac6a011952cbe6a17a865fd5bc46920b16a401aebc2aed1464`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The wall branch validates the wrapped candidate through Add and Equal before saturating. The native traces include both representable and overflowing boundary results and direct comparisons of monotonic readings. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 5,184 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `006b29ea8b3a094924e0abd4c05baea99e8fbf6e079efd2ab224230f7e0880da`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
