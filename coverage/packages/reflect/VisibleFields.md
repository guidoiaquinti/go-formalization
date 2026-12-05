# Independent review of `reflect.VisibleFields`

**Verdict: FAITHFUL**

Evidence SHA-256: `e33e872d57376b61a8b3b037c4777cfd61d912a7dd0b8842434dd8548542a2b2`

The pinned walker visits fields in index preorder and prunes cycles along the active path. Its name table cancels equal-depth collisions and replaces deeper occurrences with a later shallower one. The Lean model states the equivalent output condition of a unique shallowest candidate and proves that filtering retains preorder. Concrete kernel witnesses cover equal-depth collisions, a later shallow match, a recursive edge, and a shared embedded type. The Go comparison checks original metadata and full index paths. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/reflect/visiblefields.go#L16-L104) · [Lean model](../../../lean/GoLean/Reflect/VisibleFields.lean) · [Comparison](../../../difftest/reflect/visible-fields/check.go)

The exact check passed 337 deterministic profiles on Go 1.27.0 Darwin arm64. The independent Go control checks a pair of embedded structs with an ambiguous field, then a later direct tagged field that overrides the ambiguity, and a recursive pointer embed. Choosing the first match would incorrectly expose the ambiguous field, and reusing a stale path would fail the direct override check. Panic behavior for nil and nonstruct types is checked in Go. [Control](controls/VisibleFields/main.go)

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=VisibleFields
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./coverage/packages/reflect/controls/VisibleFields
```
