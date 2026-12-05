# Independent review of `time.Time.appendFormatRFC3339`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/RFC3339Encode.lean) · [Comparison](../../../difftest/time/rfc3339-encode/check.go)

Evidence SHA-256: `b7c210eeaf9fa6f6915b3e74806eb5a345f072b84ed1b5d878dd6a051a55c83f`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fcc3922a3120f8badbb1177a52c56595d274c6c20c9b6871dbf75a7825b308b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4798115f4b7f77aaabca039a85ad35592a76d8fa4ac7d996289bccf49a46a8ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbef23fff748946b45b4318f203b805ff0b4bc49fca7072b1575eb04465cfccf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d39bb45d5ff9c3830f79c0157959fb05f8d7659e2b6391136b602e4c823f2835`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efc3953cda47b192ca03b4754af6f04cd7d6a035f805684ffb473b8790b564a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `abc6472274938e0bca0cf16b1a78b5b9a5a70785d409c84ef4abb789a2f48900`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0bff452fee5bd6820cf696167736f9cc4fc6aad93df0f58021427842dd57bf4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b104327d8a02e0bc2c1f9d95f0f4711678dd98aba68d8830a589042973c25730`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0860e112959e6678e306e0837e28b09298bd65b7f93d38c0ad28dfb9a52879fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed6ee72dd8059db9ae655c3d0e1f28ed1b189807f3534e62614816cd3fb067ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `642fd4aa5c36e5bc35960540f23ebd13dc3f091cc4dfd196b8bf1c0c49d34102`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e943a232b44e40082e4845b73eb8c70962afc8a5eca9d3546ea9e3a431b31032`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa1362c2dbcfa638d83eb0f056b48c51a498784fa71bb3c40694e889f6a4e0e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78736b7e456953c5aeb5f20fdb0d402c50d62a750cd327229a2c6c1f5b613e1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebc3c471142334d26bc26673b0dacd0d74fcf4900fdcac361869b1da91d97788`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34b99ea5ed166d395cebf24de089be349cdd74f670977ed6459c407ad6dcbd76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86236148671695db979d00b4fb55bf779ccd0430c5be635b707dfc2379b8c1ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `755fd8d8ea65d0a8da4a2cd02cca8fd3b4c429a01322093a87321cde3fb48cc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d69de64c1c087b761fc593edc7b70f21178464b7d516a6a8f2cb88dd3060ccc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9aabf7d73494479827d4c66adf01ac1f390c97525d47deaa6fe67ba580cb5afa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `908f8a47c2b791b1719d6bef6512fe4a5a18c029a04749f8d9bfd008672a4864`.

The formatter preserves literal prefix bytes and the exact local date and clock. The control exercises fractional opt-out, a nonzero offset that truncates to +00:00, and shared backing including the zeros left beyond visible length after trimming.

I inspected Go 1.27.0's pinned `src/time/format_rfc3339.go` and `src/time/time.go` and replayed `go run ./difftest/time/rfc3339-encode` on darwin/arm64. Go and Lean agreed on 4,410 fixed rows and 60,000 sampled rows using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/time/rfc3339-encode/review` checks six literal cases against pinned Go and compiled Lean and rejects one output mutant per declaration. The evidence covers valid stored nanoseconds and UTC or fixed-offset input, including offsets that trigger strict validation. Environment-driven zone lookup and replacement allocation capacity are outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The encoder writes local date and clock fields, optional trimmed fractions, and Z or a minute-based numerical zone. A padded trailing fraction failed an independent literal case. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 4,410 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `a966b5c7882119ccf485046a95c79543090dc41e22df572ea7b93beecbceb261`.
