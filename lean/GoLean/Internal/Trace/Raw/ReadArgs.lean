import GoLean.Internal.Trace.Raw.ReadArg

namespace GoLean.Internal.Trace.Raw

inductive ArgsError where
  | argument (code : Nat)
  | nameMismatch
  | trailingText

/-- Go 1.27.0, src/internal/trace/raw/textreader.go:141–159.
Errors carry no partial results. The empty successful list represents nil. -/
def readArgs (line : List Nat) : List (List Nat) → Except ArgsError (List Nat)
  | [] => if (trimTokenSpace line).isEmpty then .ok [] else .error .trailingText
  | name :: names => do
    let arg := readArg line
    if arg.code != 0 then throw (.argument arg.code)
    if arg.name != name then throw .nameMismatch
    return arg.value :: (← readArgs arg.rest names)

theorem readArgs_length (line : List Nat) (names : List (List Nat)) (values : List Nat)
    (success : readArgs line names = .ok values) : values.length = names.length := by
  induction names generalizing line values with
  | nil =>
    unfold readArgs at success
    split at success <;> simp_all
  | cons name names ih =>
    simp only [readArgs] at success
    split at success
    · contradiction
    · split at success
      · contradiction
      · cases h : readArgs (readArg line).rest names with
        | error code => simp [h, bind, Except.bind] at success
        | ok tail =>
          simp [h, bind, Except.bind, pure, Except.pure] at success
          subst values
          simp [ih _ _ h]

end GoLean.Internal.Trace.Raw
