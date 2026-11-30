namespace GoLean.Encoding.Json

inductive ReadOutcome where
  | ok | eof | other
  deriving DecidableEq

/-- The inputs are the outcomes of ReadValue and the subsequent ReadToken.
https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/value.go#L96-L103 -/
def valueIsValid (value next : ReadOutcome) : Bool :=
  value == .ok && next == .eof

theorem valueIsValid_exactlyOne (value next : ReadOutcome) :
    valueIsValid value next = true ↔ value = .ok ∧ next = .eof := by
  cases value <;> cases next <;> decide

end GoLean.Encoding.Json
