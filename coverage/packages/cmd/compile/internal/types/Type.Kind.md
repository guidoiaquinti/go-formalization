# Independent review of `cmd/compile/internal/types.Type.Kind`

**Verdict: FAITHFUL**

Evidence SHA-256: `4784943abca929f708e821e83a8a9b27f8814102d9c695f4f7dd78dd25f8d931`

The current Go 1.27.0 darwin/arm64 replay passed 43,008 exhaustive Go and Lean rows. Ten fixed controls passed and rejected twelve altered outcomes. The check separates raw kind words, special untyped singleton identities and direction flags.

Previous fingerprint `62d099a7af42439e3d7cd101a91cb7edb6411c0d6912438ddb8733363ba8aee4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af3e44e245cd175fc16eb1f4c7138185eb7c4f27a6c32cc46129e5faf4a1587d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `291d28ef0466d6b225fa5726ede1bf0ddd78a2901c52673b41ac91192a55c883`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2f017a846124cfa1aec0bd2456b5aec2bde9dba80242164ac8beecb87415e00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf2b20042f3009f60173196a41edffa33b39155611297c08646cc7050b5831c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f37dc7d259916a039eeaafcd78e9431f114202d2ab005c22a28ae978738df51e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92394ebf51a5d65fcf19adefcac28f7dc26563e41eb767079a3ed590740ba801`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82372de717a86fe89384a32ca61bf377108893af81a8e642604ee0dc2f5b0618`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa410562e1ffeb25c447a38de1ee3f5fd0752ff8a889c0b8b2c15a1c15fd697e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fcda5f6add8117e59d9e5446e8a183d503f9f6bfa8cdfb053f4ff850dfeda2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3dad120b1705ef93f2a96d9ba2fa151713f9cb36f5b04624578edff27ce1d519`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c6795fa9e6314c3b06f3c0119ca8fed7a714e6bffd347e6aa5ce13614f95fcb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `989781869eb3aaa0ca596381e66464e57652287f661d720f14cfc12e69f6f04c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86b0a6964390d36eb16ed73f57f2e4981a4065acfcde1fea242f52f70734459e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af2638a4349a57a70489707c804f1f4f8df512c4fedcefccfd9da22e764e26a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `449358f74077a02975c8415b6800d220bcb96725062a31e5fcea1d289dc7e29f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56905271246b5f2c4e5bfeea0f65ca6586ee21e3df15bdfc0fa4136c5eddc630`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a0cce218862f1fa85767a908eda3e368400f1e46d9205eda3b41eba16870e33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `132899f46cd0f03b90dc4d1b812d46939dca7f2e6e2193e88089f39d5b93b6fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5863cde4d4009449ccec9f722f25033b81f3278eec06ac2e787fccfad770f92`.

Returns the stored kind unchanged, including uintptr and the shared stored TIDEAL code of the distinct untyped numeric singletons.

I inspected Go 1.27.0's pinned `src/cmd/compile/internal/types/type.go` and reran `go run ./difftest/cmd/compile/internal/types/kinds` on darwin/arm64. The exhaustive native, independent category oracle and Lean comparison passed 43,008 rows across the stated kind and direction domains. The scoped Lean kernel audit passed.

`go run ./difftest/cmd/compile/internal/types/kinds/review` checks ten fixed observations and rejects one output mutant per declaration. The evidence covers metadata-only observations, exact untyped singleton identities, and the four defined direction flag combinations.
