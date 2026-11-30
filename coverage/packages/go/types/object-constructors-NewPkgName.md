# Independent review of `go/types.NewPkgName`

**Verdict: FAITHFUL**

Evidence SHA-256: `1cbef5953b0f8aea394e938092ab0f38592816139e7dbd8ad7fb565345947e37`

The current Go 1.27.0 darwin/arm64 replay passed 60,864 Go and Lean rows across seeds 17, 2718 and 65537. Six fixed controls passed with rejection counts [5, 4, 5, 6, 5, 4, 4, 5, 5, 3, 4]. Inputs distinguish nil interfaces, typed nils and unrelated dynamic types, and check object and signature identities.

Previous fingerprint `064448f7b7c141874d022126dd01eaec557d486d1d77425332a2e2a073a0c7d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2c5e25dd7ed015ea25d0894ad60903d7e0b34af9cab10d21071d9148de6a79c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1869755dbe2d688da4fbda4c98f11354946750e6bb16f7876d4192017f8a6dc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4919fa6155f507dfdc6abbac34bb92f9af5337e0b6fd328db15d38ad14fe260f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8bf71aa60bb3b769a8e3eab2c28b88b906d4267393b697ffc2c6163997032d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59cf71f52ebfc228bbcdb833912319a4a13dd00b79c9f035b755e7520464caaa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2872f3fa41f55b992e52d5fa6d4963ccebfbd76a11d320392a30d6e4252a64c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb0a29e1e7bc3c14d0af75f79556c90c504e179020065a19a90d2fb71b8da67e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0b4ce4612f9b2290bb1ffea100db3d51f5227e7e49b603b3038535ce3df7fd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a63dc192e668b5736c51ade9b7a1a90cc60cbd8ff2b2044d9133b9a0044374c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f242b67756b890970feabd7d275ce886dbdb8c53c40eba02555937ae9bba6a33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8654822692ea6dc21a1a87232ab1b28c76257f860013c43f91430869ea08aad4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `038b8ca4a72cb68513cc93ded6466afc2f0bb4232c1390b0a4b7d527c2a2c901`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `020c31a876f90b6aec5b150297061adc29a5b9d46de6136483b0c934c36abbee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `709eed7286fa620726a709a2650f7233b71722e7c7c3f470abb76fe24d3f97f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70522ec79faeefb90e4cd8b6c92a14c8f41de249d19498867cead6078f91673c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14437b539015234c179917ab9d1195263e9bb96f08d35e21fbbd1f3e11296ee0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76ceec0d95763262bc0f8e9eb6c8ba5d48e680207395ce94ccb44901a26fb1f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93b922e584c18cbe20e8249868f9feeba1b7a9657427ef6b00e8bdcf1c64cf7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13f6b4d18a03194406352bf03aea3e75a8c8cd81099758c673fe01580afba09c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2241cd2ba38ef40ab8bd5fee6ef5d26b721c3d1534ce18b0530284f2586aac44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bceb327aa26d159c246bfad6735576cfcbf66df4af37d088a00e158a4f3a166c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90459c1b00b73d15dc42b9f4e26acb7e290c9f7cdcc0e3022b889d8e4dca9f08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b96853c22712d5e172e0307e587e4b81bbc0be923faddeddbaf382a88cb7d91a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60039158ffaf88f2de3ce65dd222ee3d790cc9253e16309511427719fb473f60`.

The constructor installs Typ[Invalid] and keeps the imported package pointer distinct from the owner. The nonnil import rows reject dropping that pointer.

I checked the pinned Go 1.27.0 source in `src/go/types/object.go` against the model and replayed `go run ./difftest/go/types/object-constructors` on darwin/arm64. The direct comparison passed 864 boundary rows and 60,000 sampled rows with seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/go/types/object-constructors/review` checks six fixed Go and Lean cases with literal expected outcomes. The fixed cases reject the output mutant for this declaration in 5 rows. Lean represents reference identity by tokens, and the native overlay checks actual pointers, allocation freshness and constructor defaults. Allocator internals and exact panic diagnostics are outside scope.
