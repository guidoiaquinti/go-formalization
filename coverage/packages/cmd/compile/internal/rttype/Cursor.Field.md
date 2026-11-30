# Independent review of `cmd/compile/internal/rttype.Cursor.Field`

**Verdict: FAITHFUL**

Evidence SHA-256: `752566796011cf0f48f47fa875c1bcc9650e8895b9b72b4d01f9e6dcc975f105`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4f7b99a8106c5285c31a4f03dea388985162b2b7f114b8e17f3026e94a4cc4cd`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7c19b31e64787087e027021f2b3245001fb946728f870ff8f02e54da5f6cdaa4`.

I independently replayed 1,260 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `2c1853a3f1aa9e34bed875f8e4f0d1984dcba43a6d5f70180f84588608418140`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `232c69ebbf17778fff8e28ce17c2d898456675535833f91710a1f2fa03541812`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92083debbbdc44b6c4c2b115169c619bb4140f5e9a7aff1134844ea0eacf93e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d436d19e4360433d8623ef49c478c25e3efad9ad94aff33728b57099d4324e2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26710c1a03d6e630a01c4b95c52fbf2b8480675130e9451a1895efb5ba24df26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `937cda08687d8f002dab8e1177c7280a86c7399cca69b7a8d2ae0401a341d3c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `196696f93c8670b93df050a8546ee2a7d69678d4434ef266082e6e864fb31242`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5236bbc934203170c3ad3d5ede708dcdf753ca644d8dea86b733103b9ab365c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c63ae0b9cbd24a54dfef8af6d827875aa703273c25e8ad085c674fb09fca947`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bbaa43ba657c26a3f15cce55dfc6005d4bb84534cba2f9eb431d96bf5321cee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4bab133be35089fd514403a64175cfcddad30f91bce3a0d2a8ec5c15067669e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `240f3b49d09faaa9170b52308deedbb6de210a53e15ef87fe90e25aeaaf50940`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdedde509702201286f78976279c95237f4ee899c2fe80207b74c3437e7932d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e90a522260bc3fc43a73a0fc6cfc94f7240e34bb56649987ef38f3efa263f6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `485cdc04dbb2c3bc1697067ef2e29c2db1f4e26f5c33d24742f7959f23902db4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c516c2b76b5d2c70e60e32b73765fe0e8eb6d67f5a314880667fea21dfd90f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13e1dc850a5f4478faa0560550b647e6a37e5095bb5fbb9d07ca51562cb387a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a130593c8fa7e9c15d32f634b1e6cd3cf6f34f7d9ffcd7db9346fc745a28439`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `785461780f8ce4644df7937d8b2f396ae770e1a33b1ae290502e7cb3c145001c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41456e2e7edc2e41bb5e107b76ae602fdd968d1de077419f4d330ddc2991c5a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62a4e3a5c035eab7be73837437fb083c92576744c98b7e378423a97f2c0df566`.

The field cursor adds the resolved byte offset and adopts the field type while preserving symbol identity. The control selects the middle, aligned field rather than treating its ordinal as its offset.

I inspected Go 1.27.0's pinned `src/cmd/compile/internal/rttype/rttype.go` and replayed `go run ./difftest/cmd/compile/runtime-cursor` on darwin/arm64. Pinned native Go and Lean agreed on 1,260 fixed and 60,000 sampled cases using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/cmd/compile/runtime-cursor/review` checks four fixed cases and rejects one output mutant per declaration. The scope is resolved metadata for an eight-byte compiler layout and valid field or element selection. The evidence excludes cursor writes and compiler fatal paths.
