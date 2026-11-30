# Independent review of `cmd/compile/internal/logopt.uriIfy`

**Verdict: FAITHFUL**

Pinned uriIfy supplies the file scheme and the normalized path to net/url. Literal expected output checks percent escapes and distinct empty, absolute and relative forms. Raw string concatenation disagrees on three rows.

Pinned Go 1.27.0 and Lean 4.35.0 matched on 880 fixed and 60,000 sampled cases using seeds 17, 2718 and 65537 on darwin/arm64. Four independently specified fixtures test exact diagnostic fields and reject the six observed mutations. The scoped kernel axiom audit passed. Native evidence covers host separators and ordinary resolved compiler diagnostic metadata. Filesystem operations and native Windows execution are outside the replay.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/logopt-paths/review
```

Evidence SHA-256: `32485a5854e8443dc154a471ab49fdf88eca759bc64ecbbc3666844d702d41b6`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0f1487c1a40f77c53cf531f7077097512ae06c3983efdd14498ca36fda3a9fdf`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e982a1550f96c1f807366745565063fe45b19cb6c61132f0e3b733e80b37f91c`.

I independently replayed 880 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `6e82edcbc915799ca5c13a527f0ab426aaae4fcdaf177e7a62a1c37648492dae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80718c2bd4cab736a21fb326c34081bcccfdfa58d0212b74fd6753c8c7f5a278`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b292e52ceec16629260fce10d7fdd76ea0381f4056bc0c695c8821aea805c246`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53cae808856501f2ba32c6927aa7e1f216614741c0680eb7ee2f1e7d6b9ce87e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0322e4d7a79846572897a6f78e05b20051a157dce6a30e6602723bded016c6d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed1d32ea7e9a635239cb764d6fbf1bbae3a4209b3a9cc2d3fd374f267815cb5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03a2dc662e9ddf7bf601c5e437454255957e6fb89f6a5868ee4baca222825e48`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cc696d86bd107b51c63949747dc8597abbcf14eeb626cbd96c16218e538cb53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `279d5c88199d7fad833ce9f417f9bbe020efa2ab581d33c82168ae72bfd0acc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6ee77d7994cf6bcf578b4df86c287b476e3ae07987d252c04f4ee4dde930edf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9be6a46c7f7aff716f6b437272dfc6b41f01a427186852a6de92bea7a2532dea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fdad701a1e0fb84cd9ef8539850eea606d077985e411a235851a064b2a7c7c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d4483c67b91b2effb6a9dd2ca4489ed10afe5821fc3ab4b08d634a3342e3dff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c69e327f31c8f26ec51b4e536149120a32b4ed613993d5892f3f1a0421fad3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82be69cafff59a06c31fd5f259bcd2e575d1a1cf65e073a5098dd03a2d3d9108`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0b08f2e0abeb34b30b6f86750336aeac90de58f7f9cd64245a5cdda5a5819ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41a4d23887c84273202c3583b1ac7a790d27272e77509d59e827826c2110fcfb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b52a626b3b311189f4e35174fb52485aeca9df340fe5a487747f2bda2a5d5fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b980f25d3a0f7d78ee713a513d0949d0fa504f8a71ad1202fc3168e47a48b349`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc18f03fcd4c35ac7dba877fadea8dc535367ca1b35cda2f224e02a05251412c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b9ca64a230183fe8e3d875f3be805e9ba11d33f396a77e92f528ae4baae3044`.
