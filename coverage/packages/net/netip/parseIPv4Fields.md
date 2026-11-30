# Independent review of `net/netip.parseIPv4Fields`

**Verdict: FAITHFUL**

Evidence SHA-256: `aa872399c103a4dc5601c6f7771735276ddf4c4aacbf302dcc784e6238c62a49`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c04b7582e211e328d32d56a972094aeacf873071d235e9a0b34f1c19f325418`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40fa683aab036a5b4273e96a1096a6303598f9e4a8d38b7317425e2685b2c563`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c947490d7eb6a99500c74ffb34098297060e431c7c115f3db7fc7ae49c908cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `703c7b35ee3bd974dd45d8de991e637e6fd7e50ffc2dbeebda746a0b31f354be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf72671d5ea86faa3f13ffa163bf5fab930b7b8db8edeb9c23d42e41963281ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1528ecd83547ba05e2b075996d08decc859dc8151307c0843befffc0c8dc3c2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa5ee0bf411b6876ab58a5e660002a6b0b230457fa1b44a68987f335a18d29dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5bf28ff3357918d649f973efa838b89f98073f10ec4085914ae687bdca527dbd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac2fc62e2ef51cf6bcd0cc403f0f62bb3c8caa85ebf43245120f5c828a9d7014`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1be4961a194fbe1ee2fe088b94196d56546dc4169c52453ac82913795d28d78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `412cf2744372b9d0cf336929780e1949517e523cfdca46a0b315e712946834b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6cf979527f692391671340c5fd9fe1eed818e1325b98c53c73a1275fbae5796`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5393e5a37bdb231281f8fda214ed03cf42482343e4d690530c6076105824051b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25a31cb888ec6c1771b922959bee26bfe3846688e1e0b24169129c45c107eb33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ac6def890ef993a2a223a50442891d06a42b1afbfba89ed509d9b68573853b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bd3820cc86039d51f592fa2772005019f360970e7bb59878467e26c4fbb62d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3118a7e904ec31752dcf4b30b225387dfced9c1cbbb6925011fb9a80317b141b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f74d05a03c980c40f05f83360dc38b65b393f649ae37ed5d648c039886927633`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7026144a3d7211933ab641ae0bfafce1229c52af824dd6c1a4da9e57f0190d5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `548d801a6b1b56fededc79bdd29238aed9cc96d63d67096e497b40045bc71bff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c31e9b382890606bff0ad3dd3db976cef6eef5c67b9138eec5fb6118a8b64fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4318447faaa457cfc28a18e84b41352bb128868edb473ce435933f8e27f6153`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5098fc272d46d9ddc069033f0b9bf46ef5499ad7532fc3f2dbe82b9b15e1320e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6583007e73836e740b15210e657cc3d9062d1527e41879530ca58b69212fd38b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a56bff8ca8863a961f7af9ba21ec90cc10b601219275c89f0fd89036190610b1`.

I reviewed evidence commit `7f43d9f` against Go 1.27.0 `src/net/netip/netip.go`. The source parses the selected byte subrange but retains the original input in the structured error. The control verifies two completed field writes, untouched remaining bytes and an offending suffix clipped to the selected range.

Pinned native Go and Lean agreed on 1,227 fixed rows and 20,000 sampled rows each for seeds 17, 2718 and 65537 on darwin/arm64 with `go run ./difftest/net/netip/parse-fields`. Eight independent rows passed with `go run ./difftest/net/netip/parse-fields/review` and detected seven wrong outcomes across the group. The scoped kernel audit passed. Field parsing uses valid subrange indices and four-byte destinations. The split model covers structure. Later address and port validation and rendered IPv4 diagnostics are outside scope. [Independent control](../../../../difftest/net/netip/parse-fields/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source parses only the selected byte window, retaining writes to earlier fields on failure. Extending the diagnostic beyond the selected window failed the control. The differential replay agreed on 1,227 fixed rows and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `a648c95fc37b50486b0ce986b191a6d3b803bde7fab1470cad790010001597b6`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
