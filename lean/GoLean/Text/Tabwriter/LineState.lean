import GoLean.Text.Tabwriter.CellState

namespace GoLean.Text.Tabwriter

structure LineSlot where
  capacity : Nat
  reused : Bool

/-- Go 1.27.0, src/text/tabwriter/tabwriter.go:111–133.
The prior length is absent for the first line. The slot is absent when the
outer slice must grow. A reused slot is resliced to length zero. -/
def addLine (flushed : Bool) (priorLength reusableCapacity : Option Nat) : LineSlot :=
  let slot := ⟨reusableCapacity.getD 0, reusableCapacity.isSome⟩
  if !flushed && slot.capacity < priorLength.getD 0 then ⟨priorLength.getD 0, false⟩ else slot

structure ResetState where
  bufferLength : Nat
  bufferCapacity : Nat
  pos : Nat
  cell : Cell
  closer : Nat
  lineCount : Nat
  firstSlot : Option Nat
  widthsLength : Nat
  widthsCapacity : Nat

/-- Go 1.27.0, src/text/tabwriter/tabwriter.go:136–144. -/
def resetWriter (state : ResetState) : ResetState × LineSlot :=
  let cleared := { state with
    bufferLength := 0
    pos := 0
    cell := ⟨0, 0, false⟩
    closer := 0
    lineCount := 1
    widthsLength := 0 }
  (cleared, addLine true none state.firstSlot)

theorem addLine_flushed (prior reusable : Option Nat) :
    addLine true prior reusable = ⟨reusable.getD 0, reusable.isSome⟩ := rfl

theorem addLine_grows (prior reusable : Option Nat) (larger : reusable.getD 0 < prior.getD 0) :
    addLine false prior reusable = ⟨prior.getD 0, false⟩ := by
  simp [addLine, larger]

theorem resetWriter_state (state : ResetState) :
    resetWriter state =
      (⟨0, state.bufferCapacity, 0, ⟨0, 0, false⟩, 0, 1, state.firstSlot, 0, state.widthsCapacity⟩,
        ⟨state.firstSlot.getD 0, state.firstSlot.isSome⟩) := rfl

end GoLean.Text.Tabwriter
