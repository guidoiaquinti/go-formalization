# Independent review of `go/token.Pos.IsValid`

**Verdict: FAITHFUL**

The pinned value method compares the signed position with `NoPos`, which is zero. Its Lean theorem fixes the exact predicate for all signed inputs. Synthetic negative and unregistered values satisfy the accessor even without a position in a file set. They remain outside the registered file-position domain. The positive-only Lean mutant failed the theorem. [Pinned method](https://github.com/golang/go/blob/go1.27.0/src/go/token/position.go#L85-L94) · [Lean model](../../../../lean/GoLean/Go/Token/PositionIsValid.lean)

All 125,540 exact comparisons passed on Go 1.27.0 darwin/arm64. The corpus exhausts signed 16-bit values, adds four native signed word edges, and uses 20,000 profiles from each PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. Eight independent controls passed, including zero, both signed extrema, an ordinary negative value, registered file endpoints, and unregistered positive values. Requiring positive values failed two cases, and requiring registration in the fixture's file set failed five. [Comparison](../../../../difftest/go/token/token-is-keyword/check.go) · [Runnable control](../../../../difftest/go/token/token-is-keyword/review-pos-valid/main.go)

```sh
make diff TARGET=go/token PACKAGE=go/token SYMBOL=Pos.IsValid
```

The independent re-review used pinned Go 1.27.0 on darwin/arm64. The current exact replay passed 125,540 profiles and all eight reviewer controls. A Lean predicate requiring a positive value failed the biconditional. The native controls separately cover negative and unregistered values, which satisfy the pinned accessor independently of file-set membership.

Evidence SHA-256: `68811e0d9a1f6c53d24f64cf7f2c57b08c9cb22dd3a7ae468d8a9d0259214bf2`
