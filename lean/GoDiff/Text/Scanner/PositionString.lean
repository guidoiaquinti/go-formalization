import GoDiff.Math.Bits.Tuple
import GoLean.Text.Scanner.PositionString

open GoLean.Text.Scanner

def main : IO Unit := runTuple fun row => do
  let line :: column :: filename := row
    | throw (IO.userError "expected line, column and filename bytes")
  let output := positionString (filename.map (fun byte => byte.toNat.toUInt8)) line column
  return String.intercalate "," (output.map (fun byte => toString byte.toNat))
