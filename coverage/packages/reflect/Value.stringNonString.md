# Independent review of `reflect.Value.stringNonString`

**Verdict: FAITHFUL**

Evidence SHA-256: `8126d967bd86ffa1051c371a5c5c4f7e251c62a2ab90d6ce57d5a90cac57197a`

The pinned helper returns `<invalid Value>` before inspecting a type.
For every valid kind it takes the descriptor from `Type.String` and adds
the same angle brackets and ` Value` suffix. Its ordinary caller handles
String kinds separately, but a direct call to this helper still prints the
descriptor. The Lean model takes the descriptor as input and proves both
formatting branches, with the direct builtin-string result as a special
case. It has no payload input. Type descriptor formation is outside the
model scope. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L2454-L2469) · [Lean model](../../../lean/GoLean/Reflect/StringNonString.lean)

The differential check directly invokes the private method through a
same-package bridge. It first compares the descriptors of real Go values
against independently specified literals. The expected wrapper then
uses those literals. The cases include invalid, typed nil, readonly,
Unicode, interface and instantiated generic values and distinct payloads
that share a descriptor. The Go comparison also asserts that no underlying
Stringer runs. [Comparison](../../../difftest/reflect/string-non-string/check.go)

The independent reviewer control uses 14 ordinary inputs, including
two values with the same Stringer type and an interface containing a
Stringer. It checks the returned text and verifies that the helper
neither invokes a payload method nor panics.

| Implementation | Mismatches |
| --- | ---: |
| Pinned helper | 0 |
| Use the public String fast path | 3 |
| Format Kind instead of Type | 10 |
| Invoke Stringer and discard its result | 3 |
| Read Type before the invalid guard | 1 |
| Omit the Value suffix on valid values | 13 |

The exact comparison passed 94 deterministic profiles and the control
replay passed on Go 1.27.0 darwin/arm64. Neither uses random seeds.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=Value.stringNonString
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/string-non-string/control
```

[Runnable reviewer control](../../../difftest/reflect/string-non-string/control/main.go) · [Control fixtures](../../../difftest/reflect/string-non-string/control/testdata/control_test.go)
