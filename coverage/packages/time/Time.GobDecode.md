# Independent review of `time.Time.GobDecode`

**Verdict: FAITHFUL**

Reviewed author commit `b42b924` against pinned Go 1.27.0. The fixtures distinguish empty input, unsupported version before length checks, and both truncated and oversized known-version headers. The native observer checks the receiver is unchanged on failure.

Pinned Go and Lean passed 2,048 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven independent literal fixtures reject ten incorrect observations. The decoder scope uses ordinary valid records and malformed headers. The Local fixture uses a fixed offset, and allocation growth capacity is outside scope.

Run the [reviewer control](../../../difftest/time/binary-format/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/binary-format/review`.
## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/BinaryFormat.lean) · [Comparison](../../../difftest/time/binary-format/check.go)

Evidence SHA-256: `349d4c8d3af59236eb030321ee936cff839a87ab34975350cb996589178273f7`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0b5580fe73f30e6ee084481b0b2d0fb9238f975c62bf2db978e19869d8c9f6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31bc466577be75d2bc46f450819ae32b886ad2b6bdeecf602297875c40c5d355`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4935b51f0ffc58cc922f80f67b45bed2be22b217fffaded45b5edcb033c92ff3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `725bf66c504904bb147012022317c7f052c0f84f4d2990e7d984565160fac50e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01369f48064973b3e14c4aa5c4636a7ff2b4556ee863ac3975650a0e739bdf88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78cc3c1212403d73e7835de3bfc95e97b6c507fc5e08c140688d76cc8433f48d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `092661bd94f9429d198ba44ffe4a9ef9cf74b365927e9973d7c4cf101a58d089`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a9bc1a41b5735d7450bbc9a28bf900300e76ac60b2ba4db296fffa56c86e394`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c9170229d3712efb92770ab90d8b46549d57c120cb5cdf8cd5dc3301a46ef3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98fd374e0e660e365217a805bc8350124aa48528472a3384264166182a7e42db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce14f568d43ac1d2df314dc2b9bf362499cdad899dc2f375c07a3247b13e058c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c54203e87835c551e9bef6c9d2372abbf6e76cc753139026e5edc3b88a30c46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39dd0327a065e6f0cd9e08236e381860d9e36e0b62cfa8c2cec372194b25dc0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4503daaf540a1108da23db242b9b0b428c3d690888a94c1614d867e12e968151`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33e9993ebea6a27c84989dac737a1cdfa262f83ca2098fd5a029fe0a161265e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c24edfa8d14b1373512a3012e2d287ebbdea2f14bce71a6b336ac39f5ae9d698`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad8470e952cdad65c10fd14886af4e50e1853490715745b34cee2d1df830da84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2965ab7b62307ceac0060cc84cb4362c005b300fe053e11e3674b1d6543c00a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38f01f4525075178f649fb2200d9247d0d1d38c67923822b3d3ca337de69fd26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7986d165e894a99f39b29a0c620fe9fb8fbfa56f54535d13d33a168c8b1e80cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfb5aead80a4d148ede7f7805cb20bd7b7162edb0553055540d81f09c4f7dff3`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The wrapper delegates to UnmarshalBinary. The direct controls distinguish preserved receivers on invalid input and native decoded location identity. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,048 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `aebcf2bb4d10c9f395c29e1bcd53ee5ef5df94cb5b18a614aed6178a30e61f89`.
