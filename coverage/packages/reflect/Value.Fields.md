# Independent review of `reflect.Value.Fields`

**Verdict: FAITHFUL**

Evidence SHA-256: `e949d88ab35e847013912640a583a4435a35c0b98dc076b212ed5c2346b5ede3`

The pinned method obtains the receiver type before returning the iterator. It then visits direct fields by index, obtains both metadata and the live field value, and returns after the first false callback result. The Lean model proves the prefix property and both eager error branches. The fixture supplies selected metadata and payloads, and native Go checks full indexed metadata, access permissions, and aliasing. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L2652-L2670) · [Lean model](../../../lean/GoLean/Reflect/ValueFieldsIter.lean) · [Comparison](../../../difftest/reflect/value-fields-iter/check.go)

The exact check passed 504 deterministic profiles on Go 1.27.0 Darwin arm64. The independent Go control checks direct order with fields named out of alphabetical order, tag preservation, addressable mutation, a callback's change to a later field, stopping after the first false result, and eager rejection of a nonstruct. These observations distinguish reversed traversal and ignoring the callback's result. Arbitrary struct types and callback panics are outside the claim. [Control](controls/Value.Fields/main.go)

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=Value.Fields
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./coverage/packages/reflect/controls/Value.Fields
```
