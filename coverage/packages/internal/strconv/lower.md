# Independent review of `internal/strconv.lower`

**Verdict: FAITHFUL**

## Pinned replay

The registered comparison and independent control passed on the current tree with Go 1.27.0 darwin/arm64. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Strconv/IntegerBits.lean) · [Comparison](../../../../difftest/internal/strconv/integer-bits/check.go)

Evidence SHA-256: `09901663e47a240714be71eecadca5facb9130b5cadba4ce0cd1a6a52de64709`

## Independent review, 2026-11-28

All 256 byte inputs were checked. The fixed-bit theorem and altered byte cases distinguish the unconditional OR operation from alphabet-only folding. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `68caf5ccb6ea62500821d7e0e25c4b59b9727ed5312cebd4b71ac20c7e14afe9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d53a050d71c8fd00f4d76652267beb44cf77902efdcc695fb820e56fc8f067c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `995352ac6a661d79d6323b3533700c482720df2f7c67f1d811b1b41534e6886b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8596e1be5a2210bffcfd8c17a8798b2ba152f517c3e2c8e33bf96e9488776cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fbf311b7f63aee2f465c576e5f5c614430590e8e305a3f1a06cee0a7eeb378f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fbed8c15e575ddc963bcd418f1fa06181e5764b776f91419593013b3f36b98c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d01e259b0eb93e1b1b3e69799dde920d05b47f1d6e08a2cb055f547539801c89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6c9eb6c1b15c1df8b5654c806df41bec04f82ac3c3d62c99accef6b9714ec5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f01710a568933afc0631930cc13a71fff1f77bc1a8b5042d339405efbdf2ff10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8032584b1f41aaf62e01865d9d5130281396a4bc02c7c84be75cf8c5ff40084`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e94bebbdb0579596465d83c3216201ccdec226aa4be5eb9c1d155b4ef98998d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8010b4e492e9dd27442d0d6ef3705ee495f3513996935338218fefa6c67ff68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `564456b44a0a5ce8dca756d3e4424a9e363dac120708bac132f64bc4e1eab67d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30c73615c7f58427283294341aa9fc88f4410af329a45490ff7d47107efaf949`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06b3d0929c5c69418fedcbdc9e8f659e4a6bf2abaaa49a6c75224511cc541218`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07e7c9a83e6c66b9651be079709f5f122f61e7826e89e3c1da4ebf8ad69a0508`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `830cca5594f31ca40f78d73647584826b36d267d28097cebcdb493581926cc31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c451547330f4102f34ea70a73e1150c961012747cc6dbadf0b9e2854598d2062`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfd6cd07802e5f6f3addcab8804faa1a3547d5875edc8031c2d69d1f8ce4a8b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4dd9d466dac6851fece26ae74e4bc4a6e1a08c5730cbd49cf066828a966b728`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4ac2819d28f6500408bc1ad4848607d9f09eede6f00bbf36cca2b9bcc6fbaf4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c814b512d8cadf18dd3473be9fcc6ca4b8c0aead61da6622234300b5cdd7ea1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4d5a922820aeb3a812e81a24d167b6e72aa39dc834c5970526e001562338746`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d806267a601f1135034ae9960feacad6a93694b1832597678183a4e3603b0af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89385c66d6655ce2cc5ebafa87c437721f65a8902f37f388b21ad8b3d4a9bc40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d0006e6d1e96a8eb0a8815a604cbbd06e2149db6ef91e30a6c344b59a6ad948`.

The helper unconditionally sets bit five and preserves every other bit. It also changes punctuation, NUL, and high bytes where that bit is clear. ASCII letter-only folding and toggling bit five fail the independent observations. All 256 byte values matched pinned native Go and Lean. [Model](../../../../lean/GoLean/Strconv/IntegerBits.lean) · [Comparison](../../../../difftest/internal/strconv/integer-bits/check.go)

The independent command `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/internal/strconv/integer-bits/review` passed 15 Lean observations and ten pinned native observations, rejecting 15 altered results across the group. [Reviewer control](../../../../difftest/internal/strconv/integer-bits/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
