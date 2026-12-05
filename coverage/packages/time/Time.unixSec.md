# Independent review of `time.Time.unixSec`

**Verdict: FAITHFUL**

The source adds the negative internal-to-Unix offset to signed wall seconds in int64. The model preserves the width and the controls include minimum-ext wraparound and the Unix epoch. The theorem establishes the epoch result.

The review covers raw wall and ext words in the pinned Go 1.27.0 declarations, including strictly synthetic words and fixed native locations. It exercises 18,769 fixed rows, 60,000 sampled rows at seeds 17, 2718 and 65537, and 9 independent literal controls on darwin/arm64. Private methods run through a test-only bridge with nonnil receivers. The scoped Lean axiom audit found only permitted dependencies.

The shared reviewer control distinguishes four mutations. Decoding zero by instant coordinates disagrees on 1 row. Unsigned monotonic comparisons disagree on 1 row. Always comparing wall coordinates for marked pairs disagrees on 2 rows, and choosing ext when either operand is marked disagrees on 2 rows.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/time-compare/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/TimeCompare.lean) · [Comparison](../../../difftest/time/time-compare/check.go)

Evidence SHA-256: `304ffd8970ffbecf5af3b9db908f0259e84a30e7db82d7680a8114483fc6b2bd`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2425b44b8cc965ccd558be9b50eee1b0be7e32048dac3e04e7811f56f1cd6702`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6b3994916155e121544acbb1c96463e48dfed018b81ea341916f91655cff177`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce7352aaf39adff7c30417fe379b978520b78f9631a6075003ae4fcbcab0f04b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63ee09b6065f336b458f1cd990c3dcb687a3b08a0dd1f8a95fea819ff9659e00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d6b84a403de2dfff1843768ad81d4877770d4501c0b461d49fcff84213b50a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d797f7a47ca464d27f0c63ee4b9a640d0cc139a5f9fc632d2a543d3ebb0cd87d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7588bb64a832cc722385f8cb32b1a4760d99f6652904346f11b8a2bbebd35e6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89fd7663c230a0bb1d93d1e996d57d8b7cfcd73c6ab2e447be276d3b80580617`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0951c5ea26f72364a1bedf78e8bc7762c761cf854221acddfd54192c857c74f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6091cc22c814537ac48c300510ef2d1de028e0406534c787b7b66ad0a16a0998`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35889b255c380c2d4fe3b65c562202806c21bdeed003ef1727420bc37d178bf2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76488d96c9fd9c599ea1bc9a2aaed338727f4b4da8399a74d692d5391fdf65f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `569e03dfbd9eba8dbe44995629453c5934bb45418ba78726ee85cb6f7a0e8714`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c29fa7b12865840ed0f9c2f565a1f03bb53596921c7050f1d9055fe0411dc7bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bc5a2e06f5b58c4982617538c060a88a4b4f25583057a5cf5be864196a4508e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbefe76f7d9cab595f48ae13e65a374154551071482c0f4ad4064d2a463020d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ddb5655bda6fc87e42d76839b816275f5b08286cc9f7d4d714fd34b58716f29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7844ce394cf6af3ee0c0039e01871d55dce5969c1bdd7add54f469caf2890c3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88d1a20d71d46e7955ca6d97e11b64cb240f0863f9257021db39fa1af6247e85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `469a3ba7c4ae5e66004a56e40cf7ad1bfd36dd29e9c3b02b5e6669ebc1f36f32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4f66b0630219e45926cbdccb39f5d47f819af3e20703da901344dfd2fbf53b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00e699f5154ba6ed4542d9741404137f3f403bf68db5ad723addb91fcfdb8733`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63a1c7b2af98ea1e78ea2e2dde5df1341f1feda476fd2de871e15ded9e3f73b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07192e657ae292bed3a6f1c77ffb760708f77fbbae4601e91312dfcd2f5a3122`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0200bc237a3838d874829b7d857147d22e12c4d113818c35ca1ac28a1eac710`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The helper adds the epoch delta to decoded wall seconds using native int64 wrap. Literal full-word results distinguish using ext on a packed time. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 18,769 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `fa8974eac9a75606a2a7dd1ce54a9e6a4c122d176c6df3ea54fd1213c25a3d63`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
