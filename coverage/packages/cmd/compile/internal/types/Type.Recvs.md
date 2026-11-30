# Independent review of `cmd/compile/internal/types.Type.Recvs`

**Verdict: FAITHFUL**

The receiver slice retains spare capacity for following partitions, even when it has no receiver. Clipping to the receiver count changes three results.

All 5,476 exhaustive cases in the bounded signature layout product passed against pinned Go 1.27.0 on darwin/arm64 and compiled Lean. The scoped Lean kernel audit passed for all thirteen registered theorem pairs. The reviewer control passed five independently derived literal fixtures against the pinned package and Lean, including checks for exact individual field pointers, slice order, nonnil slices, capacity, and shared backing when capacity is positive. A temporary build injected one fault per output, and the restored executable passed again.

Scope is initialized NewSignature metadata, at most one receiver, zero through eight parameters and results, and valid indices. Native checks observe field addresses and backing directly. Lean represents opaque field IDs and logical slice capacity. Empty sections skip indexed calls.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/signature-meta/review
```
Evidence SHA-256: `ccfe27d4289b6695346d2ce8857085ebd799ba4dd720e5abcfb61defba3ec05c`

The fixed controls now reject a separate incorrect slice, count, flag or identity observation for each of thirteen declarations. All five fixed controls and 5,476 exhaustive signature scenarios passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `32c9c0113d836ebad6be5435a817fc8c43918249864ee559fc58ec1f4a464673`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d0fb3faa172b134dd5ac89524e4a671bd8971e7b65a91f1c434ad77d913d1d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7cb03150b17ee5db1334e164869ffd57540b8d56cfb3b6d270271262c2e8303`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c2a6b507cefd32b13aa433cff6a475fefa42e7e2517f7313a680e6bfbeb3537`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2925e638c48b8c5b63a959aaec84baf870333bd922da09551b2d8f52e5701796`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58b7595f322e32b9718ab214015b290bf8de678d3461c858b733d484b81b6386`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eeeef79d8cffd8a0c8ba35bbc74ac12d6b7f0db8866344be49400622527e5b8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32c6d93a9819a4534659fdc12692b4ff77777f2bad6e031d4c73eb6928ad414e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df860e28018d8ca01f0613c7eff88313b49c5d55f7ddee3ea86ab30b89dda8aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3aeb84c3744d268e8dd45330af45a4aaff652130f95151fdea467edc01a56c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12aad776d2e019b26da5dbcfe16470ff10fe51a558039b0083559fc6fcef2764`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fde7c95e499ba6778e6c83d29218a7597947ae2f62a8c03a406c69b68a6cd826`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8700abc1ee6178fb738d3c5424db3fb5c26df054a0f56e47cf2ae67766000b94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55519f15d59539e3569311c32d1c1fcd184fbae26b361ca948a9bf154f95b402`.
