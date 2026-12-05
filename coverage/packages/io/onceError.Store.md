# Independent review of `io.onceError.Store`

**Verdict: FAITHFUL**

Store writes only while the current interface is nil. A typed nil stays occupied. The proofs cover empty and occupied slots for arbitrary payloads. The native control checks sixteen direct transitions across four interface values and reads the field directly. The deterministic comparisons use no seeds. Mutex and channel
scheduling, races, and nil receiver panics are outside the sequential scope.

Overwriting an occupied slot was rejected by the occupied-slot theorem; the control distinguishes two pointers with equal error text. The Go control accesses the pinned declarations through a
test-only overlay on Go 1.27.0, darwin/arm64. The ordered interface cases
include a nil interface, a typed nil, and two distinct pointers with equal
error text.

```sh
make diff TARGET=io PACKAGE=io SYMBOL=onceError.Store
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/io/pipe/review/main.go
```
Evidence SHA-256: `e84dfe3227a84de70dd668374d555effadff14dd2cdf20ee6684d3bf39ef6e75`
