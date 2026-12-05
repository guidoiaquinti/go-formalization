# Independent review of `go/types.Checker.recordSelection`

**Verdict: FAITHFUL**

Evidence SHA-256: `fccaa3a34a2b0b2f95325ec012d7234308cec5fbb4fd853ecad463f1cfa431eb`

The pinned checker records the object use under the selector's identifier node and the selection metadata under the full selector node. Each map is independently optional. The model preserves these two key identities, replaces the existing entry on repeated nodes, and carries the supplied kind, receiver, object, path reference and length, and indirection. The path tokens distinguish nil, nonnil empty, and live backing references. The direct Go fixture checks path contents and verifies that a later mutation of the supplied slice is visible through the recorded selection. [Pinned recording code](https://github.com/golang/go/blob/go1.27.0/src/go/types/recording.go#L165-L187) · [Lean model](../../../lean/GoLean/Go/Types/CheckerRecordSelection.lean)

The differential check covers 392 deterministic profiles. The independent control checks six fixed traces, including same-spelling distinct nodes, an overwrite, each independently disabled map, both absent maps, and the nil versus nonnil empty path distinction. A rebuilt runner using the full selector key for Uses moved the first object into slot 2 instead of slot 0. Another rebuilt runner flattened a nil path reference to the nonnil empty token. The control rejected both variants. [Go fixture](../../../difftest/go/types/checker-record-selection/testdata/checker_record_selection_test.go) · [Reviewer control](../../../difftest/go/types/checker-record-selection/review/main.go)

The exact check and restored-runner control passed on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The verdict applies to the valid ordinary selection inputs in the record. The model represents path identity and length, and native Go establishes the backing alias behavior.

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=Checker.recordSelection
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/checker-record-selection/review
```
