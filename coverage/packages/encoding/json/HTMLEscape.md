# Independent review of `encoding/json.HTMLEscape`

**Verdict: FAITHFUL**

Evidence SHA-256: `58dc8932ccc722ab58fb08c072c6e4e3e53076018b5133a1dfa07e2535fe1385`

The wrapper appends the transformed bytes to the visible buffer prefix and preserves the prefix even when growth is required. The sampled scope projects visible data and nil-receiver panic.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 67,056 rows using seeds 17, 2718 and 65537. Eight fixed paired controls passed and rejected six altered outcomes.

Previous fingerprint `c8d7f85616bb4ded7776f716d37816958579d0615a779fdd3c8f79a3c8424184`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ee5187ca916ee7bcd4c61487b9824682a837fdb8ebaf87c2e67bc903bc878f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dff39a733a4446c98dd5744f49c62b87e974e470d890c466b4bd6cec0df47c52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1474b9a5ab966c427ca64482649be50b440d44d122c123d7f983487830f84a41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03aaf56be08b68b17eaf51f644a2de468b22fd3a47e355c29751c70715836675`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d6d370c50f90d0b4b9b55c1eee7b7b218858bcc17cc8eddfdded49bf13b5e4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8cccc05dbcfa9fba34eaf68b1b1ce08247f8a352af816f16cf067aa8db6db68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ca482c8af339e98a67d0ab95ffd169ae1383ad0084bc00fc8ba9e107678fda5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae7b6225a4373ed173eeb8115fdf364337b4cd72d9e7d76c98da8f7fc0fbb484`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d9ad2ec01bc5989af0b564e6b0178f0c75aa89bf69e2457b6be9aaac3946d3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56b746619563e0a0e98d5269724c51e04182d3f7de78c4611c8f3b53d8fb14e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ed999c33916f175061675cc0fd3e44bbd084eee4a5edfe95d9c11e38ecadb43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b210d02e691caf5b22b0cf0ce82294960909cb4d8ee9dce62b117c799ad3f26a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ce8c506f04613e348efe6ddeaaceb9a968bae8f7427918047daed797896f9a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98b487d78b727f1303511d0dc0b101dc8d6e98faef5f41d138bac91fa4aade2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16a20d322a2df989057737559fd96d871a4ae9fdf8a9e9ef5bbe2015dd83bbc9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12dbfbc4b47f8307e5750031f37c2d606e0b7b50053ef9b3692825e40c8ab319`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `004eebbfac48ff2a18c9ce45d4504af9cf686f799232032e7a5692f1fe677ef1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b764b0d10e6a3d9a8f436f07f98a506822c88edeea2bbbd88c6175d0b1ffaa9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fae169fb1dc529e034aecdd70bf7b0ee19d7984dfaba39103a27c7e40429545e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `238fddb7e7b659d78a5104dabc5acf523846bdca2b3f5dcd7e6616a2aecd2f87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6adbca28e547769886de99c71af29670ad061434fffdaccb6e111585d34c678e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b8cb9cfc880f21e65781a1660c7e03301a4e8501329186cfdfbeed7e8bd86bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb7f5fdb03f15d84fa62008c9cbb4d26799232f480c0f326c2f2867432bfcb16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e07c659569e44d10c589eb4e7c858b6db09b37aa8dd19823ceacb7846ea41f3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e793114b3bef83e591600ef33d2c4f2805821da55408ae084b0c3589bac6860`.

The public function appends to the existing visible prefix and faults on a nil buffer. It emits lowercase escape sequences for the targeted ASCII bytes and UTF-8 separators, copying other bytes unchanged. The review does not model buffer offset or internal storage effects. The pinned default Go 1.27.0 profile passed 67,056 author cases, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Encoding/Json/HtmlEscape.lean) · [Comparison](../../../difftest/encoding/json/html-escape/check.go)

The independent command `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/encoding/json/html-escape/review` matched eight native and Lean fixtures and rejected six altered outcomes. The fixtures distinguish exact UTF-8 separator byte sequences and preserve pre-escaped, ordinary and malformed bytes. Source and destination are disjoint. The alternate legacy build and allocator behavior remain outside review scope. [Reviewer control](../../../difftest/encoding/json/html-escape/review/main.go)
