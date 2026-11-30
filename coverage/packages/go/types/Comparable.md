# Independent review of `go/types.Comparable`

**Verdict: FAITHFUL**

The wrapper controls accept invalid basic types, reject untyped nil, accept ordinary empty interfaces and arrays of ordinary interfaces, and reject type parameters whose constraints are empty or contain a noncomparable term. The public call uses dynamic dispatch with a fresh seen map.

Pinned Go 1.27.0 and compiled Lean agreed on 14,448 fixture rows on darwin/arm64. Fifteen literal controls passed and rejected fifteen altered outcomes. The scoped kernel audit passed.

Run the [review control](../../../difftest/go/types/comparability/review/main.go) with `GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/comparability/review`.

Evidence SHA-256: `ecb9f71c9367e65f1291ffb91013eed611dbc2c61e9356311885467e0f6bbc0c`
