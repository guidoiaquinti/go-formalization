import GoDiff.Math.Bits.Tuple
import GoLean.Text.Tabwriter.HandlePanic

open GoLean.Text.Tabwriter

def main : IO Unit := runTuple fun row => do
  let [op, kind, value] := row | throw (IO.userError "expected operation, panic kind, and value")
  let operation := if op = 0 then "Flush" else if op = 1 then "Write" else "Other"
  let recovered := match kind with
    | 0 => Recovered.none
    | 1 => .outputError value.toNat
    | _ => .other (toString value)
  let state := ResetState.mk 2 4 1 ⟨2, 1, true⟩ 255 1 (some 3) 2 5
  let got := handlePanic state 2 operation recovered
  let s := got.state
  return s!"{s.bufferLength} {s.pos} {s.cell.size} {s.cell.width} {s.cell.htab} {s.closer} {s.lineCount} {s.widthsLength}|{got.errorToken}|{got.repanic.getD "-"}"
