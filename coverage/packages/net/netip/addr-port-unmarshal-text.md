# Independent review of `net/netip.AddrPort.UnmarshalText`

**Verdict: FAITHFUL**

Reviewed author commit `752e268` against Go 1.27.0 `src/net/netip/netip.go`. Clears existing receiver state on ordinary parse failure and with successful empty input. Nonempty success stores the exact endpoint. The control distinguishes empty-success clearing from returning the parser error.

Pinned Go and Lean matched 574 fixed rows and 60,000 sampled rows using seeds 17, 2718 and 65537. Nine independent literal fixtures matched both. Eight altered outputs disagreed once each, and two separate Lean rows exercised 32- and 64-bit prefix conversion. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/net/netip/parse-endpoint/review` after building `godiff-netip-parse-endpoint`.

Failure comparison uses structured categories. Successful values compare family, bytes, raw zone and numeric field. Receiver checks use nonnil destinations.

Evidence SHA-256: `41a0336124d48b46f4eec87d9cf5b73b67bea13542ed1c1517cafa29d73027bc`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a567d1cee3c42bf2b5604134de3c6f9e57c6f14813b76d8e84df1aed2f4717d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d82dab9d5312de90c5f1a577454e42f7080f587a42ee3237f65169f50b7ea95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e4fb09295f67aa79b4f3e6d9fd2d82484874ac0a4d7354d79451964629813fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68622348101193951007c947af73e1be64e16d261f351a55deb044606c0700bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c18cbef36e11dcd5d2db09ca440972ee4a5928d61087f0c0176624c07c0093d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23f84bb4f74dd8774cc98a053ec04abc7aa30d3a7f3e7a4f156fb19222c43f7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e5c865893fe2f7f3705ceb933e04418b0b3f278410ce275024240b9fe0d1064`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62223111f13ee9fbfb517a42edb06c3aa3b50177d387df850adff6a2935676e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63ed07d8fbc93fc41dd163f2f922d416e86001ec8076278f674d30821fc61b7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22a12217db95ad04d8ec66a6e89e187083b656ee79c09fd8b99992e1a46842f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `971f5ad35e4dceed2b41c2963887002e4472ae7ada13e30104c58b31e0d313ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71284c660d06f0ff6a6d597cc0a6d6e9605ad0e61290d4767406db07d76a5953`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31f2fe5b730de51178af3add67a0927a9f8baa8c760fe207d911a49156146a5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `468291eba4201d77276b35e71db9b0df4d898014a4b09c7ae3a54a57df0af280`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `283476ed49b70f62d9f982b7a233678a2eb16ddd974f5dc5bf239eb6ca74af14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b2aa18ffdb6c791c5aeb7b3f80b2d0fbf1e63942339e52387dd2ee8f4fef54d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04783eaba31ffbaebedc2e21bf0e91bf6ccfaa7602c6fb0f4e53f45e5f2a4cde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbab46064556b4ea686a3dafe8dda6fe90a7f20684a7e71dfc9a37f6ca4e1813`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a48d82828f4f356fb1e102880fc6f59627bd35495c8fe4d00e21979efc52523a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a257307a3d73bd7959d874a728eb4e4471c77e5f2b71904a1f0cdcc5bf4fd449`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ff17126e8b1720f760ff454e934b9b8e71ae0fb7947d8a6aed1dd3f7835616c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `446e640371e0504b2af0ce4fbeace738ac3f064479ea93f0bfdfb08e78df0f85`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95682a6998597fd7de8265f1318b2ee86fe6bfe4f106236e9ba0a0b0a93577e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4cb4fa6dd43912f4c4cc188a0982a6e7f29c134864447cec12c46b5ae7a5765`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0aef2def0c3975112b4d28c394f3861ad43e67a6d6a3b9ef445d52c454a5295f`.

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source clears on empty input and installs the parser result otherwise, including zero on error. Keeping an old initialized receiver after failure failed the control. The differential replay agreed on 574 fixed rows and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `1230378f892151167f4583b065ae3aaeac6f93fd7945d5c1d970cdfecded907b`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
