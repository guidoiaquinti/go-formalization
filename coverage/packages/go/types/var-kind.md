# Independent review of `go/types.Var.Kind`

**Verdict: FAITHFUL**

Reviewed author commit `f0de01f` against Go 1.27.0 `src/go/types/object.go`. Reads the raw kind byte without validating enum membership. A nil receiver faults.

Pinned native and Lean matched 1,536 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures matched both. The control detected returning zero unconditionally in 4 fixtures. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/variable-state/review` after building `godiff-go-types-variable-state`.

Lean uses abstract pointer and type identity tokens. Native compares the actual constructor and origin pointers, exact type interfaces including typed nil, raw names and nil outcomes.

Evidence SHA-256: `64b459c76817e11e8a53d5ead375868f0337039cf5b20bacdcb6eb79fd99af0d`

The current Go 1.27.0 darwin/arm64 replay passed 61,536 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 4, 4, 2, 4, 3, 3, 3, 3, 3, 3]. The direct overlay distinguishes raw kind values, allocated pointer identity, embedded flags and origin fallback.

Previous fingerprint `22f04b67169380cf249d8a720e4b89b2c7237ed473af3a1eab26908e199a3536`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb594b5418972cfa1c8f577e6e33708d24f95b22fcb75213545304a58c38f367`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0daf026b5714fe7b023d01081cf2c9a1486af2d4cfaf02fdaf0a88fb4ae97a58`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9faf9c99f766fbfd2bb5f3dba4dcceb5aea5129bee252f6c7c9d9f779c7397fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9fda0252c2890c7064a87035111accfc2e7e414c8c6f3c0acdcf8322cfdb7a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ac7c75b3ac81f77cfdaf26d5dabfd51bb5eab58407908355b8af3c2e59b25f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c814c985baa16fe33fb3a84ea4b8bde84679ef13214fd78d3343e5c446942bb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9e15706626bdbcb4840fa788fc569a596655ebc6a5193c3412d6c036976c98a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9d52608d280c82b9186337f84085c10f692eeb9c93b3327c5092f3c79f0461b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c1706bc5dfc5e5cfe14fa73993389694a67b76d9a82bd870a31a567f98cf777`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fea905aacc37a95d2ab11cf8119d896626da843d87d5e2b2ca38a42bace88a05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `220aa358c680384fc947292a0a4bd4a2927cd32052cd9dc4be55875198bb6750`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed3a988085bc2fed27c14786a9ec8ad14140df39041aa589031c7b4727966be2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df38cb60915bbdc2481031e38a31067c0b24ab18c023724f12960af093f1175f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1e983128b4dfc83571f9205f8acb45f1da8f54be1328d983cbd8c2222cbeae6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0c96d03d52d9e9f93659ff0b77c6e439fca36e1d29107c6ef632805ef4171aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07d27c6e409626f794939d9412a542cdc44bf40e52270f2cff0baad6ea577e1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcff98bd3e1f2ac0cdb5e539d86eceb49f9009c82bf11dc6abd1b6a27be9cfe2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ec5789743f5d14af5b522039565636c83ba43dc6353038ac57e7ee8e8b6d191`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f6b4f16fd1fa20015d2f6a9971be50ce07aba44e2e40f339a8eca8f947f8f8f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60bae95a5f635452704f6efc639f219f4171fd3e345d552bd006ae220af88265`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46cf4338ab0c52b80ff46f38a9a241844bb6e03ce6977ddcef80782a19e2ce44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b56645adc666d5f09e2a95d6ded402f1d78aeb25d9a4a2e4925c23ea3a6749c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53aaf700e0fbfe702adb971eb89dfea875472727f89e86c7b86d78ebac06d365`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b95b0b5ee09846f0e5e1df87c6b2b8d43a5878257ecb28d16ea4817d243f653`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edf2a9a5132abeee2aebc5d33153a410112ab5e43c97874ddcf83f2697b9fbcb`.
