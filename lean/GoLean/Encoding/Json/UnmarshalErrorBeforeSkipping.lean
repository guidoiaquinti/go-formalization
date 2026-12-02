namespace GoLean.Encoding.Json

/-- Go 1.27.0 encoding/json/v2/errors.go:152–160.
The constructed diagnostic and the skip operation are supplied. The skip
supplies the resulting state even when it fails. -/
def newUnmarshalErrorBeforeWithSkipping (legacy : Bool) (before : α) (state : σ)
    (skip : σ → σ × Option ε) : Except ε α × σ :=
  if legacy then
    let (next, failed) := skip state
    (failed.elim (.ok before) Except.error, next)
  else (.ok before, state)

theorem newUnmarshalErrorBeforeWithSkipping_modern (before : α) (state : σ)
    (skip : σ → σ × Option ε) :
    newUnmarshalErrorBeforeWithSkipping false before state skip = (.ok before, state) := rfl

theorem newUnmarshalErrorBeforeWithSkipping_failure (before : α) (state next : σ) (err : ε) :
    newUnmarshalErrorBeforeWithSkipping true before state (fun _ => (next, some err)) =
      (.error err, next) := rfl

end GoLean.Encoding.Json
