# Independent review of `net/netip.uint128.xor`

**Verdict: FAITHFUL**

Evidence SHA-256: `6af3ac3eb05d7bed08a10c8f62b5db37ff7782bda32ad4ba1e66a4093d2b3f6f`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83488d9c3d892b15150340d26d38b5451f2c4b25e6ee6e0cdc686f5ba40c0ddb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27dae9f43ddaf3db2f59f4a54f1af957b2ac86ed031072da10539bc8662391e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02992bbd138e7bcaceabba212c4283dcbd8612814a3b9d04dfbf1312fd056b54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25e5cff4cf57c101da57b069bfd8d90f8e7d66f6cb618a0f0d9aec3d4b48b469`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55a075e77cce88008cc2bac046b8741c51b94b7038409b8b27243a9be92dfe68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `808c1298f6e23b69ab479ad00fb4cc4155562c7eef1ceb2ad114ebe386750df3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf9e52119080c8d9071d6b23dbe937ff48c2a08dbbcf5989d229a714182e404a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9c0a574a3183e8733043c0080274454327ee24cdaf081103c0116cb9f5a2118`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd53f962e07a430c9bcfcf831256e0e94b484735d419d7a20368cb7f8fcadf79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b7f61e8a2414cecc48c6ccbdcec54ed6bf3af8920836fa3238abf5f613a4998`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc765feb632b507b1505f4a04732e0b454cb5df5fc8c5fb690a1fa377e61aa44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e6a922a2e8080e516cd5b37629105b8f47b6810ffc9269767085a3693531657`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbc8ec778e75d5a2e271e862f6231f9d03575a3db4a3e3d5009b36b259d8347f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7df3936ab0089667b3cf780870361d89aa041f39a5ad31271c0d68c8073a7686`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af836635446ea0f6b5fea9634001cb21f5b4d2f35093d70bc66597b6f8306b53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca4cebf1d63a6911a2ab7286283f9e22276edae87d3589b42c55301c99106d35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9712e6071e4dccaa10b2fe616121c4cee8c74153d4a32a98364e99cf9be8faf7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1668db11b1a2215d3dddbe83ae6cd7e0ff4beb426ff3fbda20ba0006276eddd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d4e1ec65f67b4afd154d49c6180d8005509c67497884c25ffa69ad55563052a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40c0643785e59c7cc6f55cf2b8bbd883e7d4956fd6c1170ac9009cf1f3d3a3b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e81b01853e5deaaea558b5088ea3ef208f1876a19c02ec5ae19d59dd79f7d72d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6391ba9eb880bb8548d3c912b710ae202cf378d062213b7bf8172547cbbaded4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb58256a9f1c70aaf04fa95e63a928c5a486569d88c9a8b00744da56943778d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfc980703abf97900e361b60e9256e234aa2baf3717a82c81f7c2af4d1455fca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc570c22557c520d121c16034aa07489110624b7ef14c8e3a180d67603ec2903`.

I checked evidence commit `ab8244f` against Go 1.27.0 `net/netip/uint128.go`. XOR is applied to corresponding limbs. Overlapping one bits in the high limb reject accidental OR.

I ran `go run ./difftest/net/netip/uint128` on darwin/arm64 and reproduced 1,796 boundaries and 20,000 cases per seed 17, 2718 and 65537. The compiled Lean and direct pinned private Go observations agreed with the arbitrary-precision reference. Five separate literal fixtures passed both engines with `go run ./difftest/net/netip/uint128/review`, with eleven fixed mutation checks across the group. The scope records panic classification and direct field-address behavior where applicable. Exact runtime fault text and concurrent unsafe access are outside scope. [Independent control](../../../../difftest/net/netip/uint128/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. Both source limbs use exclusive OR. Substituting ordinary OR failed the control where high-word bits overlap. The differential replay agreed on 1,796 fixed rows and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `e9541cd04074cb143c41d585078dea8146726d8da08a9d21d5f8db8fd8f310ab`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
