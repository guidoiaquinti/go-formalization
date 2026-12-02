import GoLean.Encoding.Json.UnmarshalErrorBeforeSkipping

namespace GoLean.Encoding.Json

/-- Go 1.27.0 encoding/json/v2/errors.go:195–203. After constructing
the diagnostic, Go uses the same legacy error-selection rule as the
before-value helper, with SkipValueRemainder as the operation. -/
def newUnmarshalErrorAfterWithSkipping (legacy : Bool) (diagnostic : α)
    (state : σ) (skipRemainder : σ → σ × Option ε) : Except ε α × σ :=
  newUnmarshalErrorBeforeWithSkipping legacy diagnostic state skipRemainder

theorem newUnmarshalErrorAfterWithSkipping_modern (diagnostic : α) (state : σ)
    (skip : σ → σ × Option ε) :
    newUnmarshalErrorAfterWithSkipping false diagnostic state skip = (.ok diagnostic, state) := rfl

theorem newUnmarshalErrorAfterWithSkipping_partialFailure
    (diagnostic : α) (state next : σ) (err : ε) :
    newUnmarshalErrorAfterWithSkipping true diagnostic state (fun _ => (next, some err)) =
      (.error err, next) := rfl

end GoLean.Encoding.Json
