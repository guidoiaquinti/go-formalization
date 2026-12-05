# Independent review of `reflect.Value.capNonSlice`

**Verdict: FAITHFUL**

Evidence SHA-256: `1fa3f3a5d4c2e70fc0bf915daa23bebcd8bf954a6bc57929bc14a0a592c056ee`

The pinned helper returns an array's length from its type. For a pointer,
it checks the element kind and uses the array element type's length,
so a nil array pointer behaves like a live pointer of the same type.
Channels return capacity independently of occupancy. A nonarray pointer
panics with a string, while unsupported kinds panic with a ValueError
whose method is `reflect.Value.Cap` and whose kind is the original kind.
In particular, the exact helper rejects slices and the public Cap
supports them through its separate fast path. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L1147-L1177)

The six registered theorems characterize these decisions with the
type length, allocation capacity, and current occupancy supplied as
separate model inputs. The comparison derives those values from ordinary
Go arrays and channels. It exercises nil and live array pointers, all
occupancies for capacities zero through eight, open and closed channels,
named and directional channels, an unexported channel field, and both
panic classes. It checks the exact same-package entry point and uses no
representation-level probes. Concurrent channel operations are outside the
claimed scope. [Model](../../../lean/GoLean/Reflect/CapNonSlice.lean) · [Comparison](../../../difftest/reflect/cap-non-slice/check.go)

The independent reviewer control uses 17 ordinary observations and
asserts these mismatch counts.

| Implementation | Mismatches |
| --- | ---: |
| Pinned helper | 0 |
| Use channel occupancy as capacity | 3 |
| Return zero for nil array pointers | 1 |
| Use the public Cap method, including its slice fast path | 1 |
| Report a ValueError for a nonarray pointer | 2 |
| Replace the original kind in the unsupported-kind ValueError | 3 |

The exact comparison passed 396 deterministic profiles and the control
replay passed on Go 1.27.0 darwin/arm64. Neither uses random seeds.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=Value.capNonSlice
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/cap-non-slice/control
```

[Runnable reviewer control](../../../difftest/reflect/cap-non-slice/control/main.go) · [Control fixtures](../../../difftest/reflect/cap-non-slice/control/testdata/control_test.go)
