import GoLean.Text.Tabwriter.LineState

namespace GoLean.Text.Tabwriter

inductive Recovered where
  | none
  | outputError (errorToken : Nat)
  | other (formatted : String)

structure PanicOutcome where
  state : ResetState
  errorToken : Nat
  repanic : Option String

/-- Go 1.27.0, src/text/tabwriter/tabwriter.go:470–484.
Error tokens represent the original errors, with zero representing nil. -/
def handlePanic (state : ResetState) (previous : Nat) (operation : String)
    (recovered : Recovered) : PanicOutcome :=
  let reset := if operation = "Flush" then (resetWriter state).1 else state
  match recovered with
  | .none => ⟨state, previous, none⟩
  | .outputError err => ⟨reset, err, none⟩
  | .other message => ⟨reset, previous, some ("tabwriter: panic during " ++ operation ++ " (" ++ message ++ ")")⟩

theorem handlePanic_noPanic (state : ResetState) (previous : Nat) (operation : String) :
    handlePanic state previous operation .none = ⟨state, previous, none⟩ := rfl

theorem handlePanic_flushOutput (state : ResetState) (previous err : Nat) :
    handlePanic state previous "Flush" (.outputError err) = ⟨(resetWriter state).1, err, none⟩ := rfl

theorem handlePanic_unexpected (state : ResetState) (previous : Nat) (operation message : String) :
    (handlePanic state previous operation (.other message)).repanic =
      some ("tabwriter: panic during " ++ operation ++ " (" ++ message ++ ")") := rfl

end GoLean.Text.Tabwriter
