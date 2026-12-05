# Independent review of `reflect.Value.lenNonSlice`

**Verdict: FAITHFUL**

Evidence SHA-256: `5b51fc10d8d966bd2af81c7ceecf468659cf5c480b04c6f7f6762a40a3dd486c`

The pinned helper returns the array type length for arrays and pointers to
arrays, including nil pointers. Channels use their queued element count,
maps use current cardinality, and strings use byte length. Nonarray
pointers panic with a string. Other unsupported kinds panic with a
ValueError carrying the method and receiver kind. The exact helper
rejects slices, which public Len accepts through a separate fast path.
[Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L1855-L1888)

The seven registered theorems characterize these branches using independent
lengths, occupancies, cardinalities, and raw bytes. The exact same-package
Go bridge checks ordinary and named arrays, nil and live pointers,
directional and closed channels, maps after insertion, replacement and
deletion, and multibyte and malformed strings. Native Go values supply
the expected lengths. Typed panic outcomes and method names are observed
directly. The scope excludes representation details and concurrent
channel operations. [Model](../../../lean/GoLean/Reflect/LenNonSlice.lean) · [Comparison](../../../difftest/reflect/len-non-slice/check.go)

The independent reviewer control uses 21 observations and checks the same
map Value before and after changes to its cardinality. It asserts these
mismatch counts.

| Implementation | Mismatches |
| --- | ---: |
| Pinned helper | 0 |
| Use channel capacity as length | 3 |
| Return zero for nil array pointers | 1 |
| Use the public Len method, including its slice fast path | 1 |
| Report a ValueError for a nonarray pointer | 2 |
| Replace the original kind in the unsupported-kind ValueError | 3 |
| Count Unicode runes instead of string bytes | 2 |
| Cache the map's first observed cardinality | 2 |

The exact comparison passed 428 deterministic profiles and the control
replay passed on Go 1.27.0 darwin/arm64. Neither uses random seeds.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=Value.lenNonSlice
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/len-non-slice/control
```

[Runnable reviewer control](../../../difftest/reflect/len-non-slice/control/main.go) · [Control fixtures](../../../difftest/reflect/len-non-slice/control/testdata/control_test.go)
