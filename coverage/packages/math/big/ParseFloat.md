# Independent review of `math/big.ParseFloat`

**Verdict: FAITHFUL**

Checked the fresh result against the same pinned grammar, precision and rounding mode. The registered empty-input theorem certifies the EOF message. The scoped kernel audit checked the registered theorem declarations and their dependency closure.

On Darwin/arm64 the focused Lean build and pinned Go 1.27.0 replay passed 1,554 fixed cases and 60,000 base-auto cases with seeds 17, 2718 and 65537. For SetString the fixed comparison includes the 1,185 base-auto inputs. The scope is ordinary bounded ASCII input, fresh nonnil receivers and selected valid precisions and modes. Receiver state after a nil result, exponent overflow and non-ASCII input are outside scope.

Eight literal fixtures checked signed infinity, negative zero, an inferred hexadecimal fraction, halfway rounding with signed accuracy, and missing input diagnostics. An additional 256 rows exercised all 128 ASCII suffixes after the digit `1`, in inferred base and explicit base 10. The original quote implementation disagreed on 60 rows. After the quote fix, all literal and ASCII suffix rows agreed. Temporarily restoring the old quoting behavior and allowing the SetString driver to pass through a failed Parse result produced 142 failing rows. The restored control passed all 264 rows.

```sh
(cd lean && lake build godiff-math-big-float-parse)
export GOTOOLCHAIN="go$(cat .go-version)" GOWORK=off
go run ./difftest/math/big/float-parse/check.go
go run ./difftest/math/big/float-parse/review/main.go
```

Evidence SHA-256: `3d658cdf3e6269e5bc726bc89cbce65a09c0b003c2f0ca18bf472cf28ee4e351`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0b366b9feed4c155b071aae352b16d84c97ae27133acce61537529ac556e397b`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f0a6796d89825d64364c6499f4d1ce433c39059eca02cdb87740806967553b73`.

I independently replayed 1,488 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed, and the scoped files match the isolated evidence. The previously documented input limits remain in effect. Previous digest `6f8abc71424286fc23e2be8d94c1275077a83ee868b8c73b7966dc8491176086`.
