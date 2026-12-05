# Independent review of `reflect.rtype.Name`

**Verdict: FAITHFUL**

The pinned method exits early for unnamed types and otherwise scans the type display backwards. It counts every bracket byte, including brackets inside quoted struct tags, and stops at the first dot whose cumulative signed depth is zero. ASCII delimiter bytes are preserved under the model's valid UTF-8 character representation. The repaired boundary theorem specifies the exact suffix for arbitrary display strings through a separate cumulative-depth calculation. The no-boundary corollary proves full-name retention even when brackets do not balance. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L725-L742) · [Lean model](../../../lean/GoLean/Reflect/TypeName.lean)

The previous review found that rejecting excess closing brackets could satisfy the earlier registered equations. The same mutation now fails the boundary proof. An independent kernel check also establishes that the repaired boundary specification retains the entire display for the control's genuine right-bracket tag and that the mutant differs on that display. The restored model passed all 48 differential profiles and six independent controls on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The controls include visible package qualification for both imbalance directions and qualifier removal when a bracketed tag contains an interior dot but is balanced. [Go comparison](../../../difftest/reflect/type-name/check.go) · [Reviewer control](../../../difftest/reflect/type-name/review/main.go)

The review covers the pinned reverse scan and preserves its observed behavior on quoted struct tags. The runtime's construction of the display string, nil types, and raw descriptor layout are outside this scope.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.Name
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/type-name/review
```

Evidence SHA-256: `257751b09075e504b68e2045532b03856c1c18dc63a035aed6a8149680fb1217`
