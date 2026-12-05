# Independent review of `time.lookup`

**Verdict: FAITHFUL**

The source returns the first prefix match in input table order, allowing an empty candidate and preserving the exact raw suffix. A total miss returns the unchanged input and the native errBad sentinel. Controls distinguish first match from longest and include the empty table.

The author scope covers raw byte strings and native signed calendar-name values. Lookup table sizes zero through three are tested. Bounds panic and failure identity are observed where applicable. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 65,536 ordered byte pairs, 1,287 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Nine independent literal controls passed. Longest-prefix selection, folding non-ASCII bytes and treating tabs as spaces each disagree with a corresponding control.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/format-text/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/FormatText.lean) · [Comparison](../../../difftest/time/format-text/check.go)

Evidence SHA-256: `52687e6cf6f29b400b4fc5d483bcc9bb7ce39f94999fda5407dd317b29dbd080`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `659d9a229259f20c5b2e9444eda26ec981649047ff40f6357fbec9a99eaa591a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9b4cda32d9f9f6d37e09ee0a305f4a591e0ce48b800c74fe9a82ef4d47f368a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de0e031f88da418d9df472b2f5c5ebf39d75a874295b6ad9a5aa2fbce5593406`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e3b6868787b8fe74d85e751954418542bac29f9624503efd57d889e34bab5b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6259d3f98340c7f597bb7f1c69021c78c77b16884d2b8379efcdccb9ce58ef32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0721d86230fa49a11ca9a5658105f80be16a4556b51e019bac723111d7a3e14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b0875a40bfc78503fb60ba93765d83bf7bc9a39d41d23d2790d7a7671771c53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3edd5833bd2e31634bf64f56cf39ef30b1110e011f9ac0479b60f5095cf592a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f1d95993837836835bb76f736cb051715e68869e5786fdf65c151bc97b556d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58551e3a81d874e737210fd4f68b16b5dcd44497c84da8b6ad2b5595befb791f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df4348afb6b8928eb536c379c5fa00d6b5c6a95273dc7bcec7042b1affc4fbe4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d12e5bee9f3649dc5bb49a1dcd988b8b2b9fec3d864c762f8f5f091d702877e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de7d57371683e703f5c47607ee058f638f9e4f3d7f8e2e4e1313fa8b41545b52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3219f70481d99424e131ec02ff0e41927a01ba0236a51f5fa5b76bc6b832cd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac1b2876ff04348a25b27c4037fd2c582cee9b25422162419724f27598f61764`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `203148aa03239c0781368f19c591e7356abd8ed0c200a2ca3afad7a2bca8fa9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff4d6772eff3cf6987a94e89d6859b02e41471aedb73bee29dec4c170f220c6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0002c1ffea84d4ead40baee88c831227652a1ed85665c2e465415314cb948b25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04e1031b215fbae8a71ccba9bbd84e92b3c5e1d9ff2dac7293cf3cdcdc18ce3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25bf83717b1663b724f343efea55b5ae5cf9797d064ff413cbf61be51192db7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c8dface9970bf241e949ca88c7a600a74bc1045eb2be9f696af5cdee1eb13f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fa5ec5467cc0ff6fcb16ff8636a9509aa52024d4ce545d1fda857465d62435e`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model chooses the first matching prefix in table order and returns the precise suffix. A longest-prefix wrapper failed the literal witness with both short and long matches. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 66,823 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `32d896f55f6236de9abbbb5df89d3221cead94a3cf803c1b8455ca6bc7e00847`.
