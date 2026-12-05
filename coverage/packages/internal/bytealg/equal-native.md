# Independent review of `internal/bytealg.Equal`

**Verdict: FAITHFUL**

## Pinned replay

The full `internal/bytealg` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Internal/Bytealg/Compare.lean) · [Comparison](../../../../difftest/internal/bytealg/compare/check.go)

Evidence SHA-256: `1947258a8a7270626d876c764afaffe3005452db6675d45b1822ad7643b85107`

## Independent review, 2026-11-28

Go compares bytes through equality of two converted strings, treating nil and empty as equal. Lean proves complete length and element equality, and the overlay checks all comparison entries on 67,940 boundary pairs and 60,000 samples. Equality based solely on length fails three of ten controls.

The registered differential and strengthened reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The preceding digest was `217c53531bd3028f68f8d95df9b33a0d0315c798d406fdca5caa7848ffb42ccb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b16abfd78da449ecc9bd849d615b45f9e397db9f6ef2c8a18ae722c32908ca47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61875e4fb9080cf7b85e4e38be884fde3a2d1baa43130ea99cfe8fca60b83fb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a00cbb11906be06fd624d68cafb2d6aadd7ee1bc9c381eac1af663dcc754c1ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c37cdabe1a3a3c25769aafed262aca4bd9481be9aeb38eec14083caead0c1da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc8a3042bcc76c0d6fd68c63ab72414190f0521fcb1bb225ab0c686c0e4c33e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c837b5a89933a976d38b96c0994bb071a97077f36c21eccfd6b38276db44d8ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4228de1403c9519bdae390f1c2be175f25726331f5240160691debd00284bfde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b84b05cfc4006c6f90106d6750eba431f35b90fd75d324649aec6c8ea73c4b9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c4fd0aeb16877b36d901554052ba3b098f187610282cd30ace5c42e84e2d09b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c85d7659885718e4c3df2dabbef5de8f56dbf7afbb10dac7597fbf1cdccaa22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3e5506baa4f194f46cd981ec79c290eb9fbffd8af105599bf3162397564681d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a34cface9520bf67b218dd61f5b9ff0216719985e4907504e442505f7744575a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4e8d3866749594afb509fff17b555b3140c40a0ea267341d72da0ad1cda16f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6ec81e7edf7fd87841d3247eef5a361c85dbb4f9d07c5197451b42ace7de8e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7da9592b702637d6cd34f9d848d9c0137760627a77cc38e757ff0a238d5137cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7bf3583becd50443267e974941a11f86c7d75d358372d243f91f8fcc7958db8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6791d2b8cbc0edfebf87b01e7e6af58ed174ad2d1375c7bad847a2fb313678be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e10570b50ef412f61463e2984a00c6b8464e1a2879b16814638ffc8d553f4146`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfc961c7430a4ed76a5a2a3e377f1d381d32611b2dcd533750b2708011f62cea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b234e8ef05b06361b7cfb098974cc82686486f1c2232e2492a18e7cbb1bcf6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e70a97eb2a579e9b207d4bd68f9b70c280206a742bec2b342cfd34c712f40e78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `337b82e0e7472b73da3d7162aa1f02c29c6d1ad701fbd0a1129d3ffd4e8d3aaf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `310244778fc8f8cdcc3419cf5509b9acdf78e1d3d8993f776118a2f9dd931b9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbfccfc05c9380150df8866cf9e853eb9efa4d1732038fa1e34172d327c159e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2094356f0559891f46d833ae52c73357dd5afa7d6e6be0eb96f46c1d03e4ef1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7463944b35b0759594a481f2b648d2d9009af50d9752658290bbba0aa30e3c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6b68133c3b98eecf08dd169e2e27ed1881afbef8b47dc40afd4faa7a64728700`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ac54a8c89419598f6635ae0264802cbcea612a04728b82464e4e72c72268bb0`.

Reviewed 85d325f against Go 1.27.0. The pinned Go function compares string conversions of the slices, which tests byte sequences and length. Nil and allocated empty slices therefore compare equal.

The reviewer control checks ten fixed inputs through all four native entry points and Lean. It covers nil versus nonnil empty, high-byte ordering, embedded NUL, partial UTF-8, strict prefixes, first mismatch before a differing length, alias fast paths, and offsets around multiword boundaries. Signed-byte ordering reverses the 7F/80 witness. Checking length first reverses the first-mismatch witness. Comparing beyond the supplied view would distinguish equal inputs with differently poisoned backing.

The full independent replay passed 67,940 boundaries and 60,000 seeded samples using 17, 2718 and 65537. The verdict covers exact scalar results on the exercised Darwin arm64 profile. Native memory access order, timing, and unexecuted architectures remain outside scope.

Run the shared reviewer control from the repository root after building the Lean executable.

```sh
GOTOOLCHAIN=go1.27.0 go run difftest/internal/bytealg/compare/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=internal/bytealg`. The verdict applies to the recorded scope.
