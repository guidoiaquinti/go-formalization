# Independent review of `go/types.Checker.recordImplicit`

**Verdict: FAITHFUL**

The pinned source validates the node and object interfaces before testing whether recording is enabled. It writes one map entry by node identity when enabled. The Lean equations establish the panic predicate, preservation after a failed validation, and exact update of the requested key with every other entry unchanged.

The exact Go 1.27.0 darwin/arm64 comparison passed 425 deterministic profiles, and a parsed package checked six implicit entries created by the compiler. The independent native control uses two identically spelled nodes with distinct identities. It replaces only one entry with a typed nil object, checks that a nil interface panics without changing the map, and verifies that the disabled map stays nil even though a nil node still panics. Four Lean rows check the corresponding outcomes. Validating only when the map is enabled fails the panic theorem and the disabled-map control.

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=Checker.recordImplicit
```

[Model](../../../../lean/GoLean/Go/Types/CheckerRecordImplicit.lean) · [Comparison](../../../../difftest/go/types/checker-record-implicit/check.go) · [Independent control](../../../../difftest/go/types/checker-record-implicit/review/main.go)

The independent review was refreshed after integrating the PowerPC enum changes. The checker model, comparison and controls are unchanged. The exact selector again passed all 425 profiles and the native and Lean controls on Darwin/arm64.

Evidence SHA-256: `7c3c130b43573f4a264db66cd65204ffc8aa62ef949daf1d50a9b3863e014734`
