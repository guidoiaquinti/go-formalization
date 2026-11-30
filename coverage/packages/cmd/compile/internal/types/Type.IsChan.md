# Independent review of `cmd/compile/internal/types.Type.IsChan`

**Verdict: FAITHFUL**

The pinned predicate returns exact stored kind equality, as checked with positives and independent negative cases.

Pinned Go 1.27.0 and compiled Lean 4.35.0 matched the oracle on 60,600 cases with seeds 17, 2718 and 65537 on darwin/arm64. Thirteen independent fixed fixtures reject twelve mutants. The control also compares 60,000 full-width nonnegative array bounds at seeds 59, 149 and 307. The scoped Lean kernel axiom audit passed. The review covers ordinary initialized type metadata and the valid kinds for each accessor.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/types/composite-access/review
```

Evidence SHA-256: `7ba05430048a83059127c3ec24196f4a455731681a21327425fcdccec0788831`

The current Go 1.27.0 darwin/arm64 replay passed 60,600 Go and Lean rows at seeds 17, 2718 and 65537. Thirteen fixed controls passed and rejected mutations with counts [1, 1, 2, 3, 1, 1, 1, 1, 1, 1, 1, 2], and 60,000 additional full-width array bounds matched in the reviewer run. The exact element pointer and channel direction remain part of the comparison.

Previous fingerprint `300ab50201f6a8f60149faf835f32dba6047bb45efa6c7b6829bcc4c13211332`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `107d87c7a58f103a99caf08ca7112a7c3c65ac0236b47194b54f22ffa17a6831`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff52469d5de937741fd757e9cb4260f70949e2529ac191fce0b6ac1d50bb674a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ff3213c4767310de4ac038e6c31f11aad2395ce8b515170dcdc314933117015`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a410361aa952ae6aedf3fa1a5123f6d263420bca185634e29612f043965bdb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51dc59bfcdf14e082b0543873723ee18e09ef5550b3b52e3158a3d80913757a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21d132962922e00b4ccfe74a93592f54a1ca9585299d0f020feb18c0d68f82e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30877cea248dd2aebb10f7f280412a08fc11594c0739b1ea72d0847e9c2bb556`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6be6f70c1e667d5ceba28dde4aff5fe2a8d0ee9aa4a609ce828f337902476cbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cee0fc43a24ff53a4bbe70cc4cac910f7851ddbcda70fc8d35a40c113a4e2aee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0044dac5c48c572686852471fd2bd29f47f0cac33c6bf2de438f0b55965f84c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae2f9b92187e61c875ad294d7b20c6bde5468ba815696a5dbd33292ba9d71aa0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81243c4b6552ee428f69c23c82e3ce67db76e951b6563a578c08284c114afe0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ad4d005e154b46bf6d790d65848e30eac4cda57f4750f3d34013244655b8907`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d8fe8c14291a3fdb9cb4de3bf649435c2f9388c3af44b55521f816745c3fac3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03c8c1e0cc535e01e6f3784021a36be7085c96b35faa0f8f6bcfae0ce00ff702`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8494e0fc1d0e552363d6f58adf4e0c0fba620ef32e08429a718105fea1e89e16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfd79e5e4d10b88c092a7b4eec3b5d243a952f131313728a4bb855da382c32d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f819a9a010c9237900ac4c26236674271d957cbb60bfe9c60e7dc9b6c12b5855`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aee549c15877378b00db802881e88edc4d3abc913d6c34b962643e5213588291`.
