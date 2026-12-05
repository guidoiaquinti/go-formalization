# Independent review of `math/rand/v2.Rand.Float32`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/Word.lean) · [Comparison](../../../../../difftest/math/rand/v2/word/check.go)

Evidence SHA-256: `9cbe97664f6e0c61cd185cf4a37042d3b8b20856a599257b7e9dbba6f780547c`

## Independent review, 2026-11-28

Go selects the low 24 bits of its high 32-bit draw and scales by 2^-24. Lean stores the numerator for that fixed denominator and proves the same interval. Every numerator fits binary32 exactly. The native overlay checks the floating-point bit pattern and one source pull. Taking the highest 24 source bits fails 32 of 69 controls.

The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The comparison checked 1,536 boundaries and 60,000 samples. Sampled cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `e043a30589801a18a01efc1aaf6d889d6d38f96e6b29b11e41b4ea151a406f9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b54d17694ccfdae036e4ce65c980dac43ca8d4afee0fc84e2a21e4621deae7e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `720df2f4c4b0f4d185df0c5f885cfccc3d6a08f8bf80e9775f610116f27e096d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4b772dfa34f3abaf65558871b66daa7445eb50fccd358c644d0643556e4c5b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfcaf1f3be9352f70861b1f2f1fa589af9a76d63eb439f894700c789802302da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2af34c54b8fee8d2a04a5b0674e736ef299d005dc9c0b286156bbb7ae3922104`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37fe38ff1f5a1c238da33d9f284662120fe20554f6ffe77b3f9fe9a0e395a8e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd3519b9212f25ba5737fc613a0c322e31e74cbd7dd80d004bb132c75c4f2538`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0252fdad5fddcfbce6abfe4620498529a86fedbbb70c414ec6f8d9b5453cdb77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f646c434027edd63000d2ba2375f21d03eb507e4bdaf631dedf8c51191d32c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a10a1f7e046e003179b497fb5489959b645746115154d9d99c4dc8a1775dd0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94c99eedb58d659aaee2287d1c934d9ab98b87663df1045e372c628cabacc42d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84cea6492417d658b6f51684db5ae9610d5620f765a2f38f5a5fd005a139bc7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41e1410e980f47c8115e7ae8f6e93225ed373f9141e7839ed24f394fabd953c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1adf9302ac32be42c1ed02f5234cb01636745a7c2ea719a34b98e68a56649260`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11f7d361c1aee5d66105d6209d947f2e71ebfc1b558bafaebb283eceab940461`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17ac6919719163d731fdda4bcfbda8789172e393cda1d8108a6aa5ad7b86eda1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d489b3f306b90eaa6f866a5b8cd1b1b0dff637bad9bb7e379d4e1032d9b1e998`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdb5cc266bf7eb7508247c71d9e660cf3c045e560b4ada2121746cc8723d4daf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3690704163ecae54bd39b6ab50f0284bf36f17279cfcccff623bfd3a76b82d9b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d10d518e4a67b05c225b2e6494d06badd5f291beb1bef45eb0bca6f30885263`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ae9a9df820a3189c685170d85c42285e049646e317a0447c6f0fbef1346efa3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e212835cc7672170a7e6f60c4918c40d25131005bfec3a8e061ca4f5e73ccd9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63eb8d1a3c0632b1cdda46b4ea811a41f5dd9848240e48c45b41957779442e8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8c444c3b4b8035e3d2243fe204a78077a7035282b03f36a05cb9bd679845dba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c356317c40b9e1df80e836a4234a8465d38ecc25bf3f6a6c340742ce762486c`.

One draw interprets bits 32 through 55 as an exact numerator over 2^24. Using the top 24 bits failed 32 basis cases. The native observer compares the exact binary32 bits. The native controls verified the identical source panic object after exactly one pull and nil dereference without a pull for nil source and receiver. All 61,536 author cases and 69 independent native and Lean cases passed. The author seeds were 17, 2718 and 65537. The reviewer control includes zero, all ones, and all 64 one-hot words. [Model](../../../../lean/GoLean/Math/RandV2/Word.lean) · [Comparison](../../../../difftest/math/rand/v2/word/check.go)

Native 32-bit execution and arbitrary callback effects are outside the review scope. [Reviewer control](../../../../difftest/math/rand/v2/word/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
