# Independent review of `math/big.Rat.Float32`

**Verdict: FAITHFUL**

Reviewed author commit `e57e69d` against pinned Go 1.27.0. The direct public call reproduces positive zero with true at 2^-151. The literal controls also cover negative zero at the half-subnormal tie and nearest-even rounding in the normal range. The scoped Lean theorem passed the axiom audit.

Pinned Go and compiled Lean agree on 1,960 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Eight independent literal fixtures reject eleven incorrect observations. The direct public controls confirm the two underflow exactness documentation mismatches recorded in FINDINGS.md.

Run the [reviewer control](../../../../difftest/math/big/rat-ieee/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/rat-ieee/review`.
Evidence SHA-256: `f88aa9cc2442ccb106b047be51253cbebd1848e2cb5685aed29ccdcecce77646`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b70f9cf1a6ac270be389424818f5f9731b8bb1a2a3cec456252752cf7145672c`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1db3b442b9dab0d44f12f097c6e1f8035f9c61abc9bbca4e1b5ba12bbfc0580f`.

I independently replayed 1,960 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `f7e2f5795205da20e25c78522410f0d0972eaa7741e430136db62bc709d88a21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f123ff70b2e4c144474c9ada54b1eccc47e5254ef7e5f77a6baa90bc82a3984c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09fab44fa1c4aec531ef481ff27bc66a0d82fd6a824918fea8ac3fb7a2ad0eb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `906d3d1e9caa1b7d6797af846ce9f2c71f6c1d8eb0403aed5b28817c419097b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7b03ef43c5ae4ab1ed063b9de0b174101f8a4ddd40ebe2cee6c1ae39120ec01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2823a8515ae1d23b6c8e23f3067e694d00dc427a5945fccd7c727da48fc43f35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cf387d8357243b3bab3f6d395a367805e187f715a609066af78c9645300269a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c093ed6e540e13b12da41eb9f21690d4421f8ea5b58afdc646b370f650e01784`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6aa1a110f59b31bb4a86854ff03a37922f7b20d731f1eef9be9d99c1a9cc8cc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3a49ffd9873fa6f28471ea3c97b969ba5d21961c13d071c798f255e42dd9fe8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52d56b9024a55921660387af5bd31ea165692470782f3691adc8616490feb32e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbd2cdfb84aaa622c73727ff1c72ab84b9b8d1c5dff80b9208b3beec02b15a16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af14ff1f8cf8535656d0a2e4ca2be6c598670ae8949100178e8dfc2c9148b238`.
