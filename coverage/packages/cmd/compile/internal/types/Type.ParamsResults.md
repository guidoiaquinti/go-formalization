# Independent review of `cmd/compile/internal/types.Type.ParamsResults`

**Verdict: FAITHFUL**

The suffix excludes the receiver and keeps parameters followed by results. Returning only the results changes two results.

All 5,476 exhaustive cases in the bounded signature layout product passed against pinned Go 1.27.0 on darwin/arm64 and compiled Lean. The scoped Lean kernel audit passed for all thirteen registered theorem pairs. The reviewer control passed five independently derived literal fixtures against the pinned package and Lean, including checks for exact individual field pointers, slice order, nonnil slices, capacity, and shared backing when capacity is positive. A temporary build injected one fault per output, and the restored executable passed again.

Scope is initialized NewSignature metadata, at most one receiver, zero through eight parameters and results, and valid indices. Native checks observe field addresses and backing directly. Lean represents opaque field IDs and logical slice capacity. Empty sections skip indexed calls.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/signature-meta/review
```
Evidence SHA-256: `a7a2dce9d662736fbe6f0bf233c75766c8b6b941e07e354e4747ef61787b2557`

The fixed controls now reject a separate incorrect slice, count, flag or identity observation for each of thirteen declarations. All five fixed controls and 5,476 exhaustive signature scenarios passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `b493a46652fd6806b57d06d92d4d6dba2430a21e51fe8dcddc955a0ed0ed7863`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7337d5056273b041137b1aaa30173f08904f9cf39087e0ceb773405eda41e59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c336070b6ace08aa6d582149c7e20d82320fcde32381b4dfbe991fce6bb0ec6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d290eb81a990742defb3e83448adff021c6887b128cff70679c7e185d5ca795`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb2668a9780d8f04537cde1810f96a4220a6fded2c704989c61e0add4d9f1fd1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed6afd50d27b1cb5b9fae95cb9ea4b87c5d73231413e2cbbdb6f4b6e60f88bba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f807050038cdf666baf4a54758d8f59134c53869d20a6057f20c69eaa5be622`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3e103a0cdb6347c67a243adccaa8338de373334ba4b78a7cf3b834c069747f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c9d4e858f9006ccc6cb0a2f98d7d1d238908dfaa28d5ed8c80fcdeececfd3e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87adecd303d9ea4263f21ba88bcd99609b13a2a851fd02f247589602f2c67bf6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d3a4083155b1daa9430f7dd72479c5b57f926e3bb58b32743d30aff526152d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9dc607f8a5eef718fa2d78e068eb4d57cd972dce778305723f69d593851a5e73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bf282b213cae0562a558f71876b2a4df2f6cdf33717b3cb0c5e7adac883650b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `794ee941fd7456e283583dc1f493691374927e082afdf761ef18c999b564fa9a`.
