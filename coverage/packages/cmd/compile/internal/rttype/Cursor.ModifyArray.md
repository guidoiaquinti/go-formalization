# Independent review of `cmd/compile/internal/rttype.Cursor.ModifyArray`

**Verdict: FAITHFUL**

Evidence SHA-256: `064421cfc7d7f102af6e4f23da2110a8c114b136a0d422b9bec1b6830e9dcebd`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3902ddd07c8d073ba330597fd81fae10d5d4ecd47519627179ecf13ff3ed54c7`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d47e7b8d25ec45fb90742e42f9e57e911e866dc6fe8b495fe88a273b426a83cd`.

I independently replayed 1,260 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `95fb634d62248988c8a091af9fe5723e4f657bd6864640740ed67be8aa8fa054`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `182e478635ca71ab6d4adbc3f909898cc29e6aa1a7cf6f4f01726ac6adee8483`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c9f5ae45ea7461d4636dd5250a6dc686608eb4d7d5c1035342a83292e12f758`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e78284819abfe02611419a74fc28d50fb4927048c697f8a4f286787c422f50f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cccfd7f33c0166104e280a74e6bce9effd15149fe67e4330d0ff88a2cfaceb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89aa4f5632d0759ab1c3cf02e05781405935e2c7052e83304ebf33ae3bd02f3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24e2dc30fce0cbf388791b25c16078035caf760a91d1171aa1e089fbcda6572c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4899f05a03e950e07a797bd7108c3cb699496feab5667ff122b11465058ec90f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eed459b5c9bef39b6314b1db1d386d91f907f6c76c51c3ac9674a0e7314d1887`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c05694caa5d79f819428535681784a9fa483ea9762d7afb79498cac9d53b2c94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dec7aa370e78fce62ec8113abfb934c56bd1f049ac48e7dbb4c25288af6fcad9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49827440e2cc0e4ac39984979798ee1c3250cd8d5658b290215753d81bb426a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67cd92385151387fa7ae49bc4c91ba280552ebc5c8364501a41f25173486cb82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b180150db8dbd44b5f87d1d7c2f8c1afdcc1b4c7b8bbacf3d59b0d558777e9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2892cf419b6ca7fccb56fe8102a31ab5c6c5eecf80e9a04fd2ee8d05a01f8d27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c636314b3fb3e0428144f3f6d443fe03297959015cc0a4ec967aba7292fed068`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aace16621b5507841975d59adea3f9b6cb844a85587c2143bdea1c04d00b923c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a32cdff813b5afcc91771267ced3f420507ec3a07c25cab4c0741cbc3d8b5c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36ae2967337b91b447f0bcc195a83328013b325a1ca83a7baddab1a700c56094`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f96aeb90fa3ce1496be469791204d08d17174f43bef76d2fbacccead3363a1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50923bf0808d9019a596630a58218b95e403fd71224aecc402dfbb4b5b1d8ec4`.

The result preserves the base cursor and carries the replacement count. Shrinking, growing and unchanged lengths produce negative, positive and zero byte deltas.

I inspected Go 1.27.0's pinned `src/cmd/compile/internal/rttype/rttype.go` and replayed `go run ./difftest/cmd/compile/runtime-cursor` on darwin/arm64. Pinned native Go and Lean agreed on 1,260 fixed and 60,000 sampled cases using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/cmd/compile/runtime-cursor/review` checks four fixed cases and rejects one output mutant per declaration. The scope is resolved metadata for an eight-byte compiler layout and valid field or element selection. The evidence excludes cursor writes and compiler fatal paths.
