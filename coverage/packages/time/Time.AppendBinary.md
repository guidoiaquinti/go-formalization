# Independent review of `time.Time.AppendBinary`

**Verdict: FAITHFUL**

Reviewed author commit `b42b924` against pinned Go 1.27.0. A 15-byte backing buffer and a version-2 record require the first 15 bytes to be written in place before the final second-offset byte reallocates. A reserved minute offset leaves the original buffer unchanged.

Pinned Go and Lean passed 2,048 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven independent literal fixtures reject ten incorrect observations. The decoder scope uses ordinary valid records and malformed headers. The Local fixture uses a fixed offset, and allocation growth capacity is outside scope.

Run the [reviewer control](../../../difftest/time/binary-format/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/binary-format/review`.
## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/BinaryFormat.lean) · [Comparison](../../../difftest/time/binary-format/check.go)

Evidence SHA-256: `a85c06b4e9029bbf8a22aba87f2e1873d5434cc46012e518b18b6e09b723cac2`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b125a89b473cede437b202cfeb2e71573a1601dc1ae32a973509b7c5add0d87a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6f829e9dcca60ac01634e99eb7b101e806e1e94273e08f3f466ac2870987221`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c43f4cd04bbf81eac7da76147ef54742b13663de2b2a1c0ef6d864b97ab1be4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca0aeca9d8470d6f6a5fd03fb81fdfc2924f56f62a3c2b531ebc8c3193b7cc79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `643c48d3084a567e3dfb2b04ef8a8d5245ec3627b62e599ffd7fa94072f1833a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `517178681b882ed740258974a76ff054db5f32aa768c6d1fefdfe4824e2b7102`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ca55ea3c06c5c4622c98a901f08a1594f01265b33e29718f054c0c493f0ef8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d36277570beb34778a1b52d07020570b9f56c6e9ec3f7e0a4326b7123584f10`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1256a0e57721789fa6b448093189b08592edfbcb00a04a9ae4b04c39939f46fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e4b2336c85d2b5a3d5a86116635791d438742a14e45bb11b2fa9b4585ff1406`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d5ec4a6aeaba60d260e9074135179dbbfd79b128f43d53e8433873e8663dc2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4d1d7508b622e64f437138ef96cc03c78d12aeeaec87587d1ec76883ce3d158`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b53ee7716e395a22628193ff58cc57c131d39e5dc7702799f1100675693787c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8e22240e93378dc641f5df8d7ba80f0145be76bd0706cce17332ec8951dce4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dac2fad091e65534ed989d8faf2758f5669c03f7039f6344805e42a2fad562c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e071cf8e525452d105d90a6b23b720324558c6e18827b005c19ddb883418d58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7eabd317ec35b9a0a306e2020bda1c407f60cc60b142546f4b0b86b7bd6c0832`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19d3aadcfdc73123681077e7b5e5b0fb918cabda6b6c78ed0e7e3b5d6f240d5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e2f271276375f205ae157f4b2c9f0dd03e90baad3bfa5ad5985931d30776857`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5aea790d2c9477d097695fcf9044ebd7140dc37ea7eb6894603bde975deb5066`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95c85c090f45ade7b363eb7d4f367172f69021e936f301ffb58592fe797a43d3`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The encoder selects version 2 for a subminute offset, reserves offset minute minus one for UTC, and leaves the caller buffer unchanged when the offset is rejected. The literal controls check byte order, signed remainder, and retained prefix. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,048 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `7d3a9935f782c4ca2d7ff28ad6a8e7f124581a9e97137803fb9384d2958f82a0`.
