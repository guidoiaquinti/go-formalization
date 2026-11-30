# Independent review of `go/types.object.setParent`

**Verdict: FAITHFUL**

Evidence SHA-256: `a0168f27bac8fd40422e950356be889bad8336cb1fab0a0a37db077c3048bf6b`

The current Go 1.27.0 darwin/arm64 replay passed 61,080 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 4, 4, 4, 4, 4, 3, 4, 2, 2, 3, 2]. The direct overlay checks the exact fields, preservation after setters, and assertion order for zero object order.

Previous fingerprint `6a7a10bb06dd15235742b05730dba1c2a21edf8d2d52c40f77835e68813a4b96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0329fbb63b2dbf56014abc7c791bb82190775f52aedf9a0bba67f4aea5ccf72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a31e7d3150c1543646e6f94852cdbf414e3b839491e6ce83f736758bcfeddde4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4e692fe1fc61c00622fc3316a5d428313f87b3b6678178372867d787dbe7a51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a1c69b612bdcd6f4eb2873da72ec7e0ab35d2472052b8dd5a141847abaac902`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `847a7e766e6a4bf306bc01084935e35ad50bd0b600a2b152090422538920ea90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `233fe22e27d0b7d0c4bef17e3b9f841967e45360d96747df0135ed381f091637`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d0434ba0e80ce6f3053d6eb8f8a444b0b9bb33f5d2b81f2e8109e13ed3adeb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53cded96432dbddddb4a867d5c50bbdcc3232cd60abc5f4e99b2d39203e444d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac02f9884a553fc205ed4d274e4d48750b2befc04595c5d56e10174b844d9186`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ec46c83d721552375e49b9aeda5dea07f8f0214c00f659c756cf01f999e0afa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56767bd8c0b66bc8380bf676d737f698431bd125ed92c1cf82aa62e0e66ee4ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04bccffec418e5b12334d7498a13cd285aa1932a2e38154e22efe8ae78fc8647`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8132d59dac6fb4f9924bf65a56b0211773e059055e09ca9d6deda90b5b5040c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6cc0fe56bcfbe457466eb569ed3c88a51ab14ff7ebf519eb9b38488b3c87291`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `574bdae741c339d11548376aac9ef486e5442d9a2ae82befe8abf9591e4dc7ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0caa6793f6a83627eb513d319c34bf630a4b028c22171f82e8b73efacaba3880`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a36288650d893958168fb02fd524ff0dc3bd61933c6b7e840378b1288545a353`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83f3f947b392a4c45d5cd8e4f441f55e77156ec658b614b133a3c59ad1f8873f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6927167d8aa801178717b87b925179720caf027bb31a6aaef27933ddc3b09852`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1e59376c2b6a4e5ad309030321b687d7a9a0f4234031e78e397da5672c8ac67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52ea62e8eccb05e15b40ec692bb5e76f89a8feedd9680209c21b9fe0b06b91da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e31471b99874ce953bfc21a7a87316ce6a04dfdd180b7face07c39d979db48c6`.

Only the parent scope changes. The control installs a distinct scope pointer and separately clears the pointer.

I reviewed Go 1.27.0's pinned `src/go/types/object.go` and replayed `go run ./difftest/go/types/object-fields` on darwin/arm64. The pinned Go and Lean comparison passed 1,080 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/go/types/object-fields/review` checks four fixed Go and Lean rows with literal expected outcomes. The mutant for this declaration fails 2 of them. Lean represents pointer and interface identities as tokens. The evidence covers native word positions and full-width orders, with assertion source locations and concurrent state changes outside scope.
