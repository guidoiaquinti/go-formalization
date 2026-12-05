import GoDiff.Math.Bits.Tuple
import GoLean.Text.Tabwriter.Dump

open GoLean.Text.Tabwriter

def main : IO Unit := runTuple fun row => do
  let _ :: row := row | throw (IO.userError "expected dump profile")
  let shape := row.takeWhile (· != -2)
  let buffer := (row.drop (shape.length + 1)).map Int.toNat
  let lines := (shape.foldl (fun (complete, current) size =>
    if size == -1 then (current.reverse :: complete, [])
    else (complete, size.toNat :: current)) ([], [])).1.reverse
  return String.intercalate "," ((dump buffer lines).map toString)
