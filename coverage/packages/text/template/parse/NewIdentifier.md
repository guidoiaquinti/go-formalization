# Independent review of `text/template/parse.NewIdentifier`

**Verdict: FAITHFUL**

Evidence SHA-256: `df2ce28221102fc2a7f90c8df796411a84e81803fd8345b4ba8c70d7f603c3c1`

Pinned Go initializes the canonical identifier tag, zero position, nil tree and exact identifier bytes. The Lean theorem proves all four fields for every modeled identifier and supplied identity. The comparison calls the constructor directly and checks that two live results for the same input are distinct. Allocation identity is supplied by the caller in the Lean model.

The comparison passed 51,108 profiles on Go 1.27.0, Darwin arm64. It included 108 fixed profiles and 17,000 per PCG seed pair (17,0), (103,0), and (2027,0). The native reviewer control checked empty and raw-byte names and rejected both a trimming constructor and a constructor that returned a reused pointer.

[Model](../../../../../lean/GoLean/Text/Template/Parse/IdentifierNode.lean) · [Comparison](../../../../../difftest/text/template/parse/identifier-node/check.go) · [Reviewer control](../../../../../difftest/text/template/parse/identifier-node/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=NewIdentifier
```
