# Independent review of `go/types.Struct.Underlying`

**Verdict: FAITHFUL**

The source returns the receiver as a Type interface without dereferencing it. A nil Struct pointer produces a nonnil interface with that concrete type. The native control checks the interface and pointer identity.

The author scope uses identity tokens and precomputed declaration keys. Native controls observe actual pointer identity, retaining caller slice backing, deterministic callback stopping, and classified panics. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean replayed 6,416 fixed and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Six independent literal controls and a native alias and iterator replay trace passed. Copying the constructor slices, selecting duplicates by spelling alone, and advancing after the first false callback disagree with the controls for those operations.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/aggregate-types/review
```

Evidence SHA-256: `0419eb749f93cc7f66ae2349dab14dd385057e6c544e6be28baaa7d535fbc578`

The current Go 1.27.0 darwin/arm64 replay passed 66,416 Go and Lean rows across seeds 17, 2718 and 65537. Six literal controls passed. Native checks exercise aliasing and iterator stop or restart, including nil and present-empty backing. The constructor order checks distinguish invalid field, duplicate declaration ID and excess-tag failures.

Previous fingerprint `812f27078360dc5f34acd0ebe0b74458ac5b5b53c27f5a5fbf1d99ba109038c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e62387710ca98981e0b7a58ac23dba46bab4ab82e53225d85890b14a667a3558`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e066a55413f8b4dec59aebb1dc2e936d15cf201b0e5d143d1c3540b8e6d7bb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3b679ce27cd5ee595c0e02741f385d08b907abaee3e754e2698421d71454e25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adf1c40fa61252af8cbb12dfe21cd97ad73f5c1f25dad9eced69a3fcaf0d7559`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `040cfdc24f2662fc079181ea02aeef934b7e26b93850ec81a607d88da8395f91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2ae594e2ec949d536590bb0fab869cf1f779326bcbec4b9478df8b7337b80dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `603a9d45119a6d45b67f9d258da67dfab4b5821605775ee7dfdaadbb4391ad86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34bda978f5f8a6b271cdcb0165e0621afbdd585c57a3e406c101bb5eb82637b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2653bde14b1eb52f29bc9659495cd9addd02e4ef432e615192c015922ba6bb21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e547ff698d61a667b67d60a8d491371ed4bb87c8ad134f0050b3f9ce0d8c8349`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55808c19d274ebad5119b28d5ff120315fdb7799d0314ec81f3170a858cf967f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46745f597d54f6adbc2d6e13f293d504f607a44479bd4caedf1662db04444111`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86a5a247f8752fbadb749682f42c7ae905d670115fa636a73102605e2da8e83b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a4308183ada611c2833de5b0b28df3404efdac75a14947051afbe96ce432034`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `885a9e1f5ff0ee801557b9fc39773054d648ad87ad35a2024d8faab0b5abd5a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73ff4eb08389231174b00efebaaae672ae5ca90dbf374db9ad126c97eef2161c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de4c3a7d010e9b74c045b6ba7f36c95c0bc336cebff157b113ea04ec33c51736`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e00d3c0d4beca826be56692e89b601be41c66f6f6194bdbf7356a7ef8aa8a00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e2cd32f00e2d4601ddc0ab244684dc1f226c2c8b003ba844f80fe7d17a23589`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4281d8fa0ad346e60603693faed73c1543c9e92b7d87c59bcf692a0559f09b76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `763bff2ae2a1ac63823a3191d5f7a865723911c585a3ee42ae01223e02039960`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e278914aa5a248d00a60dd3a4a7f6a463457e2fcf917153cf1dbc3c5e9d019f6`.
