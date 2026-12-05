import GoDiff.Math.Bits.Tuple
import GoLean.Text.Scanner.PositionIsValid

open GoLean.Text.Scanner

def main : IO Unit := runTuple fun row => do
  let [present, line] := row | throw (IO.userError "expected receiver presence and line")
  match positionIsValid (if present == 0 then none else some line) with
  | none => return "panic"
  | some result => return toString result
