# Independent review of `cmd/compile/internal/logopt.isWindowsDriveURIPath`

**Verdict: FAITHFUL**

Pinned isWindowsDriveURIPath uses byte length, leading slash, single-byte Unicode letter classification, and the colon test. The drive fixture rejects unconditional false.

Pinned Go 1.27.0 and Lean 4.35.0 matched on 880 fixed and 60,000 sampled cases using seeds 17, 2718 and 65537 on darwin/arm64. Four independently specified fixtures test exact diagnostic fields and reject the six observed mutations. The scoped kernel axiom audit passed. Native evidence covers host separators and ordinary resolved compiler diagnostic metadata. Filesystem operations and native Windows execution are outside the replay.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/logopt-paths/review
```

Evidence SHA-256: `0067fd66cfd6350feeedd63ddc087a4d78c022aa9c3b753a17111da1ea07969b`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `b8f176be9636e62840a5e6935f170fc8967ed98308992daa06c0e3fe6164875b`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `561850849ee5b5e7debeac0f7fdf2bac49b801b4cbab1554a40cfd1dc21074a4`.

I independently replayed 880 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `f46c56b5fe39525e897699b734309de30dc99f526a8f58492657ccb64521309e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7de71128caba99b55b9e433713d431b241e691f094103b05602ccd08b7a439dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `401f822dfcb6001419014ca7fb142d6477b19fdf0aadb175f4cb0f82a2593e0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4cfe6f6f7c7130e12f32e0f475b08737533e793ced65a83fae76267f7d064ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2cf2fc710aca473748208b303e751ff07d66872718b2e4525eab76c356ffce6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87926a650d5d115210d6262e37fcf87396aaf14aa33d1c21560e5d11ccb0356b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06a8cfbb3f845d17cda59d4d9115c1d5a4b62e59e191dcf8e42e2c90d1efff8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a7eb7175b212b971d86b5f823722d3e980d24d15ced1a5abb6479ef94a73a1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab871ef42881b56cd982833ae56d0e051b368c952a6e5092efa67d2d15c1ae3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdc5cf9b8278d835aaeadfd60a6b82e31d637713007820ffb9f661865ca91e34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5e2d6a1c090d068f46e924ddd41638662064cfbb0c3679de808d1250e1f361c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2912bf70a1b1c1ff21e331f75b9fd1b7fc2ec97683d95ff93c5a0edca9c6f99c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf6bc900db7d68a7bac7c38762957e0b276dd2d6d5f8c8e4197a471a3d0d031e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91fdec93e7e1653cc5859521fcf877fcaf4e4d7ec46f4c82cf3ef94bb0554c8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28ec9738042062f9538124c2383fb09b159b28c2ab2c64accf35db47805cba4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2918017435d745f48d1935f754476dc54ae1e5df693ab2b702bd483c557cdc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32ec45fb5c8d8e70f6b395ebdd8505fc34b4305ea26a4d9afd96994689865dd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8580d68317e51eadab9da0517992cc0deefd9e93f084e6201e5ee07c9592c34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `111fa0f39fa050e914acc1e93d0878444aa62c58000340c0f5eb38b573db812d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b432cabd8d903198bd9c0c58fa2adb3f9e7fd605b2a1fbf70af5767a1044da83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88c20b2d0a6a7c166e867e1c8274b9a45dd691e59c6ce605dbd49503391ca21e`.
