# Independent review of `net/url.Userinfo.Username`

**Verdict: FAITHFUL**

Evidence SHA-256: `ccaf403dc2ec432086240493b8cbe8cb98c9ddb5ed5ab12e3640417d0161ebc2`

The method returns empty on a nil receiver and otherwise the original username bytes. Lean and the native test both preserve raw input.

The current replay passed 66,043 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 7 fixed reviewer fixtures passed against Go and Lean. A supplemental Go check rejected returning the escaped username instead of the raw bytes.

Previous fingerprint `a3ee3c6c0293896a4609baf6a7f45b00f60b5a492daee2596fb482e4a77c89b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b03dbc31f6c0d376d9260e69fff16803d0943720d75275b43801c15e49d5316`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63e55b8ea748e6eace7c3f91afc00bf4795b7d3a87d94408916e53b50ce2603f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e6021f2c21c12dcd5a5afe621abce1086aafe890c1e7f271e7b5610841ae738`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efc550f681b723b50a9571a1fd9cc0ca9e3c044064945830324dec26c9f5a149`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9837258fea8a5401ce2c137f95dc2a3c64c3402819ce1c15efa370d1af2bc97b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `584c4f21529675b1ec7b74d1ed34265b8cc900e04a00fe57530ec4778517a87b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e98b73960cf46b7e78d0df1682fefe0f9fd46a70da6d335b9e56462887107c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16ed77a72612c25d7744b7a99d9e5b1f946f94628a2f3d65ce9d6e8324690f70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `427acd441478775f52e1c7e056ef67774a3b0fd71f23c8229cc8e196be75547e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47d095d6e771a1c9f94f83f6c72d2158c1f10e9396a5ac457857093e84e9106a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd16adbd13efe3d28b215da97f3f1800116e65fff8f6aed45bb0b9612b9842a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0de5c832acd44fb451ad6e546f3e052e4f63b35f58e037c32707e22a739dc03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18faf974947197d5fb44778f0e7c8fbf3f9d20067c45938daac0f444d46b6f16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c16d76c79c344dab336e18604a5c37fb4575d7a49199a00b9cf1edcaa6ff838`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f417c29efa418c12de02ab506e6e6e917855556aed7399eaec90f6e5ce7d96c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b77e2ad802fbeb3a87e0b53149d0b6116dafcf41841474414a0bf8b81411fe9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7bdf592ff46d1da41c00bd5e8fed899192298b353a8c4108bdc6fa7aa8f82c96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a33a92f86a31d05b50de42024678cf1264db01d307664b44777600f3d83ff67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a57cadeee5422722a21004034f4d264943dd4bd4d2df1e2478370052080033a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90e6b8e1b28e25566fd374f6071517f59970e2af7830c5cea385428bdbf4d74c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `593d1f74ef28aa6a653af444efe5390104eb0d8b66e75070ee61289acc461079`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3712dc1e061c1ef40829c890103b378f9e1b67d9514a424ba7949302bd546c33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0892953209d9e624f820fc9eb850580b7b9ec5fb1fe8834837f061a3d51c91f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `406652fbdc9cd1d7552e26fad715755632575fdd882799d367b19e39f8af5f51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1db7bed152de22140d1089140007778917b013847a0d1fc135a8a743e688edc2`.

Reads the stored username bytes independently of the password and its presence flag. A nil receiver returns the empty string. Pinned native Go and Lean agreed on all 126,043 author rows, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Net/Url/Userinfo.lean) · [Comparison](../../../difftest/net/url/userinfo/check.go)

Seven independent native and Lean cases passed and rejected seven altered observations in the shared evidence. The registered scope uses feasible raw strings, with constructor-reachable, nil and synthetic receiver states as applicable. [Reviewer control](../../../difftest/net/url/userinfo/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
