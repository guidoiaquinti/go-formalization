namespace GoLean.Encoding.Json

/-- Callback error routing in Go 1.27.0 encoding/json/v2/arshal_funcs.go:209–243.
Positions are encoder token-stack snapshots. Callback execution, error
classification, and error position construction are delegated. -/
def marshalToFunc (legacy : Bool) (before after : Nat × Nat)
    (callbackError : Option String) : String :=
  let err := if callbackError.isNone &&
      (before.1 != after.1 || before.2 + 1 != after.2) then
    some "singular"
  else callbackError
  match err with
  | none => "ok"
  | some cause =>
    if cause == "unsupported" && before == after then "skip"
    else
      let cause := if cause == "unsupported" then "mutation" else cause
      if legacy then "legacy " ++ cause
      else if cause == "io" then cause
      else "semantic " ++ cause

theorem marshalToFunc_unsupported (legacy : Bool) (before after : Nat × Nat) :
    marshalToFunc legacy before after (some "unsupported") =
      if before = after then "skip"
      else if legacy then "legacy mutation" else "semantic mutation" := by
  by_cases same : before = after <;> simp [marshalToFunc, same]

theorem marshalToFunc_complete (legacy : Bool) (depth length : Nat) :
    marshalToFunc legacy (depth, length) (depth, length + 1) none = "ok" := by
  simp [marshalToFunc]

end GoLean.Encoding.Json
