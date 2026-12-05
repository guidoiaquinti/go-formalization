# Independent review of `time.Time.MarshalJSON`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/RFC3339Encode.lean) · [Comparison](../../../difftest/time/rfc3339-encode/check.go)

Evidence SHA-256: `993482edf3dc01cadf856d7f766ffbbff093ba63328951b181f6e453a769962b`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a17db57a1f7784632c1d363bc49f782f480bdf5ae202eb681134bc896400cc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49481f701f6d1d31cb9246620a830b2936c74fbf7e92d8284e6ac75ce8add150`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16dccaf0ada45f98217c71cf701c0629b0e4eccbe755fd560055e11d892d4257`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d065d44a7b69f49c6ccc98aaa20d3c609c4248a563414c0bbf8c263ac9bb70f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fb4fadd19957a7f8d7ee017bd76c330c6da42b36679661a40950a7ba866de7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed8fac2eff5c7f153247b9dcb8080b5fa1486e61731f1489ce9fd3bc709db9ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `816baa92708a03f4d373a5176fa8666dd437a0632592e18a8146fe2e4b58d8d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e86bee0cad21badcf0de45f7d4c2649086d82797c1df70e79cf728bad126fc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bf558f486f820cd32a44b06ee6c2294d443ab434fae01fdfdc0ec0b18129908`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a24f157d68fc05b9a17181a8dfe361766afc6b16bad66b37e926f793d8fc62bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de7c58392237d8b6f5e787989a1ca10a663a671b4ed7e97c2baa5f167c8adb68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1456fee12d0e04dd984baa0b02629de1a0eb69ba3de2a2efe35b1fa8bbf1f088`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3afb03e868849acf3bb98305393a9aa9dc3881e655e6b4e4271bf0a218751f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68d91d52eec66478f33109eda1ce36a4e8d5c3bfec6b63d36095c955d296a1d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `985730e17c94f6a1a0726b56d860a3d2f59fbca8a18276a49805536c19f26579`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3368c3c425ce115c0cc5081e704201b24334f448f063a04eba5e82cfe7fb6fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aff8543672dfba9d7ae3643baea2169a10cf9a1d025d5bcce8cac42202944d9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0348bce55c1f6ecab89f4e557adedaf26393464acbf61874e9afecd5001f30f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07ebb2e15aee9e2f5dd29f01e56c69a0b1818a415ef408391a80b3b35fd6e441`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eefdd276543f2e186a95c4144f7e057b9894114b1faf945da9a547aa8bf95b63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `022eac6d5a3056aad8c1b16935395a1b8e419becb6b79510321c776e2f59aae3`.

Successful output has exactly one enclosing pair of quotes and no extra whitespace. Invalid input returns nil with the JSON prefix.

I inspected Go 1.27.0's pinned `src/time/format_rfc3339.go` and `src/time/time.go` and replayed `go run ./difftest/time/rfc3339-encode` on darwin/arm64. Go and Lean agreed on 4,410 fixed rows and 60,000 sampled rows using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/time/rfc3339-encode/review` checks six literal cases against pinned Go and compiled Lean and rejects one output mutant per declaration. The evidence covers valid stored nanoseconds and UTC or fixed-offset input, including offsets that trigger strict validation. Environment-driven zone lookup and replacement allocation capacity are outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The wrapper surrounds successful text with quotations and returns nil with its own error prefix on failure. An unquoted success failed the literal fixture. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 4,410 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `654d12ab76a8cb97f2513225fb88369217c763c68de97ddd8eee86ddc05e0b92`.
