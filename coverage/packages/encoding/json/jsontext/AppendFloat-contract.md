# AppendFloat non-finite input

The [Go 1.27.0 public documentation](https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/value.go#L19-L35)
specifies the JSON strings `"NaN"`, `"Infinity"` and `"-Infinity"`.
The darwin/arm64 build emits the unquoted byte sequences `NaN`, `+Inf`
and `-Inf` at both 32- and 64-bit precision. All six outputs fail
`encoding/json.Valid`. The wrapper delegates to the wire formatter, which
passes these values through to the strconv formatter.

From the repository root, run the original contract (expected failure on the pin)
and the pinned replay (expected success).

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/encoding/json/jsontext/append-float/contract
GOTOOLCHAIN=go1.27.0 go run ./difftest/encoding/json/jsontext/append-float/contract -replay
```

The [model](../../../../../lean/GoLean/Encoding/Json/Wire/NumberFormat.lean)
and [comparison](../../../../../difftest/encoding/json/internal/jsonwire/number-format/check.go)
cover the observed bytes. Go issue [#79928](https://github.com/golang/go/issues/79928)
discusses the intended API policy. Its closing
[commit](https://go.googlesource.com/go/+/4f965ecb1bbf9e3a32c215c08de76034948d32bf)
updates the v2 Marshal documentation.
