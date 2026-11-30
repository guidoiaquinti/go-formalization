# Independent review of `cmd/compile/internal/types.Type.Result`

**Verdict: FAITHFUL**

The indexed result projection starts at the result partition and preserves identity. Indexing the full list changes three results.

All 5,476 exhaustive cases in the bounded signature layout product passed against pinned Go 1.27.0 on darwin/arm64 and compiled Lean. The scoped Lean kernel audit passed for all thirteen registered theorem pairs. The reviewer control passed five independently derived literal fixtures against the pinned package and Lean, including checks for exact individual field pointers, slice order, nonnil slices, capacity, and shared backing when capacity is positive. A temporary build injected one fault per output, and the restored executable passed again.

Scope is initialized NewSignature metadata, at most one receiver, zero through eight parameters and results, and valid indices. Native checks observe field addresses and backing directly. Lean represents opaque field IDs and logical slice capacity. Empty sections skip indexed calls.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/signature-meta/review
```
Evidence SHA-256: `3c060318b6dc1a42b86ec55972651ebe424f8927a5986725ec18ec196b3cb127`

The fixed controls now reject a separate incorrect slice, count, flag or identity observation for each of thirteen declarations. All five fixed controls and 5,476 exhaustive signature scenarios passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `52e0a93a325e438403d4e0fb6dae469c47b7b7348d66fa5adb7e641f783c9c2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `010eeced6c916924a71926dc9d710111223a6fdb86a9f95529ec42cec9962a02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c609ac35fdbcb4f2fe37d5fd1fc2344282537e4161ce3d4821e551fdcadb11b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d64669fc4e115dc8c138fc57da4ec99a356489916778be69bd03dfe5de0e2217`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f54b5e76302674a542503da4dcffa05d466541a8cd3f1f9960f37efb4554b3ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c775f482300c40495f85eb8b896ab59eeb1f6dea275038ce9ce00707e39ca1c6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8005a3d63d2d78215d579151a8987976d32acedb103501ba781f8a8f1a274b2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1622baf5ba526a7536940def9e80925033137b222cec6f88da5b67c0c0e53867`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16a97b2f3e9020e005daf955b7bf6038bea570483ffa1040e2ee64f8a714d1b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03fd329b7fd60bc767917f579b77f7faddd974996487559b84fcbb807ae90815`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8301a1b01dffbcbde6e6e5777d9193c8424273d5bd87e9f0994b9d3237140f53`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `877ea50f4f6a3d0fde455952f292650a42fed6c4dcca511621d644414e5de9b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61b0390845deb2e5dcd19aa8daa972db8c29beb2805e21b0396d9fec3757455f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c83816a745a0f2362a73efaabcda88948f99685602cc8158135482062bf0bd34`.
