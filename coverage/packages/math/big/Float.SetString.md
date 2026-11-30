# Independent review of `math/big.Float.SetString`

**Verdict: FAITHFUL**

Checked that success returns the original receiver and a true result. Trailing bytes discard the success result even when Parse retained a prefix. The registered theorem certifies the absence of a result for a particular trailing byte. The scoped kernel audit checked the registered theorem declarations and their dependency closure.

On Darwin/arm64 the focused Lean build and pinned Go 1.27.0 replay passed 1,554 fixed cases and 60,000 base-auto cases with seeds 17, 2718 and 65537. For SetString the fixed comparison includes the 1,185 base-auto inputs. The scope is ordinary bounded ASCII input, fresh nonnil receivers and selected valid precisions and modes. Receiver state after a nil result, exponent overflow and non-ASCII input are outside scope.

Eight literal fixtures checked signed infinity, negative zero, an inferred hexadecimal fraction, halfway rounding with signed accuracy, and missing input diagnostics. An additional 256 rows exercised all 128 ASCII suffixes after the digit `1`, in inferred base and explicit base 10. The original quote implementation disagreed on 60 rows. After the quote fix, all literal and ASCII suffix rows agreed. Temporarily restoring the old quoting behavior and allowing the SetString driver to pass through a failed Parse result produced 142 failing rows. The restored control passed all 264 rows.

```sh
(cd lean && lake build godiff-math-big-float-parse)
export GOTOOLCHAIN="go$(cat .go-version)" GOWORK=off
go run ./difftest/math/big/float-parse/check.go
go run ./difftest/math/big/float-parse/review/main.go
```

Evidence SHA-256: `9684e5bc6c43bc069efd6bc166fc9b1f8e30b859babbfd23c1905df37e8c2446`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `df5430d65e0c357dca448d48c5f70b3b01a5f415b939918269bf1207a6e28155`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `34486b49bd55d86e762d53ce145bf5543647c569897dc1da5ce6543c22f23040`.

I independently replayed 1,488 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed, and the scoped files match the isolated evidence. The previously documented input limits remain in effect. Previous digest `e97dcaf8c0330ef4f1f63d75e8e2f185a40c9d312b559f7a3e6c48667ebe3c36`.
