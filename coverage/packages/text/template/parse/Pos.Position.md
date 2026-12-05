# Independent review of `text/template/parse.Pos.Position`

**Verdict: FAITHFUL**

Evidence SHA-256: `10d263d10212047a3efea659dddadf43fe26233c39fbadffe2c9c37cda4492fe`

The pinned Go method returns its signed receiver directly. The Lean theorem quantifies over all modeled integers and states that identity. The comparison calls the exact Go method and checks both Go and Lean against the input.

Go 1.27.0 on Darwin arm64 passed 260 fixed values and 51,000 sampled native integers using PCG seed pairs (17,0), (103,0), and (2027,0). The reviewer control passed on the native minimum, maximum, −1, 0, and 1. The constant-zero mutant failed four of those five cases.

[Model](../../../../../lean/GoLean/Text/Template/Parse/NodeType.lean) · [Comparison](../../../../../difftest/text/template/parse/node-type/check.go) · [Control](../../../../../difftest/text/template/parse/node-type/review/main.go)

```sh
make diff TARGET=text/template/parse PACKAGE=text/template/parse SYMBOL=Pos.Position
```
