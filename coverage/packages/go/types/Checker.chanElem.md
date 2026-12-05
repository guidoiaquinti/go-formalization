# Independent review of `go/types.Checker.chanElem`

**Verdict: FAITHFUL**

Evidence SHA-256: `24ea9a344cf49a446077c75ebd43cda2fdfdf66e3502100beb0c99028f9c1a6f`

The model starts from the ordered resolved terms used by the pinned checker. It checks the operation against each term's channel direction before comparing its element identity with the prior compatible terms. This reproduces the scoped behavior for ordinary channels and the exact-term constraints, including an incompatibility preceding a later direction failure. Element IDs in the fixture use Go type identity, so named element types sharing an underlying type remain distinct. [Pinned entry point](https://github.com/golang/go/blob/go1.27.0/src/go/types/expr.go#L198-L234) · [Pinned term comparison](https://github.com/golang/go/blob/go1.27.0/src/go/types/under.go#L80-L128) · [Lean model](../../../lean/GoLean/Go/Types/CheckerChannelElement.lean)

The differential check covers 1,464 deterministic profiles and compares either the actual result type or the operation code, diagnostic cause and position. It also checks the unchanged native operand. The control checks nine independent witnesses. A rebuilt runner treating send-only terms as bidirectional returned `elem:1` for receive at offset 2, where the direct Go and restored Lean executions returned `receive:send-only@2`. [Go fixture](../../../difftest/go/types/checker-channel-element/testdata/checker_channel_element_test.go) · [Reviewer control](../../../difftest/go/types/checker-channel-element/review/main.go)

Both checks passed on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The verdict applies after type-set normalization. General type construction and diagnostic wording remain outside the modeled domain.

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=Checker.chanElem
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/checker-channel-element/review
```
