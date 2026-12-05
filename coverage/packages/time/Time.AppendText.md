# Independent review of `time.Time.AppendText`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/RFC3339Encode.lean) · [Comparison](../../../difftest/time/rfc3339-encode/check.go)

Evidence SHA-256: `56f2d935c27f87fbcdae3c9d2c32226411f2dc0ee9f413bf8db89c547245efac`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `490756ed2b00e1c0dc5b967a65bdbf1d566d38c887f3098ebff5a54fe15a3eae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `987354355577701bbd442ae27223f3171e3f2e52a4f6a19f4c1bbfbe545dbcff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dd135bf318fa160b56bdeb356a51d714e76c0220f7115848677f23bd550a66b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73ced3c58e9aa9a62b3ec9afa4e91457b31201921a903057a1a238563e203cd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2814e1acfa50bff2894644b5e8ca33a7eed3269b8cc3de19c382b8b2a3aeca2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb8b6eb1563c00bf4ab86dde11f78941391f5a9e3ae9595956afceb68eedd4a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0cbeb1af9be2b7cad204c9f27fcb30bdc831f87ed3b8a8bb727e10ef1711d70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83ec3f94ed6191316be73c04478208aa540349bcee76ecdfc1cb961d7b221950`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbf3592301f22856f4328784499c2a8ca4cec39afb781fc86f0bac9200f7a3e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ddc7e95ca6ea08bcf102e9a9e2875882bb65e1fb61d6680ce40fbf0612d7e75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `111316bf0488a3210b5b817c116727411f80a04e3ba8d90314d909e997efcd8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c20837c3696e23582a4f93ac297cb9b4c215ea7a334722247e2c0f25e7675cff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c867d150a8683ca19ed7f2e2881e653fbd708146275d4a1954c4cfd708aacba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecf1fff84b71d2692d2a1a3fda876d618037a820e93894c03444c53734ced187`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `898cf6674f12cba7f757e38e60e1b4a7c8afec98ae2ee9362dbdd69b2ed9451c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bffb55bfa745ec8702bf1e0a545bd755838e1532450e5f722610c29850feb748`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f5f84f32d65673bf630b21139d2bd871ff13e6dfb63d5ae2a82a61c6fc3c151`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3feee182475e71d849db9f9fba3f7e76c0e9935ea78dabfef9ddf52eed42dced`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d13c1a0cd4be5b1200b833f7c4dc43b9a797427dbd4c73d52d3fd0961d1cc070`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61a161e2168559f246af2b6c20c75afbd0e90e5a747eb77590fd9c15ca106aa0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c59852fe06dd0a3633b39197d2b5616954ef415fab5f666953b6f074249f4ee9`.

The public wrapper has its own error prefix and preserves old backing writes even when validation returns a nil slice. A valid timestamp matches exact RFC 3339 text.

I inspected Go 1.27.0's pinned `src/time/format_rfc3339.go` and `src/time/time.go` and replayed `go run ./difftest/time/rfc3339-encode` on darwin/arm64. Go and Lean agreed on 4,410 fixed rows and 60,000 sampled rows using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/time/rfc3339-encode/review` checks six literal cases against pinned Go and compiled Lean and rejects one output mutant per declaration. The evidence covers valid stored nanoseconds and UTC or fixed-offset input, including offsets that trigger strict validation. Environment-driven zone lookup and replacement allocation capacity are outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The public method uses its own error prefix and appends RFC 3339 text on success. Literal controls distinguish the visible nil result from writes already made in the caller backing. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 4,410 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `8092e23cb7809a691df97ff62973caebad5ab4ab9b46544a54fb73a6e105e5a5`.
