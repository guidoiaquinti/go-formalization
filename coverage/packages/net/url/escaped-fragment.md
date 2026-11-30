# Independent review of `net/url.URL.EscapedFragment`

**Verdict: FAITHFUL**

Evidence SHA-256: `b495010fc6ce81ab4685bdeaab5ec6bc9a230363cd0deef55b29187098e081fb`

Canonical fragment escaping leaves a literal question mark. The fixed question-mark fixture rejects using canonical path rules for the fragment.

The Go 1.27.0 darwin/arm64 and Lean comparison passed 126,336 cases, including 20,000 samples at each of seeds 17, 2718 and 65537. The family control passed 8 fixed Go and Lean fixtures and rejected 5 mutations.

Previous fingerprint `a7bed537cd67e8dfea01a6abc656fc6a8df627cbdee060beeca0f9c5b318398d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11f63c71122c6e981d674d9cb873ce43166ce633c79372c4ef20a24d8b5a8185`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34ad49374921023f44ffdb8ae5205ae87b1038099d182f69c8b640a248005959`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13cf7e8c5479cc2e0dfb69b1569715867a752a444ceb8042fbe387d0c9d9f630`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2362bb717da8e0b538750aa7a204d49bee6e2f1d17965f95ff0634afd7bebe33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d583045d3f29477271aa8ff73eebd724b425d546ec3f10615c7f7f190dd42e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5dca9dc1ef3bcaaa914cecfe14fe942c64e3f982511783de94ed81f57a7ac164`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15b5820d5afd2c8b0d0de33bf39c9f8e79a05433a3eeaf5c1139ceb8927413b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc62be939309612b03fc6e511756c94fb00a2d664eda14f9f706e1d3eaac773a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5564428aa169b12b1268b8f9eee811adc9ef0af89b90a14dc30d32e7dbd55527`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25096d01172e4b7d45940d08339d90072557dfe81ce6f409794731bc629bc29c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4cb29fb73650201f5953c6b16ee7d33c7c03515a7b0dd4818d386dc4e1203e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e7e1190920b8a9dc5333efc8131a97ee06c233307f0fb3a03788a6d41229c69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b786fe60b5d1c62a3919bac344b7f3bd9761a105ec040629e73233890e469900`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5843c3bd8c2b3877476aadc3850a8b7a967015ce1c7e35305345d9e94935aec8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35d3165dfc290ef3a8dee6a220ee89944a642401bcb0823c0b4628b58f00f2b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a768f1b8c47f1494b1752b6acfe5591ac25e1d41eefdb41e1e6a1d4384ef24d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20418020eea5273b471016a7d1f4ad16209dc69804626633e304abb0f0d5bee9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3563767c04147f59485123f1968705324055fc4c29b950dc25f83744cbbe318`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95cca72af7ebb0ce308407f836ec8c67ca6b662af0203cbf749ec3f9a51ed9c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55c1446c1680f4c83704aedd1db8fd25ecc572933467bfd9b485c6bd4260d5b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e307df0ff54fd3654cfe23e6455bd4d57f8d0eaeef2b4a9ddfe19495deea1bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d35180c8dd3d48be2724580f5f5dc5de23bc5ba2b5624b237a7511ecad5ceb27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40ba5dcd2dad21e1784758ce288833bb4e08159d944242837220316b5a49645b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af935fb97464b6b05fa867b00779d261669ccc3d2f8f511366dab6fa089082ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24f5aed7053dc6fd4c136fadac5a63737ce594071b0b9ede4ef5c81ad3db6fac`.

Reviewed author commit `3f4c447` against pinned Go 1.27.0 `src/net/url/url.go:750–759`. The raw hint must survive both byte validation and decoded-byte equality. The fragment rules permit the literal question mark in the chosen fixture. Malformed escapes and mismatched hints fall back.

Eight literal fixtures passed against the pinned native entries and compiled Lean. They include arbitrary raw octets, canonical and alternative spellings, malformed escapes and nil receivers. Accepting successfully unescaped hints without comparing decoded values changed one fixture. Replay using `GOTOOLCHAIN=go1.27.0 go run ./difftest/net/url/path-fragment/review` from the repository root.

The author replay passed 66,336 boundaries and 60,000 sampled cases at seeds 17, 2718, and 65537. Concurrency, string storage layout, and allocation failure remain outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
