# Independent review of `cmd/compile/internal/types.Type.Obj`

**Verdict: FAITHFUL**

The exact stored object interface is returned, including nil. Both distinct object identities can have the same metadata. Substituting nil changes three fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed all 108 combinations of the fixture domains and five independent literal cases. All registered properties passed the scoped Lean kernel audit. The restored executable passed after the injected faults. Native resolves exact interface, pointer and position identities, and Lean uses opaque tokens.

Scope is a nonnil Type receiver with absent or deterministic nonnil object metadata. Typed nil, panicking callbacks and type resolution are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/object-links/review
```
Evidence SHA-256: `344c35b1ebd27b7bd36196773b8e355a85452bc0882444475c2f96a5b4266362`

Dropping the stored object identity fails the fixed control. The five fixed Go and Lean fixtures rejected four altered outcomes. All 108 finite link combinations also passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `d5134d11d1257b7d22aa30887f85f249d7446edbf810e9f3cc767eb6f720fccb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8be4370e29c3a46f2af5a23c6dac3dc8880969ae7955e4b80094815362abf51d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db260e2ada218b461ed54307b540cfa89d48b38115681d1aee7cba64bafaec16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da4bb278ce8367157ffe0b7f702e0ff263afa5ca949a7636b55172ccb736fef7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc59a975311f1fbd41bd610c561047e8c7f61513598b193ee1957ff8ee1aabbf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d52ab03f0fc15a9966a2905f8be09c6bcb5b11ab33f41718f28382af63f8be4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec6cdf37e91bcfe4cf345a81f9bcd7a6ac506e096f11678dbbee13814327a4fa`.
