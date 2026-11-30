# Independent review of `math/big.Float.Parse`

**Verdict: FAITHFUL**

Checked the retained receiver and inferred base on a trailing byte, plus the signed infinity and missing-number exits. The registered theorems certify result presence and base for negative infinity and coexistence of a result with a trailing error. The scoped kernel audit checked the registered theorem declarations and their dependency closure.

On Darwin/arm64 the focused Lean build and pinned Go 1.27.0 replay passed 1,554 fixed cases and 60,000 base-auto cases with seeds 17, 2718 and 65537. For SetString the fixed comparison includes the 1,185 base-auto inputs. The scope is ordinary bounded ASCII input, fresh nonnil receivers and selected valid precisions and modes. Receiver state after a nil result, exponent overflow and non-ASCII input are outside scope.

Eight literal fixtures checked signed infinity, negative zero, an inferred hexadecimal fraction, halfway rounding with signed accuracy, and missing input diagnostics. An additional 256 rows exercised all 128 ASCII suffixes after the digit `1`, in inferred base and explicit base 10. The original quote implementation disagreed on 60 rows. After the quote fix, all literal and ASCII suffix rows agreed. Temporarily restoring the old quoting behavior and allowing the SetString driver to pass through a failed Parse result produced 142 failing rows. The restored control passed all 264 rows.

```sh
(cd lean && lake build godiff-math-big-float-parse)
export GOTOOLCHAIN="go$(cat .go-version)" GOWORK=off
go run ./difftest/math/big/float-parse/check.go
go run ./difftest/math/big/float-parse/review/main.go
```

Evidence SHA-256: `e7e44af082c29ca41718ee0444748b1fa10af3dede8ee315aef3a6b82dd60f78`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4c2e7b120ca03e5a8643d72b5c11dac9c70126c5146456fffe57f3cca8ff13ff`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4c5618ab6fe7d76d9a749095d99977661778b174ce59efe468bb71ca2803c0f1`.

I independently replayed 1,488 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed, and the scoped files match the isolated evidence. The previously documented input limits remain in effect. Previous digest `054ab21d2716ea7aed6d80cedbd87792846d6e62dd71910f1bd12b35732d5782`.
