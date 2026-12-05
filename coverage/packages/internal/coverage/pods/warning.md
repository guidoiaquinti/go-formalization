# Independent review of `internal/coverage/pods.warning`

**Verdict: FAITHFUL**

Evidence SHA-256: `08baaf2a0e9a4f7d5f323d23edac9bb16f5eee54af575ed2d03712d651374ae8`

The Lean theorem proves exact framing with the warning prefix, unchanged formatted bytes, and one final newline. The native comparison redirects stderr and checks format forwarding against fmt.Sprintf. Formatter internals, write failures and interleaving remain outside scope.

The comparison passed 51,008 profiles on Go 1.27.0, Darwin arm64, including eight fixed cases and 17,000 per seed 17, 103 and 2027. The independent control checks non-UTF-8 bytes, embedded and terminal line breaks, argument formatting, and an empty message. It rejects trimming the formatted message before writing it.

[Model](../../../../../lean/GoLean/Internal/Coverage/PodsWarning.lean) · [Comparison](../../../../../difftest/internal/coverage/pods/warning/check.go) · [Control](../../../../../difftest/internal/coverage/pods/warning/review/main.go)
