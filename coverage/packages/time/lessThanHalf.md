# Independent review of `time.lessThanHalf`

**Verdict: FAITHFUL**

The source casts both duration words to uint64, doubles the first modulo 2^64 and uses a strict comparison. The theorem checks equality at the half boundary. A raw signed minimum first operand wraps to zero when doubled, and the native control distinguishes that operation from arbitrary-precision doubling.

The scope follows the pinned packed clock words and preserves opaque location identity. The private division helper is exercised only for positive durations. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 2,916 fixed cases and 60,000 samples at seeds 17, 2718 and 65537 on darwin/arm64. Eleven independent literal controls passed on both implementations, covering strict-half comparisons, positive and negative ties, parity and remainder, and monotonic stripping.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/clock-round/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ClockRound.lean) · [Comparison](../../../difftest/time/clock-round/check.go)

Evidence SHA-256: `b5e0def25fb31267d7826c4ea085b8de054bedd6b2b6b18459a020b0617acd54`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `476b06d3ff5da06117c1b1476d16445eae239a1da0f0c88bb87f97867bd0b404`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ecd53353287275fc8fd653c36775b35f0a38ebf68ae000be26ad48b27dbb057`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02df853265cae26400e7e94f27d468288fa9b8a349af219b8d997b9fa0cc2cce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f31a81417ad3b7cb5851b6f1c7f3a143df11e7c553077ce51b00385100654cae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62831c8e842a669801e817d95864f7a5fa2975f89afb99e2f4eedc3a86c9e4f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f89adf12825eab4096222e96729e024cdb6935730277a8d4af12eabe3bdea62c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `914e9c78facfdbca93698a8b4441bb086feb6797b4f19e719793ce54325c36fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98117b2b9de464de80d040267c4c07af50d0d88a854819abf5b1f17724767a43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ae38ba6bdeaa43642855dcbbb6f532abb83b8a32fc9d76513ba1ef0e277fce9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e79460643aa10390293f6f4ed37ccaafbf9d11069056ae9e1e47f42e4f861da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aef4185ad6631b8e8a9efb689dc5209ac691cdbef48e2fa6c3c452c8d00f536a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d2dc340e0f3ac9a1501ccbec389d101a92abe43eb06b975aa1a8a4748e8025d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a96ff2bc706c1dc19a74c668bfb19dedbe3f2fc8d641276f384eeba6d85c7599`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f60185e5d2aa842485eea0899aebec8318ba9a5862a4d812f0feb59f28379ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1725eaf0a4ce125b90df5e4e575fb84ac3614dc850e8311b8cafe205438776d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a37dc988623fcec03c3949d9d257c4b87de1debf96e761398ee9043d60f72b4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c77ffead1fc0ee8e586b3ff35d99a7e5cd22b712e089b2744e3cd8f4f090c581`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2894bf439e7db30ca93f8f0030b56b840291abdcac70fadac40c93088413e79d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e802dfc6f24fff3998775e577817cfada8409bf9e217df1ed06bee644265d70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f0273781c8f43517c868ac6338048e9b96566a433a4d6f5f8911605572e7d1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ed733b9b859c5dfe77ad0fab0200a360f9d973c38f07164535e91469735cc81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0869d1f0e97e18b309dd951c0b6961a68f2bd47efcdf163fa1477744ac1b2d3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cf8770ccf009c403579065ccc02b974ff1711aea0c23ae32c29f4ca14bacac1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `966408c2b088766e57d9d6ae0aecf046641c2aae74ecf54b2fa36f98bb9a3070`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd29bca68599b59f390ec802e3c7e149220f421d502357c1eae36a35c301572f`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model compares unsigned words after doubling the first modulo 64 bits. Literal rows distinguish exact halves, below-half values, and wrapping the minimum signed input. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,916 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `e4f221553ab7622b983fb5bfed87c808166ecefea4fd32e05cbe6eae3e4d2b31`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
