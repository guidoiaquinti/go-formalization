# Independent review of `time.leadingInt`

**Verdict: FAITHFUL**

Reviewed author tip `211ea0b` against Go 1.27.0 `src/time/format.go`. Consumes decimal digits, accepts exactly 2^63, and rejects larger magnitude with the native sentinel and nil byte-slice remainder. A missing digit prefix is a successful zero that consumes nothing.

Pinned Go and Lean matched 32,256 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven independent literal cases passed. The control detected rejecting exactly 2^63 in 1 cases. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/parse-components/review` after building `godiff-time-parse-components`.

Scope covers raw string and slice values for generic helpers and the native signed word for conversion. Native checks exact sentinels and result bytes, with panic payload and slice backing outside scope.

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ParseComponents.lean) · [Comparison](../../../difftest/time/parse-components/check.go)

Evidence SHA-256: `8a98211f80e2c690c3f19efa08bb85239ae602f64fae33363764b9037632801c`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94dde86a38381707e35471852136754c49aa5fb0794db89df5a3c1d03f157e89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b894e023975eb09c88adfd58cf28c7a4aae7782c99ec5b770f0e4aecae7b97ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7063809de0144c6ef1cc56a3c785241ff3d0274305e53248ebb20d281d91ed99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `196954c01794a5ec641942394791fc07b85838c9530afa93f10babb21776eab0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95cf61b0a945d1062b71251e80bbefd6b28e9e305e21a0054141527b29b9938a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7078204849c48b538b23d4302a169eb28b8337856cf69c8e38d88e32c1b04f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f450bf14e5fa476b26830efbc4f2624900ab1fac2f132c2ab3718b8248c7118`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b674fe7256fd2eba7e24533976a9c091d2b1763ffff0845c179aa7f5b5f2c37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7d2c05b3d476439c88e34ee9f128743e6119ce36e2c99b1389b070a8e325cd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a67ccd2127cb0eb5f3c5e6e13b05897618c2c3b3c31515d03af4dbb2265f6dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `747cd54a527c38bec058b8b3f8e916357acc4a6030fb7d1a2d789e5bfb4c2dac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5179a2e1a4f2f77127f2311c258fe14673fd60b140c2d1d4054692e6596e4f5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af26c8df7eca12fc05f37ab62db3ac1b74628a6d44e1e1b88d400ea6ff914ec6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0103df28ba8fbbb6955e008f7d973323fbb92289c5d4d7c26e47e8f1f8e996e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0404efb39e7143b7e9b1e557753dbaeb877b5b9e8ca95babcd74a8f58b83dc6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4db765a2dee2c272d9e2c24fb2c0aeafbf2e5e46b6b244f051b87606f5a081b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f3672f12ebd957ede2a6f275f1d31e48578af398f6eee7297ca7e0adcbf198c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4876b5ba65708c09e6424f83ab0665f4a05c509c97e80e822bbf3bb08a676904`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af3a14e265650584265a0febab190d51bd182c66168c091ec59f5607e6f09092`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11e7ccc25a7cc003f5617d270040dc1e4f4518f59bc0dc72abd201b999bfb476`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30ede937bb295d26c12d8a88697332b987d4e4c6e92b84b7318a3e9302ae9761`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e833db37e853da343119be310866823119b0f8fe6843521cf7958a795890a94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80be0ddc4dc447215be765e629b201ab4ef8af3215d69c2fdeb462ea7d35f56a`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model stops at the first nondigit, retains the exact suffix, accepts magnitude 2^63 and rejects the next value. A stricter rejection at the exact limit failed the control. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 32,256 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `d5acab0ddc554341d34866e4704ecab189c9120e10be1654df31ccf2a22bb873`.
