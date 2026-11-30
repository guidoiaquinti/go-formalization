# Independent review of `net/url.URL.setFragment`

**Verdict: FAITHFUL**

Evidence SHA-256: `74ac4d87d36e49a977eec4d1a5a17abb5d49a38aa0e7d02e49223c351904dc4d`

A fragment already in canonical spelling clears the raw hint. The fixed question-mark fixture rejects storing the canonical input in RawFragment.

The Go 1.27.0 darwin/arm64 and Lean comparison passed 126,336 cases, including 20,000 samples at each of seeds 17, 2718 and 65537. The family control passed 8 fixed Go and Lean fixtures and rejected 5 mutations.

Previous fingerprint `db99edac131cd0248583f937fbcac292d06e2ce669f71d093a8714900980ba56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53a60391559fe3a3dffc6eb73a7af798c6ec0dcbe27648f211bbab729d9542a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc31d733b4de20da59eabbd5c039e1c7fc038da600988df174523de6c3731ab7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `97715f742038b9ff7f16ac6fe71299ee9ef212fb0e1fb99cdde7558db3b00ce5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5048b5d387fdb624efa73d7bc766e63605787c7b65b92107edce757d14f2b4c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `242fe8bda1deceaaed0d00d41dfcc8430979654d037a9321c4aeebae9be47ef6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c60643f79e513fcf2f3879131b4e9bacd080ec39ff382fd635267d98f3c24bce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84aa81ef63cd3e8d828a6df05467acfd9e20ffcdbc18bd654f358966180407f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d010e3e0762eab87f9678e73f45af29e14521359452a5cc5f79eb5d82b2c0e83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `992439c7862ca1a81823f896091bbfffa8f6a945f5f21f784205b648cb2306c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ca992266aa7613c26109ffa482b3678d0f8fe1cf166d03d3f848d99a3f1a118`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff9e8886f211bc4a5acbf291d8d2e3d51686fd44662496e4c74b7e72ad47f2f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `021c08c58913429ac623f029d8279e8f775fafd9c87f0fa928db358c7665d801`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ddda6e86b1bc8317ec5fee724ff13e8373ae283480cd386984af8ecba252708`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc816935db605c99e790fa5c6f4a4e507fd70e05947f0d9d5bc105d5ad1c5aa0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d48ca8fecb739b745e36fffcfae05d25b3f844945cda6334b2ec70749a71a72b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02c89fa23c809c13882c85ef4d2d80183b22f8ecd01314086c5328e5728b6239`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f542dc6afd98c8b27059f5f1c38d0a01ff03e7456574f98406c25080f5eab23c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `871ed953ebc77b7fe6f9b4f8ad81ce774cb012b0c384d71563395141c5ea60b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5cd215849c9450c57650d11ae9720ddc2417de77bc955cdb0833f0850b3cdf68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `395fecef53a3c63923c8fb86ebb7390997a419f8e003f2b5d852a17b7ef5ea6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5766fd0b53ece2632a7f58c1fd727e18f456e8b39ecdefa9ce668082a1054ad3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b45369bd21e13d84f8867e1add019708e33fb3eb96498f22eda7895b5cf09c5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80b46d6bfe4419da7fffbbbfcfaf065007d78241218b033b347645a4db89b572`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8541a0ea7de33c84df458c3362926d13ed775c1a554d4197fbb14baab65d193e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efe3ea0f31561804752d8b81ab9fe879a7346e8e2af2b8f94a402c2bbab8a3f9`.

Reviewed author commit `3f4c447` against pinned Go 1.27.0 `src/net/url/url.go:727–739`. Decodes before touching the receiver and clears a canonical fragment spelling. Invalid escapes return their exact typed payload before dereferencing a nil receiver. The native check compares all unrelated fields.

Eight literal fixtures passed against the pinned native entries and compiled Lean. They include arbitrary raw octets, canonical and alternative spellings, malformed escapes and nil receivers. Always retaining the raw hint changed three fixtures across both setters. Checking nil before decoding changed one. Replay using `GOTOOLCHAIN=go1.27.0 go run ./difftest/net/url/path-fragment/review` from the repository root.

The author replay passed 66,336 boundaries and 60,000 sampled cases at seeds 17, 2718, and 65537. Concurrency, string storage layout, and allocation failure remain outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
