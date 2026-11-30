# Independent review of `net/netip.appendHexPad`

**Verdict: FAITHFUL**

Evidence SHA-256: `92c762c111f500423dd3e2cc466edb938f6613c4dae203ed64bcb422cfd17fdc`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79a60cde5c615fafe909e8e5e02d334b97acdcb7527a5d672829476150abeae7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5109996849003ca5c493d16b712f5637cde0ad3528c232ed1cebbe59cceedebf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b35ecc03474b6f60e7c99dde653a91ccb1a63505643a9d7d38f0e4997bdd116`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `285cfe5526cc62605aeec41516402d5a590bf6967546d9b630edc643fd825f6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `626e3d8c76b5eac7c33aa72f91354768e0759d51db6b71262821b38c80552eaf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c39756c3bba9bb4b96cf73933d1102cce92d59b7236428885a2d93c5d806324a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0249d2d1424eb4d04c8951b3e97ea65850669706f8ae2fd946df12ac3692d816`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81d9a7816e2a21b21b91dab9a0c3f442872f1b33f94725628128c55cd0439a62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab5dbc9038b9ea1be4a94c9654143d647157981581370ad15a9451b5c3b8f9bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96c6d8b024da15ca7a87b55c574a07165b1ff8a2d5901baf14d1a6aced6e111a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a13bdd7ac226176fb53ad98512215158b9cf7612ea5db6a9f5cad78d22ef488`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f522778b6f3bb48e8b3c500a29e3d4c81abb14f57cf9f2fd39dccd19f0a86ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c03c4492edf366622a280f9a670cf8fe912b536c68007fe6dde41b8ec7e2e96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b7b4878a4071f0bf6d61ae6511282e55d6dbeced255443509abf74609cef4c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da1211d59aba0b1bcabac0bc25fc39df130471eee174881c914afb0cd5c3d010`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c199fa7c1597b54e71e5fcef05acee1c7656a5f38bfe3555be0b1de256592ade`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d040da3de89fa63855026e5135e6d0c24a02c85a2a53aedc4e109fb7dfd5628e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a117e1e9a4db7845b5ec7be821650bc68526673dc7e97a698cddcf6727161109`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae31ac8d29f3882925bb9ca358a4e0ea0ad194e58f96e11a42c64781e512d900`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55d8fcc89b7541fddf71c19dccf5de57602c091f384cbdd0a31715bb0511013a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2324709d5cae7f71f239b7f65e735d84e93370943ba3fce097a6d5ea33b90ca9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e87646ccbcc88af90fe3911a11d0cae75115bff423671c483f5ffa554b973342`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82ebd40bdf98abb634e352d64411af9830d5f0e80e4ec615b9cd363777625510`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `697d9aafd092adec4d2adac36e6d5bd620c4b7263facc9c11af3398a75fc8ac6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2475f740f05203370d8721af11f055784e45a98f046e9247732eb792d6e9d1ec`.

I checked evidence commit `d3b9e83` against Go 1.27.0 `net/netip/netip.go`. The padded hexadecimal helper passes all four digits to a single append. With two available bytes its abff result detaches and leaves both old spare bytes intact. At exact fit it updates all four positions, and input 10 checks the leading zero padding. The model preserves raw digit contents and agrees on whether the returned slice aliases the original backing.

I ran `go run ./difftest/net/netip/text-digits` to replay 327,683 rows per declaration on pinned native darwin/arm64 and compiled Lean. The corpus exhausts every uint16 and spare capacity from zero through four, with the low byte used for decimal, plus three nil fixtures. Five independent literal fixtures also passed with `go run ./difftest/net/netip/text-digits/review`. They distinguish single-stage and digit-by-digit writes and check exact fit, zero prefix length, nonnil empty backing and nil backing. Allocator-dependent growth capacity and resource failures are outside scope. [Independent control](../../../../difftest/net/netip/text-digits/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source writes four padded digits in one append. Splitting the write or removing leading zeroes failed the control. The differential replay agreed on 327,683 exhaustive numeric and buffer-capacity rows on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `5ef51762938d53e0fd88f88ff9f01aa9b5ae372976c93d02aad4af268f9f49cd`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
