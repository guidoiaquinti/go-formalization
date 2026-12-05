# Independent review of `io.pipe.write`

**Verdict: FAITHFUL**

The pinned writer slices off the acknowledged byte count and adds it to the result after each handshake. An already-closed pipe returns zero and the applicable error, and a close during transfer returns the count acknowledged so far and the same close error. Under the ordered capacity script, the theorem gives the full payload length with nil error when a nonempty script covers the payload, and the sum of capacities with the supplied close error otherwise. The nonempty condition accounts for the required handshake on a zero-length write to an open pipe. Lean rejected a change that discarded the current acknowledgment when accumulating the count. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/io/pipe.go#L77-L96) · [Lean model](../../../lean/GoLean/IO/Pipe.lean)

On darwin/arm64, the comparison covered 74 deterministic writes per entry point on Go 1.27.0, including 30 interrupted writes and eight already-closed profiles. The independent private control writes four bytes with read capacities of 1, 0, and 2, then closes the reader with a sentinel. It expects exactly three acknowledged bytes and that sentinel. With an additional capacity of 4 and no close, it expects all four bytes and nil error. Both cases check the transferred bytes in order. [Comparison](../../../difftest/io/pipe-transfer/check.go) · [Reviewer control](../../../difftest/io/pipe-endpoints-review/main.go)

The model abstracts the applicable close error and ordered handshakes. Competing writers and concurrent close races remain outside the claim.

```sh
make diff TARGET=io PACKAGE=io SYMBOL=pipe.write
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/io/pipe-endpoints-review
```

Evidence SHA-256: `678c97fd0c9f4dcb1a7cec76cd8f75f755637eb254301bad8ef28a5be573d75c`
