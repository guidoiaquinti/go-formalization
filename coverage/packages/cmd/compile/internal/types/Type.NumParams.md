# Independent review of `cmd/compile/internal/types.Type.NumParams`

**Verdict: FAITHFUL**

Parameter count excludes receiver and results. Returning the receiver count changes three results.

All 5,476 exhaustive cases in the bounded signature layout product passed against pinned Go 1.27.0 on darwin/arm64 and compiled Lean. The scoped Lean kernel audit passed for all thirteen registered theorem pairs. The reviewer control passed five independently derived literal fixtures against the pinned package and Lean, including checks for exact individual field pointers, slice order, nonnil slices, capacity, and shared backing when capacity is positive. A temporary build injected one fault per output, and the restored executable passed again.

Scope is initialized NewSignature metadata, at most one receiver, zero through eight parameters and results, and valid indices. Native checks observe field addresses and backing directly. Lean represents opaque field IDs and logical slice capacity. Empty sections skip indexed calls.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/signature-meta/review
```
Evidence SHA-256: `124177172a511660629bed0299a3f994384b64ba0a0beb36623d9af19328e625`

The fixed controls now reject a separate incorrect slice, count, flag or identity observation for each of thirteen declarations. All five fixed controls and 5,476 exhaustive signature scenarios passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `4048c597b904c31f1b1ed5b8b9f661a1966700db3d71a4f9e8210cea8b5e49ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2575e8cf454b66fd95a85b87d68cd6f5485c123129a69d364aa11c074694e9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `568d63321b4ce05fc2c22e598f4888ae2ad40b48b58c4aa9ab30a6a501b8b2a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e53eea9507e2cf6321bfbb9a82c39bb6a1919a22c98953256630e91b3fc7f7f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e67b0712767b64e7db96a3c4760879b608104279ac8efff67b52145d9ccce064`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b686619560ae695cc3139aa4cf1ef8ab174767f21fa8f30319fd31d165f9c00b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d39d6f47c9b3b13e4557364f7cfa7880a2b1bbdddb867a2efefaf2045458e05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ebc556fec5923a8445e5cd2ce12a0820f652398644aac432e512f613ca7b4c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `837a7ab54c740acb4f9916104b54664e04ae994b705da7f20dfdff3fa560c08c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db7e563c3c4c4408046b17cafce982b3b37749385db17fe4414d612ec8b12475`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25f3a331a52fb982efa289445e7ffa2e6e0734ad91a49f9f01cd754d8c0b13db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `029a441db8d6bfd397112760f0a5cf9906a15d0c6d8065c45ad2b4e6d850976c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b56b7241f0a0ba44c7b9f7ea4febdeabdca3d77334b453b0601e28651d202a28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ec05c51b87fcfe6404b43468ad39111e1c64dd3fab4aa34a7479ea12d50097e`.
