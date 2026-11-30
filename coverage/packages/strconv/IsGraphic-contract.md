# Contract check for `strconv.IsGraphic`

Go 1.27.0 on darwin/arm64 reports both `-65376` and `-2147483488` as graphic. The independent check expects false because negative integers have no Unicode character category and `unicode.IsGraphic` rejects them. The check includes neighboring negative values and the positive U+00A0 counterpart.

Run the original assertion and the pinned replay from the repository root.

```sh
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/strconv/print-classification/contract
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/strconv/print-classification/contract -replay
```

The original assertion exits unsuccessfully on two of eight cases. The pinned replay passes. The compiled Lean comparison checks 1,305,187 rows and preserves all 40 observed negative disagreements. These include the 16 discrepant low words in each of two exhaustive negative windows and eight additional seeded rows.

The Lean proof establishes that for every negative input, the print check returns false and the graphic check uses the input modulo 65,536 against the extra-space table. It also proves the concrete result for `-65376`. Confirming the public contract for negative values remains open. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/strconv/quote.go#L561-L580) · [Model and comparison](../../../difftest/strconv/print-classification/check.go)
