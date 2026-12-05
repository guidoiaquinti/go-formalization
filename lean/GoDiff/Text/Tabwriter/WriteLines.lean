import GoDiff.Math.Bits.Tuple
import GoLean.Text.Tabwriter.WriteLines

open GoLean.Text.Tabwriter

private def parseCells : List Int → List LineCell
  | size :: width :: rest => ⟨size.toNat, width.toNat⟩ :: parseCells rest
  | _ => []

def main : IO Unit := runTuple fun row => do
  let align :: indent :: debug :: pad :: tabWidth :: currentSize :: pos :: start :: stop ::
      widthCount :: rest := row | throw (IO.userError "expected writer state and line range")
  let config := LineConfig.mk (align != 0) (indent != 0) (debug != 0) pad.toNat tabWidth.toNat
    ((rest.take widthCount.toNat).map Int.toNat)
  let rest := rest.drop widthCount.toNat
  let shape := rest.takeWhile (· != -2)
  let buffer := (rest.drop (shape.length + 1)).map Int.toNat
  let lines := (shape.foldl (fun (complete, current) n =>
    if n == -1 then (parseCells current.reverse :: complete, [])
    else (complete, n :: current)) ([], [])).1.reverse
  let (endPos, calls) := writeLines config buffer lines currentSize.toNat pos.toNat start.toNat stop.toNat
  let rendered := calls.map fun part => String.intercalate "," (part.map toString)
  return s!"{endPos}|{calls.length}|{String.intercalate ";" rendered}"
