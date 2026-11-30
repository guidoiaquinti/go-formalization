# Independent review of `cmd/compile/internal/dwarfgen.varsByScopeAndOffset.Swap`

**Verdict: FAITHFUL**

Swap preserves associations even when two variables have equal keys and distinct pointers. A no-op swap changes three fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 124,291 comparisons, including 63,390 range and 60,901 sort fixtures using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed for all eight registered theorem pairs. The reviewer control passed eight independently derived literals in pinned Go and Lean. The restored driver passed again after detecting the injected faults.

Scope is ordinary well-formed in-memory ranges with nonnegative int64 endpoints and sort metadata with valid indices and nonnil variable pointers. The test covers empty states, ties, self-swap, and the signed offset endpoints. Native observes pointer identity and Lean uses numbered identities. DWARF emission and linker behavior are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/dwarfgen/metadata/review
```
Evidence SHA-256: `3b3d3a64bf6142292381b6837736d571b5fe206c7b03869b375ebb53a577ae29`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1449b1907a17deb5a73e17c65833ec9f0957994fdc698af488dd448ce9acca19`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4f6e9d37015f43be77b553535d3839586d04867bb647da7ffc2321ea53523bf7`.

I independently replayed 4,291 fixed cases and 120,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `36085c7af7947b0b864b1116f7ef26e8ca2842bcc0b33fc2152c5539b3f8741d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f7f19d1c2ef4c8887a3e39d6836ff324301061a8ba9718de3ef2146c1761131`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38e4bde1cff2af1b802d472f420d005a73cfce7e0d49d58c0727f631156f1524`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdcceec388bb41de13dd71f4a1d14bf4dee33093e7b6016696c6a7c8af76366b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `577ab826d2f650be61734098adb904701b883af09c84e60b680aa8685b4ff12c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ca5101f0b4f502c0e02c6ec0ec83b0b9fc7079a3606e960d03a7ebe834d88db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0bf99781003bfd141a149b7ad9f20331b3740c27b05987ac3f6d63a81360a61a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a21be0a62c35ff6a89bb318ca8b0054e99d1d545ffcda8a79e3ad45746ab6ecc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `277154c9e63b3e372cd96fad89ff3a8d54893f5795f094a457edae494f97e709`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5615884bd88016fdb7d4098f394d83e2c833e9b362cb4d40fbbc84f8ab26a77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e87ed4743bab774fcdfd420638c60d9618d044ae82080e7db339c62dee365358`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd2e12d39f04f2d52ab79ba2e165afdd5785b7bf3f9e3aa090491a1f89477de6`.
