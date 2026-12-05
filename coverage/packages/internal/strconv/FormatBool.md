# Independent review of `internal/strconv.FormatBool`

**Verdict: FAITHFUL**

## Pinned replay

The registered comparison and independent control passed on the current tree with Go 1.27.0 darwin/arm64. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Internal/Strconv/Bool.lean) · [Comparison](../../../../difftest/internal/strconv/bool/check.go)

Evidence SHA-256: `ac3cd6d0fae811a755a605061d578768b833644172defb67dd863180971a99c1`

Independent revalidation passed 64,416 profiles and the registered reviewer control on Go 1.27.0 darwin/arm64. The sampled profiles used seeds 17, 2718 and 65537.

## Independent review, 2026-11-28

Both Boolean inputs matched the lower-case literal. The reviewer fixture rejects altered casing. The differential compared 4,416 fixed and 60,000 sampled observations per declaration. The Lean theorem establishes the registered witness or the two formatting spellings. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `ad5a9fbeca64a5e522f30692de8f85fbb03bbab23437e46dd33912ae3c35ed2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7aa213918b9f78629174d2b0aebf33da1109ff921510a3f8e7fe2fe201066757`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3310e4357a9349ca2dfe39870db9b602f4ec7c50892ab10d8a8ed04678916a15`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f1a990f9b1761473aceb5367e6f3fdd1f8ffe51d4daac0398bebd0e6253bcc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8879df1152c5254ff89c2311d79e590f2bb883b669a36177637a5db4265f90a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fcae36ce51a85f1ed16ae5029d5bf6fbbe78f12afb9972c0cee3fcad9a05114`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25d9bf80b2cbcbbe78464070504120aa8dfbf6b3c03c82181d9bba1589cdd04b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be1a6a512c8795db5a344862dc7122a08443ba42c7eca6181757eeab78214f66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `395890cca780d7ab1294bb3b20e5de724b477505e64504c0fac913f7138e119a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b0f53b1a3891ff36a8318bce5a8fc53fe7780818bcbe31475202bc649707442`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `907d3c62816673a9a3b72bc3a39494cdf67202a22ff8bd397809d368de4b9572`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8ea8b8bfbffeeeaa4b9077116b696a1dde2ce39bd3b2b8dd1bc429c6ff30be8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c855a360dcf4fe46acb2f4a8ca5b514034dc119b1eea8706f4cf1e0cfa76230`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `273f7fd2de4708cb11a5525fa6a4ddca40b1ba105564616380b0fec33313de44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6c21199fc7eda53c57eeff746d5e3f970768c7381605004430fa00d25f2e065`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a792394fac2bd88b9a368a23c8b5a36225f63ec40d238b37af980249983db479`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98643b87fabc5f89ab984b7a6327d842e341fd3cc8c2f6ccb2a0ec87aeedc347`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39b556cf7a9c41db000488c29b1caff03b0f0be766f96951015fdb011d2b51ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44828e5242f137190bac2e77c3fb5b7ca657a2f5b5a0e886a0f44f4445d4bc83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9da7d0de01f4a2cc116c49f97a12da0d81b7115c83231a9ee2a63734b9dbaef7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a16593dd3a2c766dc64d1cf487fb2cb15c208b598626888577c2f12b03b4926a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c12f71b46c7ec0978ce173006bca60ff0f032c213e6f25f15690ddee7119a1ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d5b84f0ad3a44120ae5324314f16469d7e92a2cd0b57752b791aab9c78ca7aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8d07bc469b23af3b859ca7c0880f10614c5fc83fa23148635a5811d06c7950e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09a6019d13a6b0da155c20027d7018a9c5292d46c259ae117395a245ca6ae4dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d7a34e2bb7cf3b358c69747e68bc9e54450177a9a318a900d4c1b521bb96566`.

I checked evidence commit `cf525f3` against Go 1.27.0 `src/internal/strconv/atob.go` and `src/internal/strconv/atoi.go`. Pinned Go selects the lowercase ASCII word for the Boolean. The Lean theorem lists both spellings, and the independent fixtures check each output.

Pinned Go and Lean agreed on 4,416 fixed cases and 20,000 samples per seed using 17, 2718 and 65537 on darwin/arm64 with `go run ./difftest/internal/strconv/bool`. Five independent literal fixtures passed with `go run ./difftest/internal/strconv/bool/review` and detected ten wrong observations across the group. The scoped kernel audit passed. Scope covers arbitrary raw parse strings, both Boolean values, legal destination geometry and signed native error tags. Allocator-selected capacity after growth is outside scope. [Independent control](../../../../difftest/internal/strconv/bool/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
