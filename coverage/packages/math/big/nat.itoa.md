# Independent review of `math/big.nat.itoa`

**Verdict: FAITHFUL**

Evidence SHA-256: `690aefec51a011cde36f7f62ca9b7f1247a9830515b9a41f6c09706ea64ba5f8`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `10d6c503888462f6b749d3d48d85dd5e75d23551b30eb4fcdf9ebf86a75e270d`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c1c93d3f2f0281695cd7cef76a35696621ce88cb0a7ed13f5b0c15fd65b459cd`.

I independently replayed 3,168 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed, and the previously recorded native and modeled profile boundaries still apply. Previous digest `604c08be62d7b013b32c83cc8481e16066a560bcba6f42a58ad01af4ed01c588`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9712ae0733806c572237de6212d7afa11bea7c41d6589854b53d5fb9d045f5b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f681f1092f7a732149e183e67073155bd28942d0fa15bf77c914af08bde897da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `409fb4975f41a0536ca8d3a5f3f51babf5a68c17a179f47a2f9fe54c3785ec77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d29b1949bf9d734101423c72a513f845a40afe0e3a162ceab24a9064920664b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `300c629c556201e07cff86f8330ba25ecd45e710a74255c3766e97f042abe1f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b0e2f32494f9e36a96a0704f9099718c8a2cd0950e5706b2e905780eaf12a2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffe4ed982989a1ee2b071cce5c22db0df64dd1bff023cc2baa88cedb99e14c43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `654bd66b8a7a959001da4b7c84af03be01ecfcb86bb96520bf8446f698db7af6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce6664ac51c764d2b81a48033a6aab315c6188693993d635023e40b8c3b859b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a91f07733aca9b41b15ec69e374f6a6b4bb455fc17467df1e636ff0d6146da6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d15f2baa77db96c67857099102784d3d7492143b5aa6f78f50ee057ae793f1df`.

Renders a natural magnitude with an optional negative sign in bases 2 through 62, and panics with the pinned message for an unsupported base. I checked the digit order and sign, radix validation before zero conversion, and the different nil paths of text and JSON. Append methods retain arbitrary prefix bytes, and native checks verify backing reuse when capacity is sufficient and spare-tail preservation.

Pinned Go 1.27.0 and compiled Lean agree on 3,168 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Five independent literal fixtures exercise radix 37 and 62 uppercase digits, negative text versus unsigned magnitude, invalid radix on zero and nil, JSON null versus literal nil text, and raw prefixes with and without enough capacity. The reviewer checks reject a changed result for each declaration. The claim covers canonical bounded integer values and the registered valid and invalid base range. Allocation growth policy remains outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/int-text/review
```

Evidence SHA-256: `Evidence SHA-256: `07bbd295fc7221c6cac10931309f31ef0beec671940e8790108ca7657606facb``
