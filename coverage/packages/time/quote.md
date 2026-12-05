# Independent review of `time.quote`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/DurationParse.lean) · [Comparison](../../../difftest/time/duration-parse/check.go)

Evidence SHA-256: `318a82b88e7289dd45f86df7d271f1d2344c01f9ee476aea8270fcb3b84d5d4a`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ce3cbbaa715b996a6a1d4116633f51e7cfd2b51bf54822d53f08c83ce5bddd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10c5c1d7a3952f641552200aca0e451f51d0792157de826f1e137fe9020b81ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `613980b17ab2e9f8ec5ca8ca99f6fb930db2bd0c2d68ab66cd5fafc9f13699a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3e6fcdd4046d9c7d2284d5f00c686b41eb5f5a4d4a99fbe00d8bb4fc9f3b68d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae5069c626ef2f5fde7e575de6230af55e26fc59c0895578c3599751d1899a76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6648ee91f981a0e91bf21508bcd6f8f1e4173f30f87f6dcb3c495d9f55b2c7fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7179713ee5098e4f15cebc23d8df9c09165e61002ff4fa28b42e0da33f43ee2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83e306e3e036fbf78d1fd96df0f0ee724aee0a0738169b574c64eb2fc1c9cb4b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f18a042184937ef5296056348200ee70a7b3d6666b4b3a41f6c703d8740e416`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b47b58609f522c008f021022d190211c0756a3c44eff49cd051e653cc22e331c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53f179ed92a66a0444d75a40cf2fe42974da90766ab422105f64e5aa83e16168`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0fbd42bbc67bc43af506ddb25598ed463ab7c42b1724b966377cb86c5db6fcc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31cc005f9cb59b0dc0729430e68a9cd41aed891a46cc37136b3f76661f38f50b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55fe042e6a6f57d731d5476c6389e64b4d54fac6cb86fa63d85d212a370ab9bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `458e9d6d8f41346a14beacb69075d5a23128b833dc6566da611b5ec33fbf7744`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bea78088960072f430cf117fd9bc9876b1611442d76b9161a81e19b4545423b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6160d1ec9f9f16eb42a78bcaa29ae6481651e7897e39c3b669151cf4493532f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c01b87c4610015fd2f2214d587fdae288b7e66231e8d3436b252aea107be340c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19c5868ab6d28ac29dc98e197dd5e89f3d5cbeba92b8b149545882a67d96ecc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93dd1c68b894beba51aa5f9426ec1df87279ca071c105be8101374e02da6cb59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93e0c3bbd6135053a3997fb79aaf928f644659c040736b48a114cbe9418c6395`.

Returns Go time's quoted byte representation, including per-byte hexadecimal escaping of controls and non-ASCII UTF-8 bytes. The pinned source accumulates integral and fractional duration components, with binary64 fractional conversion and signed range checks. Diagnostics preserve raw custom messages and escape input bytes, including valid UTF-8 and malformed bytes, using lowercase hexadecimal. DEL remains literal.

Pinned Go 1.27.0 and compiled Lean agree on 310 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Four independent literal fixtures exercise fractional hours and microseconds, the signed minimum, a malformed unit, the replacement rune and DEL. The reviewer checks reject a changed result for each declaration. The formatting claim covers nonnil error receivers. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/duration-parse/review
```

Previous evidence digest: `81475dfd11f57f977616a3f7029bc366f777a1c001dcffb2a9658aec072ef4ff`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model escapes control and non-ASCII bytes individually in lowercase hexadecimal and treats quote and backslash specially. A raw quoting mutant disagreed on three of four independent fixtures. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 310 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `df57c5a51e2cbf270f211d579d17e24588354d2f5af47645290d77885790f3fb`.
