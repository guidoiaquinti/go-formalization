# Independent review of `time.Time.UnmarshalBinary`

**Verdict: FAITHFUL**

Reviewed author commit `b42b924` against pinned Go 1.27.0. The fixtures distinguish UTC before Local matching, signed seconds in a matching Local zone, and a distinct fixed zone. A known version requires exact length.

Pinned Go and Lean passed 2,048 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven independent literal fixtures reject ten incorrect observations. The decoder scope uses ordinary valid records and malformed headers. The Local fixture uses a fixed offset, and allocation growth capacity is outside scope.

Run the [reviewer control](../../../difftest/time/binary-format/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/binary-format/review`.
## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/BinaryFormat.lean) · [Comparison](../../../difftest/time/binary-format/check.go)

Evidence SHA-256: `83569777ad30fbd2dccaf019b1b29a99a8fef3f14af9e1387a53c1d6114acebc`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `915ed4349359b1abff79104ce728d36a269db2adef7a0a61438fc07fb1be3e16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a90ac2bd4e206f4ee5a897ca350136410e7e0856c3fd3d78fa7a1d0fefa98f86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `daa93b93e5081cbe2a1719270de7e650ab9280fe7fe5736bb200002bacc8b259`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df26d3cbf64c5a5f4a0e30277f6a7db6fe65c1308d398d387e5286fd960498dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5bfb58371db69e0acb91578887bdca17980b791c581a1a9689c55f474bc3bad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6e7aed9de557e8fdfa4246b973d99adb617417c5232924d3aa3d7321c38791a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8df7bb4adc7d26693a6d3db4b6dbfd70c7a0eacdd109f61d9a3de9657a46afb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd08485b76c68b888994fb8ffb9adb6f401d9fd775e946fe79500ffa53b214e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9de78aa38663d50010a27e548f0de52a016ee7c6c7e868301f8eeaf609884d90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `54f0ec3601e81573afd22a5deca7308c0865e367eb7839f26ba186a72c852e6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d91a7290a020cb4ee23858ee5692169308d248e19fc7717c20900d24964d3bdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f80b10bb1557be81bc463d111a13b5d3565907ce526834119bf79214f5c0ee5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15a5cadeec4e062477a4dc590ee38622e98faf44f289dc765ad651110379bc79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e1a98b7fc24ecda8927429822249b7f913478a231826f3ed53bc212ce425ba6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e17ea5b2e568c8910c1260163329a63c13df36a7049a4cd0c3f56e0d6b5fb00d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45e66ed93839673463cbc4b06b99f723f1ad3002959b37406507d6a126d2e1fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f4366b54b15e52e292cb4ab9ba17348cc2c1018e653c8bdedc315e60debd667`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2acd7246dc9457301e7b2acc640297c5147b2bdea2b0ee6a00cb72ccd3ec04c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b523a4125574bf204f13c3a59e891c4a7efd7dea09b2b715b399f31ad816b6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6351c2942cd410854c52a9c238e53c2772d4a8f974eaebe43a9cc22f467068b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14c5389500aa853d4ca3aa5b1fb8ed9ef2776a7f8f21ed05ca3826a7ce8f9c63`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The decoder checks length and version before changing the receiver, interprets the signed offset bytes, and chooses UTC, Local, or a fixed zone. The native fixture observes failure atomicity. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,048 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `88c5b9f26121ac218dc6e3029f0513ac5424e18ed34d984979f80a99e67b8cd2`.
