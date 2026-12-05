# Independent review of `io.Pipe`

**Verdict: FAITHFUL**

Constructor pairs aliased endpoints with three distinct, nonnil unbuffered channels per instance, nil error slots, and an open shutdown channel. The model accepts an identity supplied by its caller and proves equality within a pair and distinction for distinct supplied identities. Freshness of allocation is tested in Go across three simultaneous instances. Closing one leaves the other two open. The deterministic comparisons use no seeds. Mutex and channel
scheduling, races, and nil receiver panics are outside the sequential scope.

A capacity-one write channel was rejected by the initial-fields theorem; the native control also requires capacity zero. The Go control accesses the pinned declarations through a
test-only overlay on Go 1.27.0, darwin/arm64. The ordered interface cases
include a nil interface, a typed nil, and two distinct pointers with equal
error text.

```sh
make diff TARGET=io PACKAGE=io SYMBOL=Pipe
GOTOOLCHAIN=go1.27.0 GOWORK=off go run difftest/io/pipe/review/main.go
```
Evidence SHA-256: `54a3cca2f8f8f78a0a087343938abb560107da60a949fda2bce8b35cc37133c9`
