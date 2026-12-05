import GoDiff.Math.Bits.Tuple
import GoLean.Text.Tabwriter.CellState

open GoLean.Text.Tabwriter

private def renderCell (cell : Cell) : String :=
  s!"{cell.size},{cell.width},{if cell.htab then 1 else 0}"

def main : IO Unit := runTuple fun row => do
  let bits :: size :: width :: htab :: hard :: lineCount :: length :: rest := row
    | throw (IO.userError "expected cell, line count, and buffer")
  let cell := Cell.mk size width (htab != 0)
  let buffer := (rest.take length.toNat).map Int.toNat
  let text := (rest.drop length.toNat).map Int.toNat
  let lines := (List.range lineCount.toNat).map (fun i => [Cell.mk (Int.ofNat i) (Int.ofNat i + 1) false])
  let (updated, appended) := appendCell bits.toNat buffer text cell
  let (count, finished, current) := terminateCell lines cell (hard != 0)
  let display := String.intercalate "," (updated.map toString)
  let finish := String.intercalate ";" (finished.map fun line =>
    String.intercalate "/" (line.map renderCell))
  return s!"{display}|{renderCell appended}|{(count.map toString).getD "-"}|{finish}|{renderCell current}"
