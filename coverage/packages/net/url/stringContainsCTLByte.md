# Independent review of `net/url.stringContainsCTLByte`

**Verdict: FAITHFUL**

Evidence SHA-256: `843ac7d5680ab043eabdf78c6ac8d30c383861c4191a63bf74a030bdb2dcce1a`

The byte loop rejects C0 and DEL regardless of how bytes might decode. Lean uses the same raw range, and the differential compares representative high bytes.

The current replay passed 66,608 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 11 fixed reviewer fixtures passed against Go and Lean. Missing DEL or treating a high byte as control failed the literal checks.

Previous fingerprint `92d1589f724a6db54a51b2dcdf69712fc1ae8a185406473c04da9e63647aad2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6620e6c92e31aac32170bf0f52c38afaf8f25323be7b87ecee4a6d0dbeaf4b6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d59624e44624193d2556d6c463e451397710683a44c8602c44f9661f5ac1d13d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `278a7a5a1d37dcf90d197f7dd9d4da185b532ce787a24ae89eb910cd5ff8b608`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df35ab6f5e3ef34ac85e178017cf5abd15d4a44d53753ca50c033fe47769f451`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8339eee29308da5ffc7369a4bf8053b37fc13bd3d582c641108257c7a0af9bdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e33aed3f78e903a1f26fd533e373c4237bf6e37099cddd69a948b25174408671`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4e3e85102f070ba696e61f02409ffd4806edbfd2e9696f887c4d7f83d789c94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8030070a0635edd1cca917ddc39c95ff349ae87168da5b4261d269516d0aed4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0f36fa837fd4dd4f7cef637ae01c21961469fe0fcc00f37e5f6d64dced5a795`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bfc81036152cfd21f8a0edc49b2aaf1ae6afb714f620b9471776369422b927ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4b9b563b3c0395df3ac0c46177e77dab3c9a8a9e3af9f89517796c4946ed846`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb4e3a16d3a274c380116c33543b9868583cac551ea45efd8d3f2f05c570b576`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9db9b049197865da018a826272ee6acbe9f042225348dd878ff213f6ba4dbe9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e46dcc1ad76965237e259d95158e0cd874ad39bdf52e567360ea0145377c755`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5de200796f27ce106fb573bafdf24807b90f66424a5277288d11348bd8c61108`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f4c7fbe76f650d9a67dbb5afc77ad92b676eaa59bb97955bc778ddb43ae5e05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c1434f2f31777f04e20d538b42099f5d42339701cbb30de12b2ad8a49bdf777`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5519d69a004b640e91fe3a66cb6acaeda7394b97391e30cb0dcc788ded0d712`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `115f9f4d17685c4f858ad493bdbf1761b518cfc24838088d3814bb1294fabdfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab5383ed24a0407e7d71e991bb74ee844db72a3d728704354a2951205762c5bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0182745dd197705a0c11fcf06d7e4132367210a9c4a0a6407009caabfa3dbc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4630e589237aba1f2fedfb29d817dcf76e802f67ac0dfe0cd076766c5cad4a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ad9b87f64bbb53c035b608fbd1e23c0abb08220e23de45e0d84dd0f8282c854`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `649d95270eab444c10e897e7c0dc230349ea7be7d98a2ff623d02400e0f1a8f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8935714bc6cf1353cd49ff9594a1f51cbb8b82d212b59ceeb82e457fc147fe39`.

Flags C0 and DEL, while raw 0x80 and 0xFF pass. Independent controls cover NUL, DEL and malformed UTF-8 without classifying high bytes as control bytes. Pinned native Go 1.27.0 and Lean agreed on 126,608 author inputs, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Net/Url/Lexical.lean) · [Comparison](../../../difftest/net/url/lexical/check.go)

The independent replay, `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/net/url/lexical/review`, passed 11 native and Lean fixtures and rejected 12 altered outcomes across the group. The scope uses feasible raw byte strings and excludes allocation and concurrency. [Reviewer control](../../../difftest/net/url/lexical/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
