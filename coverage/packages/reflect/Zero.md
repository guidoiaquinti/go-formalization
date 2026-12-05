# Independent review of `reflect.Zero`

**Verdict: FAITHFUL**

Evidence SHA-256: `ddfd86280bd953abe5edeb7f07c6bacdd290a2b607b57e4c7f615c03b073773c`

The pinned source panics for a nil Type. For every other input in the claim it uses the requested descriptor, returns a typed zero and grants neither addressability nor settability. The Lean model gives the panic and descriptor equations and proves zero payloads for arrays, pairs, and nilable fixture types. The Go comparison uses native typed zero variables, exact type identity, recursive payload observations and the exact nil-type panic. Internal storage representation is outside scope. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L3167-L3187) · [Lean model](../../../lean/GoLean/Reflect/Zero.lean) · [Comparison](../../../difftest/reflect/zero/check.go)

The exact check passed 42 deterministic cases on Go 1.27.0 Darwin arm64. The independent control checks the nil-type panic and native typed zero values for a named integer, a nil slice, a nested aggregate, and a 1,025-byte array. Erasing named identity fails one case and returning an addressable Value fails all four valid-type cases. [Control](controls/Zero/main.go)

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=Zero
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./coverage/packages/reflect/controls/Zero
```
