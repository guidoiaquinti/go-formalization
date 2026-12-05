import GoDiff.Math.Bits.Tuple
import GoLean.Text.Scanner.ScanNumber

open GoLean.Text.Scanner

def main : IO Unit := runTuple fun row => do
  let dot :: floats :: first :: rest := row | throw (IO.userError "expected scanner number")
  let (isFloat,next) := scanNumber ⟨first,rest,0,0,[]⟩ (dot == 1) (floats == 1)
  let more := next.input.map (fun x => if x == -3 then 65533 else x)
  return s!"{isFloat}|{next.cached}|{String.intercalate "," (next.errorLog.map toString)}|{String.intercalate "," (more.map toString)}"
