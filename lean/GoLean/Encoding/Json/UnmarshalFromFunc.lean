namespace GoLean.Encoding.Json

/-- Callback validation and recovery from Go 1.27.0
encoding/json/v2/arshal_funcs.go:290–331. EOF detection and SkipUntil
are delegated. Errors represent the observable routing categories. -/
def unmarshalFromFunc (legacy atEOF : Bool) (before after : Nat × Nat)
    (callbackError : Option String) (skipUntil : Nat × Nat → Option String) : String :=
  if before.1 == 1 && atEOF then "eof"
  else
    let err := if callbackError.isNone &&
        (before.1 != after.1 || before.2 + 1 != after.2) then
      some "singular"
    else callbackError
    match err with
    | none => "ok"
    | some cause =>
      if cause == "unsupported" && before == after then "fallback"
      else
        let cause := if cause == "unsupported" then "mutation" else cause
        if legacy then (skipUntil (before.1, before.2 + 1)).getD cause
        else if cause == "syntax" || cause == "io" then cause
        else "semantic " ++ cause

theorem unmarshalFromFunc_unsupported (legacy : Bool) (before after : Nat × Nat)
    (skipUntil : Nat × Nat → Option String) :
    unmarshalFromFunc legacy false before after (some "unsupported") skipUntil =
      if before = after then "fallback"
      else if legacy then (skipUntil (before.1, before.2 + 1)).getD "mutation"
      else "semantic mutation" := by
  by_cases same : before = after <;> simp [unmarshalFromFunc, same]

theorem unmarshalFromFunc_earlyEOF (legacy : Bool) (length : Nat) (after : Nat × Nat)
    (callbackError : Option String) (skipUntil : Nat × Nat → Option String) :
    unmarshalFromFunc legacy true (1, length) after callbackError skipUntil = "eof" := rfl

end GoLean.Encoding.Json
