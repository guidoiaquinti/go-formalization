# Independent review of `cmd/compile/internal/logopt.newLocation`

**Verdict: FAITHFUL**

Pinned newLocation derives the URI from the start filename and takes its range from the two stored positions. The fixtures include column saturation and reject a default location on three rows.

Pinned Go 1.27.0 and Lean 4.35.0 matched on 880 fixed and 60,000 sampled cases using seeds 17, 2718 and 65537 on darwin/arm64. Four independently specified fixtures test exact diagnostic fields and reject the six observed mutations. The scoped kernel axiom audit passed. Native evidence covers host separators and ordinary resolved compiler diagnostic metadata. Filesystem operations and native Windows execution are outside the replay.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/logopt-paths/review
```

Evidence SHA-256: `80e0ba675bad72310a698fdeebd7596b5465b713443724dbaffa72ad6aa9ac00`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8f195b32ef35aabe4384d93f46a92b8cb7e26e4d343d0716349883b9be9026d7`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8b66285a48f6212a450ccd67ac2a29b9723186cc383ca3e1957c27617ab5d679`.

I independently replayed 880 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `0402284d6ec4eab92c84b07705b546dd83511cd931ca2435788ed78fa75ba5d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b7ebac7efcb038c36e9a45c93b718cbba986e0baa5604fca2e9e0dca5dfdb8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e92aaf0cc0d9d5f10a5c5de700199938aa866596ae3b0ca29b8f70bfc8c5194`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `659dcb80e975653a7ed7eeca760d1c0fd6824f2904ae8cd052a3d1e0d56bb086`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a1a422eff8eaac524ce0d9c1aa9a34eeae56b9fe904741183fc03a6ad7224ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44062a0e4e5c4bf706cf65da48f0d663d115ad241cf7da9a8ff8d3caed5f93e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d62ada1e40e3d15f733aab4920da2523000193199accd3086d4cff4ad5081da6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4beb7a62d2569e0ddfdff43f9cd504f01d1248c8d1e02898a13f2680c317e60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36366016090b2371be8d5098ea68dff369ab4cd8026b3f113bd88ce187f598e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e962c2dac6757215d414bfd3fd7b14c6022ec5d660d53c838d367f660471551`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7352c3cd5dc9078bdf381538bbd35d29eb5e0b7c935f886c0887f851971c1564`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b5dde11ba8870646d7d1ca8793d91a48dbc67b179caa873a26bbda27beff904`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06c1c76f3df4854e98205b95d0a9be29c460c90ebf61dc7d1c20fce803e2376c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a47bdb95ce9b0d50b338449fcdde44f4ff89af6a1821c4923306f885e133cc3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c56852b6808ecee53c0f4a8adadf1854d004d0ce65fd2b2ebe41fad239898035`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a6af329d25a00bf00b0aa3e442bd39910f226b627f04d6ee275dd0cdfd3e31d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e8c1e7addedf76a8b78b32ddf7644f98db8e186667f31b41aa68ed911577104`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `880c0cb28fa077dbbca363bc85a118ab607673c361f067f918f36bbc43a37e99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55f68c0a9e973e1f8ab07c33fb7c1b562c8104d13b3f293b1115625038f6c88a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bee04ce178806c1fb18412aed1ec0e2d61c868504371680e2c7e2d5488c14f8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `439ea3e9ced5be6a1a201347d0cb4c52d90c1b6698b626643bd40c4c294f43b9`.
