import GoLean.Text.Tabwriter.LineState

namespace GoLean.Text.Tabwriter

structure WriterConfig where
  output : Nat
  minWidth : Int
  tabWidth : Int
  padding : Int
  padBytes : List Nat
  flags : Nat

/-- Go 1.27.0, src/text/tabwriter/tabwriter.go:209–229.
The output token represents the exact io.Writer retained in the configuration.
None represents rejection before any mutation. -/
def initWriter (old : ResetState) (output : Nat) (minWidth tabWidth padding : Int)
    (pad flags : Nat) : Option (WriterConfig × ResetState × LineSlot) :=
  if minWidth < 0 ∨ tabWidth < 0 ∨ padding < 0 then none
  else
    let alignment := if pad = 9 then flags - flags % 2 else flags
    let (state, slot) := resetWriter old
    some (⟨output, minWidth, tabWidth, padding, List.replicate 8 pad, alignment⟩, state, slot)

/-- Go 1.27.0, src/text/tabwriter/tabwriter.go:599–601. -/
def newWriter (output : Nat) (minWidth tabWidth padding : Int) (pad flags : Nat) :
    Option (WriterConfig × ResetState × LineSlot) :=
  initWriter ⟨0, 0, 0, ⟨0, 0, false⟩, 0, 0, none, 0, 0⟩
    output minWidth tabWidth padding pad flags

theorem initWriter_negative (old : ResetState) (output : Nat) (minWidth tabWidth padding : Int)
    (pad flags : Nat) (negative : minWidth < 0 ∨ tabWidth < 0 ∨ padding < 0) :
    initWriter old output minWidth tabWidth padding pad flags = none := by
  simp [initWriter, negative]

theorem initWriter_tab (old : ResetState) (output : Nat) (minWidth tabWidth padding : Int)
    (flags : Nat) (valid : ¬ (minWidth < 0 ∨ tabWidth < 0 ∨ padding < 0)) :
    (initWriter old output minWidth tabWidth padding 9 flags).map (fun r => r.1.flags) =
      some (flags - flags % 2) := by
  simp [initWriter, valid]

theorem newWriter_fromZero (output : Nat) (minWidth tabWidth padding : Int) (pad flags : Nat) :
    newWriter output minWidth tabWidth padding pad flags =
      initWriter ⟨0, 0, 0, ⟨0, 0, false⟩, 0, 0, none, 0, 0⟩
        output minWidth tabWidth padding pad flags := rfl

end GoLean.Text.Tabwriter
