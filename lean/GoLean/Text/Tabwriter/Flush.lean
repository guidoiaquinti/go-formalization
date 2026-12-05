import GoLean.Text.Tabwriter.Format
import GoLean.Text.Tabwriter.EscapeWidth
import GoLean.Text.Tabwriter.HandlePanic

namespace GoLean.Text.Tabwriter

structure FlushOutcome where
  code : Nat
  writes : List (List Nat)
  state : ResetState

/-- Go 1.27.0, src/text/tabwriter/tabwriter.go:503–518.
The write transcript records attempted writes, including the failing write. -/
def flushNoDefers (bits : Nat) (config : FormatConfig) (strip : Bool)
    (buffer : List Nat) (lines : List (List FormatCell)) (state : ResetState)
    (mode failAt : Nat) : FlushOutcome :=
  let hasCurrent := 0 < state.cell.size
  let escaped := if hasCurrent && state.closer != 0 then
    endEscape bits strip ⟨state.cell.width, state.pos, state.closer⟩ buffer
    else some ⟨state.cell.width, state.pos, state.closer⟩
  match escaped with
  | none => ⟨3, [], state⟩
  | some current =>
    let finalized := if hasCurrent then
      let cell : FormatCell := ⟨⟨state.cell.size.toNat, current.width.toNat⟩, false⟩
      (lines.dropLast ++ [(lines.getLast?.getD []) ++ [cell]])
      else lines
    let beforeReset := if hasCurrent then
      { state with cell := ⟨0, 0, false⟩, pos := current.pos.toNat, closer := current.closer }
      else state
    let planned := (format config buffer finalized 0 0 0 finalized.length).2
    let (code, writes) := runWrites mode failAt planned
    ⟨code, writes, if code = 0 then (resetWriter beforeReset).1 else beforeReset⟩

/-- Go 1.27.0, src/text/tabwriter/tabwriter.go:494–499.
Output errors are returned after the deferred panic handler resets the writer.
The tested domain has valid offsets and no unexpected panic. -/
def flush (bits : Nat) (config : FormatConfig) (strip : Bool)
    (buffer : List Nat) (lines : List (List FormatCell)) (state : ResetState)
    (mode failAt : Nat) : FlushOutcome :=
  let outcome := flushNoDefers bits config strip buffer lines state mode failAt
  if outcome.code = 1 ∨ outcome.code = 2 then
    { outcome with state := (handlePanic outcome.state 0 "Flush" (.outputError outcome.code)).state }
  else outcome

/-- Go 1.27.0, src/text/tabwriter/tabwriter.go:488–490. -/
def publicFlush := flush

theorem publicFlush_delegates (bits : Nat) (config : FormatConfig) (strip : Bool)
    (buffer : List Nat) (lines : List (List FormatCell)) (state : ResetState)
    (mode failAt : Nat) :
    publicFlush bits config strip buffer lines state mode failAt =
      flush bits config strip buffer lines state mode failAt := rfl

theorem flushNoDefers_noLines (bits : Nat) (config : FormatConfig) (strip : Bool)
    (buffer : List Nat) (state : ResetState) (mode failAt : Nat)
    (empty : ¬ 0 < state.cell.size) :
    (flushNoDefers bits config strip buffer [] state mode failAt).writes = [] := by
  simp [flushNoDefers, empty, format_emptyRange, runWrites]
  split <;> try rfl
  split <;> rfl

theorem flush_preservesCode (bits : Nat) (config : FormatConfig) (strip : Bool)
    (buffer : List Nat) (lines : List (List FormatCell)) (state : ResetState)
    (mode failAt : Nat) :
    (flush bits config strip buffer lines state mode failAt).code =
      (flushNoDefers bits config strip buffer lines state mode failAt).code := by
  dsimp only [flush]
  split <;> rfl

end GoLean.Text.Tabwriter
