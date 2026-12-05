import GoDiff.Math.Bits.Tuple
import GoLean.Text.Tabwriter.LineState

open GoLean.Text.Tabwriter

private def capacity (n : Int) : Option Nat := if n < 0 then none else some n.toNat

def main : IO Unit := runTuple fun row => do
  let [flushed, prior, reusable, first, bufCap, widthsCap] := row
    | throw (IO.userError "expected flush flag, line capacities and slice capacities")
  let slot := addLine (flushed != 0) (capacity prior) (capacity reusable)
  let state := ResetState.mk 2 bufCap.toNat 1 ⟨2, 1, true⟩ 255
    (if prior < 0 then 0 else 1) (capacity first) 1 widthsCap.toNat
  let (reset, resetSlot) := resetWriter state
  return s!"{slot.capacity} {slot.reused}|{reset.bufferLength} {reset.bufferCapacity} {reset.pos} {reset.cell.size} {reset.cell.width} {reset.cell.htab} {reset.closer} {reset.lineCount} {resetSlot.capacity} {resetSlot.reused} {reset.widthsLength} {reset.widthsCapacity}"
