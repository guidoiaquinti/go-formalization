# Independent review of `time.Time.Format`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/LayoutRender.lean) · [Comparison](../../../difftest/time/layout-render/check.go)

Evidence SHA-256: `12a33f1ff9e5178395d4940172fe2699a6a671635ce856a9ed0380110508c154`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38405909bcfad531d864b40c87f9ba774f483b214620cc1ee6951bf178b70275`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2866806b78b5776f6a0dd81eef02da4271ad8fa90f54eb5870d8ab2f344541dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6598c43333e8852c5eaa468eb624012abc7c0fc238fe7a3e765ffabc0ed0cd0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2adb269c8e9d4bd09bf517ace9b1363cf7932a34455e1a45778b97b36dcf1cc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f5603285152eb8865028cc391d8bdc5d19c593340c7c04d7291904e62bbad2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e329e3cca66a2db32d212043eeacdf80026801a7232ec01f2c847c6107e4b23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7764d49bbcfddfdeee7bd088f8aac18710038b972b03718353fef699628c330`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad72673d759518d36d245576ab305cc93a63bbb63f817b998c2abd2d27f71d6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eebde63b55021c8ddde6db461ecf3e03f136c0807259b92b1a83d2f80242df9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9b9f64b15aba9c51f6aa3656ead1470aabbc910299cd50b98d7736c112dd06a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b8db021fe5714f1e28b770cea5f401365b45fe9b3ffbc26dba3ea6f6156ef32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `575663f31160bd5ecbf2e335bf3de8548b3c6db94d07ec14389f84efa5a5086d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `639080ada8c0a25df6a24ef45686f1acd14060a78a0306f8dee275948dc99e84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a84a51a6c58e47161868298809bded4ee01f24cdfb87e15b0f908c618dab887`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89c16df8ec37eacec06f099fdd65af78411ca8f265411039cefd7a8002e772ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5eae531871c821b61515c5d7cd1d8694d47f36598d858ca98e2344257d9d287`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82de37b090ae4a0d055a0e3432f16e328aeba0a074562d3b1c936368d1bf8442`.

The wrapper returns the bytes from the corresponding append without an initial prefix. The control covers an RFC near-match suffix literal, raw bytes, and a long fractional field whose precision wraps to one digit.

I inspected Go 1.27.0's pinned `src/time/format.go` and replayed `go run ./difftest/time/layout-render` on darwin/arm64. Pinned Go and Lean agreed on 5,160 fixed and 60,000 sampled rows using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/time/layout-render/review` checks ten independently specified observations and rejects six mutants across the batch. The sampled layouts use individual token templates and concatenations of at most seven templates, with independent controls for a long digit run, raw literals, and exact RFC layouts. The control checks native fixed offsets at both endpoints -86401 and 86401 and a negative sub-minute offset. Allocation and arbitrary zone lookup are outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The wrapper formats from an empty visible buffer and returns the exact bytes as a string. Independent controls cover standard and mixed layouts and the literal prefix and suffix. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 5,160 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `2ed67aaf8234b17e6d37d4c6ad5a9fbb924e18b78e5834c30252e14a5f88a6dd`.
