# Independent review of `cmd/compile/internal/types.Type.RecvParamsResults`

**Verdict: FAITHFUL**

The full view preserves receiver, parameter and result order and pointer identity. Reversing its entries changes two results.

All 5,476 exhaustive cases in the bounded signature layout product passed against pinned Go 1.27.0 on darwin/arm64 and compiled Lean. The scoped Lean kernel audit passed for all thirteen registered theorem pairs. The reviewer control passed five independently derived literal fixtures against the pinned package and Lean, including checks for exact individual field pointers, slice order, nonnil slices, capacity, and shared backing when capacity is positive. A temporary build injected one fault per output, and the restored executable passed again.

Scope is initialized NewSignature metadata, at most one receiver, zero through eight parameters and results, and valid indices. Native checks observe field addresses and backing directly. Lean represents opaque field IDs and logical slice capacity. Empty sections skip indexed calls.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/signature-meta/review
```
Evidence SHA-256: `cddd908d8c3d89d34a41487c47a12dcef70708dc6bf7095b39ed704a19775263`

The fixed controls now reject a separate incorrect slice, count, flag or identity observation for each of thirteen declarations. All five fixed controls and 5,476 exhaustive signature scenarios passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `7d3208e868ce2ef7d1aea4868c43b3cd1f093501cb3b1f42f8ea04374a03f141`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb752c6fafe43ed5c65bc4e2f98255190d5093e9baa370b6586a97df43e2fb21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a33c7bc3193fbbee54d1c92e23a5bb7e9bb62dbffccac20bfbe69023069cecd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c61f4f79e99348ea58dd49ad84b2f57d2c60fd35027342f1dd0c1681ee9cb17a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed2f4424164971604f1b1e1a233d598cf8783601530cf75b6a6e716cde240909`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfef116f95f3bce8c99b8c92b3877afb5842d128a59106bf570428b34f722605`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7006e238eef796f3378da82688a35e4339a2207f930223bff568bcaa8c629f70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b810108f2efa392affb3b662e8a454e253871ec8874a8813b22709381697c43d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de02de2d736f14c60729ea379c9b4a47d98e83ae3388ee4b02338de653815ae3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `794bececc3a6ff9e49ea076a2a41f880f35933c27c22c385631a25eed59b2806`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed537d107a293e7c7c3312dd06313be06441167da79d7fa9452fbe6b128f8ca7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69dc91d9be28ea7e16369ee33417f20e8e5c9afd468fd8395d88d3738a0698c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `476ab0300d90e9b0bcc1bd02743e66ab3d1046365051e5ba71e76b6eea5ced50`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `750b37afd6ea960279f48379459ff0c48bec68918a1b2b3375fa146c465fe445`.
