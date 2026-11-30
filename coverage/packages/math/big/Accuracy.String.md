# Independent review of `math/big.Accuracy.String`

**Verdict: FAITHFUL**

Reviewed author commit `1c2e687` against pinned Go 1.27.0. The literal controls distinguish named accuracy states and the signed decimal fallback at both carrier limits. The scoped Lean theorem passed the axiom audit.

Pinned Go and Lean agree on 2,236 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Six independent literal fixtures reject thirteen incorrect observations across the batch. Native review ran on darwin/arm64. The model uses initialized floating-point metadata and normalized finite mantissas.

Run the [reviewer control](../../../../difftest/math/big/float-observers/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-observers/review`.
Evidence SHA-256: `0581d6cd79864062b5b08197ff14ce316693e6be16970e892002b388de59e31b`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `694b96561d9c9f85faea5c127c27b8d81b7e01b60e79e53f8ef7ccd0bd30a62f`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `59954eac4d7864f78adfdc4e92f3924d4ad9c9697aa5e2595af4a9ce2a23a567`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b9e3fb927fca3e56da169bf6b90bfe69a3a208a328acf33b97798f97be78ce0f`.

I independently replayed 2,236 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed its fixed fixtures. The scoped model, Go check and control match the reviewed files. Previous digest `c6be4242802379f115114d5d103ae44a2d49796522b25ee6c95d0091ac89ba73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f581f9c000598c40eb865b8a1ad060dd8928fc32bb0082e9e7b52e042fa8919a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6f4d2f838b3775cda8640770b758cd48d97d01b1efd770941f5590822081693`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2e5e697d22c72cea6426cba9a00c0e0f04428139fa282ed175bd5fca5f7cb4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f063e1435ffe9f065687fb716a1f12b6e341bbd254e6f8e4830cbdfabb529305`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f761f7ca89ca9be0719272af0184dae6989a7e921ddd78b469d02d5c18213eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d450f35ed06c1803a8f3c044598375a8096ca7e522a45425c0da89bc1711e62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7d500b3d81e4796b411d92a04926af58fc4c59d494ddd97f845cc666ce16b9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a828941ecc273d3d1c20a6965200980029b223c5385f38b1493ea43fdb9f534`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `047c224455964841a81be11b3b38bf4a5b02f78b88e1b58cdab1dcfdd62e3f34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a83a0aff423ce10b648b3ad43dd96126badfdac27c7eb2428a628326f8a0b83e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7988486e735c0e81caf18094e77f4e7821365a119593597ae5921ecc6c52b8cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5a55c8cfdd0d2ab7633568308e355f39d26477a75833ee781460ef463f44b68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba99d4f00a26ad52a5274aaf1b4f1c36f2b6950346a8e3e1a1f576ca81f3e3d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81e1ac5abdecf8e9dcb54b66736e21c8d5efbd8370e9a68ab6b36ab645c45046`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db44ea14e65b80f55a6a91e75e74e4feb0db674c06e8070081b7fefdf8ddf814`.
