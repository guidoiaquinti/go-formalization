# Independent review of `time.match`

**Verdict: FAITHFUL**

The source processes the entire left operand with ASCII letter folding and requires a right byte only when it reaches that index. Controls distinguish an early mismatch from a prefix that matches then raises a bounds panic. Bytes differing only by the ASCII case bit outside the alphabet remain unequal.

The author scope covers raw byte strings and native signed calendar-name values. Lookup table sizes zero through three are tested. Bounds panic and failure identity are observed where applicable. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 65,536 ordered byte pairs, 1,287 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Nine independent literal controls passed. Longest-prefix selection, folding non-ASCII bytes and treating tabs as spaces each disagree with a corresponding control.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/format-text/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/FormatText.lean) · [Comparison](../../../difftest/time/format-text/check.go)

Evidence SHA-256: `c8bebf6e37ef39398b1ae24f50b56df5211931aa69f9a8804bc96b16925eeaec`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d92c9bbbd05110538513fdf274736abb9b3805497ef93ccff3933b2d299f1e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `292df594f7e94e4e33f6b61e0deff8f207dacc78b7de1f41af98b5341b40552d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa7be8c73d3eb3f27f4c2cf5f63871e7b6275f169e84a45f672b2883e3612401`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `831f79ff916988bde40973b44f791c8b4ca791f56ce750e9958fa61b416595f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96316fb63f9fb8a07c8a7dd93685bc68d85395906fa4356b395ab8f0eadded93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2017426d6863aed3f8f85cf04cf6fb13c4ee9ea4f7e4371808b4913a61c61acd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2f274bac61d61636a89face45a1615ef150f45e9c04bd3f0f1da03295d12724`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `468d8436c65a65ae25650576f0c437934d3783d1d849d4215f214babeb6dd584`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59ef8ed2f7f5ac410f987dc59c193b1adf106abe07b21dbdd502e9cb1a9575d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a4fea82430590f0f7a04ef92506e919f7294cddf5cd126b31c4df848d001830`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6b347b55aaab72e79830b34c4597b085277cf09a85e286d8b688bece0d22a60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c77cf7eecb84d04cf8f1e4b31dc246338e468407a50b976fe7535f7c0ed37fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22a595b3041c25c336ddc2d2c8417c7b369fc39423b8d1433c22da43418692f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2afba71fc9fb6daac5821494e14f701dd025c95612e8079fa4ca3d1dfe3c150`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9aafc1e47c6e6c6e71be8d188967ad47616a3900112fbe43aa9055ca500da75a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c8519a6d1f378f10f9455056fb01c58193b41afb08fe543f059a9ed78a8f5cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40b9fc9b6a560049b551081897ed987ed03b74550dd2100e9a9c7a49e01da20a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `83970b16163e4a3b6213c30c54181d115a3502c5497541390a458502693e0750`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f97e92e4343b50e1f5bbbdaf97977c6df50b1113e6a118711cfd297484bcfe0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d7de2ebd885813ca5281a8685486951d78b2406df815f32d05f7d6362fd7268`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82dccb3cd684ad475d9916593b8d094d86973c03c2519c19afb73491f9be5d42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3da99386f2ce4041592b309772a1e3bc56ecc9ad487042c3f9ccb206e31c3867`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The raw-byte comparison folds ASCII letters and only accesses the next right-hand byte after earlier pairs agree. A case-sensitive wrapper changed a native bounds-panic result to a mismatch. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 66,823 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `925615d1bc7e45d94ebad6edfb2456274e31fb4adb5641ab5e45bcfeaea2b0e6`.
