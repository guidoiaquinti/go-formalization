import GoDiff.Math.Bits.Tuple
import GoLean.Text.Tabwriter.Format

open GoLean.Text.Tabwriter

private def parseCells : List Int → List FormatCell
  | size :: width :: hard :: rest => ⟨⟨size.toNat, width.toNat⟩, hard != 0⟩ :: parseCells rest
  | _ => []

def main : IO Unit := runTuple fun row => do
  let align :: indent :: debug :: pad :: tabWidth :: currentSize :: pos :: start :: stop ::
      minimum :: padding :: discard :: widthCount :: rest := row | throw (IO.userError "expected writer state and format range")
  let output := LineConfig.mk (align != 0) (indent != 0) (debug != 0) pad.toNat tabWidth.toNat
    ((rest.take widthCount.toNat).map Int.toNat)
  let config := FormatConfig.mk output minimum.toNat padding.toNat (discard != 0)
  let rest := rest.drop widthCount.toNat
  let shape := rest.takeWhile (· != -2)
  let buffer := (rest.drop (shape.length + 1)).map Int.toNat
  let lines := (shape.foldl (fun (complete, current) n =>
    if n == -1 then (parseCells current.reverse :: complete, [])
    else (complete, n :: current)) ([], [])).1.reverse
  let (endPos, calls) := format config buffer lines currentSize.toNat pos.toNat start.toNat stop.toNat
  let rendered := calls.map fun part => String.intercalate "," (part.map toString)
  return s!"{endPos}|{calls.length}|{String.intercalate ";" rendered}"
