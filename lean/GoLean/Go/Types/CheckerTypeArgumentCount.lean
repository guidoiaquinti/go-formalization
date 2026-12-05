namespace GoLean.Go.Types.CheckerTypeArgumentCount

inductive Outcome where
  | valid
  | diagnostic (position : Nat) (message : String)
  | panic (message : String)
  deriving DecidableEq

private def report (checker : Bool) (position : Nat) (message : String) : Outcome :=
  if checker then .diagnostic position message else .panic (s!"{position}: " ++ message)

/-- Pinned Go 1.27.0, go/types/instantiate.go:198–217.
A diagnostic outcome represents WrongTypeArgCount and a false return
from a Checker with a diagnostic callback. -/
def validateTArgLen (checker : Bool) (position : Nat) (name : String) (want got : Nat) :
    Outcome :=
  if got < want then
    report checker position s!"not enough type arguments for type {name}: have {got}, want {want}"
  else if want < got then
    report checker position s!"too many type arguments for type {name}: have {got}, want {want}"
  else .valid

theorem validateTArgLen_equal (checker : Bool) (position count : Nat) (name : String) :
    validateTArgLen checker position name count count = .valid := by
  simp [validateTArgLen]

theorem validateTArgLen_short (checker : Bool) (position want got : Nat) (name : String)
    (short : got < want) :
    validateTArgLen checker position name want got =
      (if checker then
        .diagnostic position s!"not enough type arguments for type {name}: have {got}, want {want}"
      else .panic (s!"{position}: " ++ s!"not enough type arguments for type {name}: have {got}, want {want}")) := by
  simp [validateTArgLen, short, report]

theorem validateTArgLen_excess (checker : Bool) (position want got : Nat) (name : String)
    (excess : want < got) :
    validateTArgLen checker position name want got =
      (if checker then
        .diagnostic position s!"too many type arguments for type {name}: have {got}, want {want}"
      else .panic (s!"{position}: " ++ s!"too many type arguments for type {name}: have {got}, want {want}")) := by
  have notShort : ¬got < want := by omega
  simp [validateTArgLen, notShort, excess, report]

end GoLean.Go.Types.CheckerTypeArgumentCount
