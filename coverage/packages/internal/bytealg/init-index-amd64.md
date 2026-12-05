# Independent review of `internal/bytealg.init@index_amd64.go:11`

**Verdict: FAITHFUL**

## Pinned replay

The full `internal/bytealg` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Internal/Bytealg/IndexAMD64.lean) · [Comparison](../../../../difftest/internal/bytealg/index-amd64-profile/check.go)

Evidence SHA-256: `0722a6832a438fd75f6638ab0bea489b551607e393fd37706f04ce397a99cf69`

## Independent review, 2026-11-28

Go assigns MaxLen according to the AVX2 flag. Lean proves both outcomes. The exact pinned body is imported for testing with a supplied flag, so both assignments are observed independently of host CPU lookup. Both Lean initialization branches pass and swapping branch values fails both. Native amd64 feature detection and native initialization remain unexecuted locally.

The registered differential and strengthened reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The preceding digest was `7f5fe4b95499904794437a096128b74bf803ab94c9d5b029a8b97ed3bb4e6fed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de11aff87cf9262eb48fbeb3a391f6af232b7871192a5b18dc0e4c05ef0957e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7efc04265b361622a2c904a3031d86e65acf6ab77c4001be083002c3813f9d8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4274851ee24c11e4cb64eaf05c2f06839dee046dea56cfa7cc652c657573259`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7d5be2dd7315be665197c0e8b5104f56f4e15db76d61ea60b451d90c19fe9a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d79d7a09ec1ee2dfb090c1507f38cd1f609fed554d09ea68e6ee752fe765a623`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fec13f1df2cc1311d9d1812cec74ef766f9facb6d777921cba1520c626add7be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5281c6402d73e8f6e5dde56a6fbb01b14673af9f1b7a26cde0c7be74349b2b14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09e5cf6b776b1c26f9b2211f9cd035fe9205d45dbcb31273d7a46bbdb7031aa1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8fc7c57cf95f932aecee02bf885a5287cb4d1f940bfd910ce539a0cecc67992`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30653c479dce438f0b5ae9bb469af4b6b9a4bda62b8923a26e06af3850e77872`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5325054eb0f5721b7e1cb8585ef48c4a2f6ae7c3e99c5e548a286b4a55259ac3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04f2769388910d757b6a2ccce7aa009eee79212f2a932bd47500a2cf63a83829`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad1e818ce8e990fab5d455b33028c502ac19b077e37ef86f9b1693e9d93a2298`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8b19d0a463088bdf37a192ad6ad5f5f587a5ccd4aa5aa388a2a7bdc875d6e56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c803c8f4b41edd10e1873255f736fbad26785f84badc7fffa6852226be86f3b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5d91ed5325df47ef3060358451e963e1816b183905440b5b7db86f83acd61ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39621aca88f807ea80d83310729fe79b12fdd9ad55c49d7cc5490b4d9e7a7c15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8aad10a4ac3da8dc7c6a4d2b9f49a65050943814c3f01f25b4c794c274c10f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `baa8e41fcf4539d76badc603749e32f1a0a7699bc49240d8e70f6850bed38f7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `951ece193f2eee205ee77f3241b8fb47cdee8b169c4ec17bf6960450a3366e0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `565d9323ea8174944b5fa1fc40c33c54b792215d4ac7f671a68fb60255c922be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a9993dfd96f9ae580a5daf73c900b950ea07eedb83f76fd48a2c2dbe909347f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25c293b240fb6a1837ae7b117760f6a47d9577a1bd3ea59d3cd31b231b09d336`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70644a49327984b746fde7d529faaabf39c5f2f97c7ac279a03ae2c326996067`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa4a3c925f0d75de21f665f3b284e619677577f5721c8f2a52d5f92efa12a12c`.

I checked the pinned build-specific initializer. It assigns MaxLen
31 with AVX2 absent and 63 with AVX2 present. The independent control
checked both model branches against those exact values. The author
exhausted both boolean inputs through the original source body,
with only the actual CPU flag supplied by the harness.

Native amd64 package initialization and CPU feature detection remain
outside the local observations.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=internal/bytealg`. The verdict applies to the recorded scope.
