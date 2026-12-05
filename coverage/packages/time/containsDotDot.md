# Independent review of `time.containsDotDot`

**Verdict: FAITHFUL**

Reviewed author commit `b6f7aa5` against pinned Go 1.27.0. The fixtures distinguish one period, separated periods, an interior adjacent pair and a trailing run of periods. Both scoped Lean theorems passed the axiom audit.

Pinned Go and compiled Lean agree on 1,028 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven independent literal fixtures reject seven incorrect desktop observations. Evidence concerns in-memory strings. The zone source suffix claim uses the non-iOS and non-Android variant.

Run the [reviewer control](../../../difftest/time/zone-source/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/zone-source/review`.
## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ZoneSource.lean) · [Comparison](../../../difftest/time/zone-source/check.go)

Evidence SHA-256: `808e8a7aec48dd2ba147d69a79773a12d2408c83ee0b15815a35c7d7be31da59`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43ad895154e10e8cc0fa239acd38fc5a7be016ea7aa5aecd831c2340c8908f07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a6525ecba78e6556836ada759ecfd88f6ef94858f0b76e3173f49bbc56ceed8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e02692d8e3e3faa777ba87a721c2266e8b915b321b7d6253dcc9096d669b9cdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ed9547c40f836ce1dfd593c7bd8cd05ae5f64836a04ca2cfb1da1a9d470e164`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69b972e968dc5f1179e179cadbfb7649b6924a22e3ce5de67bcff765a4447fe2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a32eb544559b25abae02dccb02c466eefbf20da900641bcde3334a19ba680789`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42b052080d2e8731171ace5e1f523026a226be4fc55bf136a69da9a51aa400c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d80e90f65b8cce393145c44dff836ec92e34e8fd355eccfabeff8c964203e068`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11d1bcc646f3aabbb53e910ee73f260da2ed992f506286f4cc0ab9c759e8613d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `002fda9a1db360328e9b44dd84eeca057392ed2f1bbd8ba49947fbeb11539699`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5837892646d2538e31af9c1c71b0f3c2169c7844f6afade01f6b54e99129508b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4634686a2d2115a8608ca308683f55417348f8639a915be7f1cbe11d1c5559a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f21260c8a8d1c3a9990dd367cc6316a18eca9df4e4b77bfd74e12f63ab0ca70e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97e54f3ee5f27470e8743162b3b6acc7e54c9a99dd2a439af19a975b1f185ede`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5581d9824d5db351ed211d7d4dc7749700fae7a28e4ddd02dc71d6ddba5b056`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The predicate searches for two adjacent period bytes without path normalization or segment boundaries. The independent control rejects classifying a lone period or separated periods as a match. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 1,028 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `30a86158dafc527ae790f93ee9e40f8580ad94484bb04f50ae9678f2f53b924a`.
