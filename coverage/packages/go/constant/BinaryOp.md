# Independent review of `go/constant.BinaryOp`

**Verdict: FAITHFUL**

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/BinaryOp.lean) · [Comparison](../../../../difftest/go/constant/binary-op/check.go)

Evidence SHA-256: `29b1240b0b050d32568bf47b65134193f87a0bbedabad8b3dc5bb20b2ba04efd`

I compared the pinned Go 1.27.0 `value.go` dispatch with the Lean model. Go first matches operand representations and then dispatches on the matched carrier and token. Forced division of two native int64 carriers wraps the minimum value divided by minus one. The same operands with a wide second carrier produce the positive wide result. Ordinary integer quotient produces a rational carrier. The float branch rounds at its working precision and uses canonical zero or Unknown where applicable. Complex arithmetic invokes the corresponding scalar operations on cross terms and uses the squared magnitude as the divisor.

The same-package differential replay passed on darwin/arm64 with Lean 4.35.0. It compared 7,488 boundary rows and 60,000 sampled rows across seeds 17, 2718 and 65537. The cases compare exact result carriers and contents, or a panic. The independent control spells out 16 expected outcomes and checks both pinned Go and Lean. It distinguishes wrapping from promoted division, rational from forced integer division, signed remainder, noncommutative promotion, float promotion and canonical zero, raw string bytes, boolean conjunction, complex cross terms and division by zero, and precedence of the invalid, Unknown and token cases. Six altered dispatches are replayed through the Lean driver, each producing its specified incorrect result for the original fixture.

```sh
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/constant/binary-op/check.go
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/constant/binary-op/review/main.go
```

The model covers the registered operand representations, supported operations, and panic outcomes. Runtime panic payloads, backing identity, and nested complex components are outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
