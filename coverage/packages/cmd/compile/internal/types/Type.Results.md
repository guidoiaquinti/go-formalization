# Independent review of `cmd/compile/internal/types.Type.Results`

**Verdict: FAITHFUL**

The result slice begins after the receiver and regular parameters and keeps result order. Returning the parameter view changes three results.

All 5,476 exhaustive cases in the bounded signature layout product passed against pinned Go 1.27.0 on darwin/arm64 and compiled Lean. The scoped Lean kernel audit passed for all thirteen registered theorem pairs. The reviewer control passed five independently derived literal fixtures against the pinned package and Lean, including checks for exact individual field pointers, slice order, nonnil slices, capacity, and shared backing when capacity is positive. A temporary build injected one fault per output, and the restored executable passed again.

Scope is initialized NewSignature metadata, at most one receiver, zero through eight parameters and results, and valid indices. Native checks observe field addresses and backing directly. Lean represents opaque field IDs and logical slice capacity. Empty sections skip indexed calls.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/signature-meta/review
```
Evidence SHA-256: `a29d23dd1a2b7c8fd393f4cb1c0f7d8a51f7ec2288b5c828405abcca03ae674c`

The fixed controls now reject a separate incorrect slice, count, flag or identity observation for each of thirteen declarations. All five fixed controls and 5,476 exhaustive signature scenarios passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `9d2ac096e920a40e4c55a83d35cdd70c06eeba867f7a1e5bc52c9faf38bd5570`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d7b6c0762d813a909a5e21e02b68b6b8c770f006b3c4145dc1eb2f8a97cb12e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03cef3635b7f268bfee04ed3136797b98fdfdff5ef8f9bff2beac93fb11fa8a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `827e29b25a884b2fa6c6794879fa28a3eeb730bdebc3127e9d453397a5676f98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `153490e6dd26f072ced265afec6dcf339d3e19e11e26780719d24a64995981d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e583befb8ba1fbd49fe8322cc7a3593bfa37b5ea9294e0c1dd28558047652d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee0a7a3665db6e22c0a8ce44078a7d1b3e8d45c0c6bd440c55559d13104a9fc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb590993cb70b9ca34c77990c43802b2ae1a87d7edc95b8e8d6fcf8ec7dcc006`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2af4833da8cf113a33e4a6edc00e6393e6af9981063dc02662aef1c076c34546`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f3f1d14d54afad56b10bfea71e989b51aa0083b004461fad3f36531e6267522`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51c6a61260b81315c067e8f4d02fad4234fd0a52c3ae15863fb74a8df4ab9aa4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac89444e5e02523086deb50e0063c3e31ca1ac033b91c2033ca255d7a50982f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74846c5cd8b6c5da878f576281c2681bde729600d15c687cf69599a8a720df0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73346721002b165af026c09435ad162260f8582eee120f1aee97edfe51f943a8`.
