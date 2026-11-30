# Independent review of `archive/zip.countWriter.Write`

**Verdict: FAITHFUL**

Evidence SHA-256: `9a6d4251b7596d2c9096a88e66cf5020b47cfccf6e48557b71aa9ee4e4daa0c8`

The original input reaches the callback once, including empty writes. Its returned count is added on error as well as success, with signed wrap represented by the fixed MaxInt64 row.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 60,672 rows using seeds 17, 2718 and 65537. Four fixed controls passed and rejected nine altered observations.

Previous fingerprint `f6a7beb6fd78294be29fb302a9ff8102671d862f6aad034884bfef2d5c079d5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b75dfac77aacb5ce4eecec56377ce6d50110b3efab7fcb724f24ee1918568da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5c14ba7bb0bf61de874715a7e2838f27a2edd5e3cdafe5b732fffbef5a21be4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3353c6e8eb572b614822f17dcaeb4477b763e8fefff5142587bf082452d13845`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f2a9b9b5492e0f5684d1fca7a2a6e71eb2d835b088c44668a5d9c7fa3405096`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6360c2f9e63aa5019510dd1cc0786be7e04331a9cf475fc75eed2785df8094d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8b269ff9e67b491e49fd6f32cdc7285e8184b8d2b258998695cd9e48f627e29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20cea59b0928a47dbc250b6979997f317136f60d83be62a18809fc9602fd7ff1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cfcdc3f001180b81fb2266a5d3f489b1fd55eab375be7212e9d0143b76da213c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6b9587b6fa6d6e9c42c6d632f7e18b57fd516327bef0bb8ceb8ddc8ddde184a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a0d9f8e02c5fa1e0970663edeb394c2f1e8f416c488d0b840cb7adfc93d54e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa861559474de0bc779d5e1e9d56ad2fc92c79043dc58ac822d7588a417491ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a87af8624b0a608b2425095ec07cdb894b320a9574db01664d0c53256696292`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f9d13d373efa5683c76c5f27e3ae6d8f991e89e92edc7b14e304b913ba82e2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6a5ac870859285d77b55edb54a03fb191903e53ebe79145cda4a0913558e517`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9bfd0d038fc18690cdf7da0e27e2e21669d9a437a0a2a48f29b0ae25a5f072a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e4f80b1d2ef7cb32c766a44c6d58e2e9b90f2dccf6038a624f9af3fbb947bc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20220f2bb01b98d74b05fa1789a8893017a57195ebc74c255760196a96f641fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6cac3c97e9681b33893ce2a6ac47fc5d254ca2ce3fc2fd4b1c6c89261f8f557`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `127f3df9811d4d50c70cc25d744e5438ef9b12af273e4a1198fe471b010e7186`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3624e3cc113d10a986e91de649e14c789175b77c2d0a3c490f7f38936c6c5054`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16a288fd46a3804b8677bba802e0c9f6defcbb707e9eeb26cec87d12d4cf1968`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `828af93e00bc7aae09e91e065fd2bcb1514b0b1e43dea825d498a1a599aa6c41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ce733790a3c458e7c82ab9cd3689b651d884a4055fec059526ab0c8054ba1a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11348564d8d9d7481369cdad4f1c90ea0fb983e520f4388f3c8b8735594976cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b350916e2a941cab53f24cbf86bfa3453d98e62d16d0c34bb71f346823e4342`.

I reviewed evidence commit `2f6cd5a` against Go 1.27.0 `src/archive/zip/writer.go` and the relevant buffer operations in `src/bufio/bufio.go`. Pinned Go calls the underlying writer even for empty input, forwards the same reply, and adds the returned byte count even if an error occurs. The native oracle checks the literal payload and exact error identity. The fixed control combines a partial write and signed counter wrap.

Pinned Go and Lean agreed on 672 fixed rows and 20,000 sampled rows per seed for 17, 2718 and 65537 on darwin/arm64 with `go run ./difftest/archive/zip/writer-io`. Four independent fixtures passed with `go run ./difftest/archive/zip/writer-io/review` and rejected nine incorrect observations across the group. The scoped kernel audit passed. This review covers lawful in-memory writer replies, initialized states where needed and native error identity. Archive generation, invalid delegated replies, delegated panics and concurrent writes are outside scope. [Independent control](../../../../difftest/archive/zip/writer-io/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
