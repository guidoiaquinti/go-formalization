# Independent review of `cmd/compile/internal/types.Type.IsVariadic`

**Verdict: FAITHFUL**

A marked final regular parameter makes the signature variadic. Receiver-only and result-only signatures remain nonvariadic. Dropping the nonempty-parameter guard changes two results.

All 5,476 exhaustive cases in the bounded signature layout product passed against pinned Go 1.27.0 on darwin/arm64 and compiled Lean. The scoped Lean kernel audit passed for all thirteen registered theorem pairs. The reviewer control passed five independently derived literal fixtures against the pinned package and Lean, including checks for exact individual field pointers, slice order, nonnil slices, capacity, and shared backing when capacity is positive. A temporary build injected one fault per output, and the restored executable passed again.

Scope is initialized NewSignature metadata, at most one receiver, zero through eight parameters and results, and valid indices. Native checks observe field addresses and backing directly. Lean represents opaque field IDs and logical slice capacity. Empty sections skip indexed calls.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/signature-meta/review
```
Evidence SHA-256: `9f76f97165bb7a7af9d9fbdf042b24baa2f736eed740f1edb312b543095a708b`

The fixed controls now reject a separate incorrect slice, count, flag or identity observation for each of thirteen declarations. All five fixed controls and 5,476 exhaustive signature scenarios passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `c240a40a370be75fd4cabb0be8fd5e21fa57a868e85150f8ef369cc187855e0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `462f56cf8fbe0b68d6a0f3a5862a32caf54f91a1b21d9e604ea434ae57afc385`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9dabca24551ae9bdfa87101f6f0252cccbe696481bfdc5c0ada6cbe27cf79170`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a94e044cb4e3b841845fb721830d300a0728e274a37c8ab0bb362c61dc85d5f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `334b5eb9b96a672d7bc7a70b21bb7ea133aade3b7d92036e2a999e72710d1b83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecef7fab70dbb0293190ad3270d065067f0bfe57997546bbd62ea588f3bc603a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2a605666361d9bd7f81c25ad792f6dfa5f980dca2459e59711c8c97fef3fbb3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05572df0cd4ae01f6bec821cddfb80c9de9f4d43853a42958cf59adfea5280d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1aeeb82b1e89fd1e175d71599d0bcc28cc9b30c382a2ff3810faee14435c6a90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9e5e878002a8b4a2874c2bc7b13c80359263f1df7c79c5a5e1350125cbf49f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `777655ae9a67e77b824708f215d76c65db4d678ffcd5ce9a7b49631abd3af303`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99b77ecbe7a6bd1c53cc76c7668a280a288ad19b890f854b1e9e22c235168909`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e8db4f7d3a438249367dfcb05739c0cfa8d0d6108157599ecd41d04cb7250cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bb5fc1e4890c1151ae9bbbf0de954d4810751d65aa599bdde8c9be4251938ac`.
