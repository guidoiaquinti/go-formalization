# Independent review of `io.onceError.Load`

**Verdict: FAITHFUL**

Load locks the slot, returns the exact interface, and releases the lock. The sequential theorem quantifies over the optional value. The native control makes eight loads of four preloaded slots with a direct field check. The deterministic comparisons use no seeds. Mutex and channel
scheduling, races, and nil receiver panics are outside the sequential scope.

Returning nil unconditionally was rejected by the value theorem; a stored typed nil distinguishes the outcomes. The Go control accesses the pinned declarations through a
test-only overlay on Go 1.27.0, darwin/arm64. The ordered interface cases
include a nil interface, a typed nil, and two distinct pointers with equal
error text.

```sh
make diff TARGET=io PACKAGE=io SYMBOL=onceError.Load
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/io/pipe/review/main.go
```
Evidence SHA-256: `8e71c92b4baa660bcc6649fa382173d0c30af5e2e887b0d03095f56b99e3d4ca`
