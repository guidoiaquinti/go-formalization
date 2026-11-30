# Independent review of `cmd/compile/internal/types.Type.Sym`

**Verdict: FAITHFUL**

The nil object triggers no callback. A present object receives exactly one symbol call even for a nil symbol, and same-spelling symbols retain distinct pointer identities. Merging those identities changes one fixture.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed all 108 combinations of the fixture domains and five independent literal cases. All registered properties passed the scoped Lean kernel audit. The restored executable passed after the injected faults. Native resolves exact interface, pointer and position identities, and Lean uses opaque tokens.

Scope is a nonnil Type receiver with absent or deterministic nonnil object metadata. Typed nil, panicking callbacks and type resolution are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/object-links/review
```
Evidence SHA-256: `718e334b8a7eb0bddb22cf2fc04c648862bcaf6a03e9b6caf14e1b16d8a87828`

Returning a symbol without a backing object fails the fixed control. The five fixed Go and Lean fixtures rejected four altered outcomes. All 108 finite link combinations also passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `cd6e6c2dff0e16a8b3010ba5930518542bd990ad832e263ce6b57596eee20cf3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3503371c81b968bf74b5e29204885b3ac8ba75bd91760ee1c653294539bdae3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b56194ad952dc630a2ee1fc07f76951dfba39ea26a27145e6e2f4586f0419f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e24a289fff774a12612032d51b275a15927c1305ff10f0a8178af6a5b5d3c0a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `185b58fd9feeb8795135088de8ccb414f7c2231eff543564017acf22e2ac312b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7248449f9ed819b9bf223a0c8217da54c60cbb63f573b6c68999b3bb03c5606f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a992be16b23bf941f05ded221eddf45c9e25ecd988fb7a2cde886079b7b2232d`.
