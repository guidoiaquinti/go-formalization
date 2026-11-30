# Token integer error at overflow boundaries

On Go 1.27.0 darwin/arm64, `Float(0x1p63).Int()` returns
`9223372036854775807` with a nil error, and `Float(0x1p64).Uint()` returns
`18446744073709551615` with a nil error. The exact decimal representations
read from a decoder return the same saturated values with errors matching
`strconv.ErrRange`. Typed tokens at the immediately lower and higher
binary64 values report the expected results.

The typed branch checks for a value strictly greater than the largest
integer. In the floating-point comparison the integer bounds round to
2^63 and 2^64, respectively. At equality, the conversion helpers have
already saturated, but the range check returns false. See the pinned
[Token.Int](https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/token.go#L452-L507)
and [Token.Uint](https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/token.go#L535-L586)
implementations.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/encoding/json/jsontext/numeric-token-accessors/contract
GOTOOLCHAIN=go1.27.0 go run ./difftest/encoding/json/jsontext/numeric-token-accessors/contract -replay
```

The original contract exits with failure on the pinned Go build. The replay
passes and asserts both discrepancies and their neighboring controls.
The [model](../../../../../lean/GoLean/Encoding/Json/NumericTokenAccessors.lean)
and [comparison](../../../../../difftest/encoding/json/jsontext/numeric-token-accessors/check.go)
cover the pinned behavior.
