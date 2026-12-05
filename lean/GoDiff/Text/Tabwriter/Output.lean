import GoDiff.Math.Bits.Tuple
import GoLean.Text.Tabwriter.Output

open GoLean.Text.Tabwriter

def main : IO Unit := runTuple fun row => do
  let op :: mode :: failAt :: value :: width :: text :: cell :: tabs :: data := row
    | throw (IO.userError "expected operation profile")
  let bytes := data.map Int.toNat
  let (code, writes) :=
    if op = 0 then (write0 mode.toNat, [bytes])
    else if op = 1 then writeN bytes value mode.toNat failAt.toNat
    else writePadding value.toNat width.toNat text.toNat cell.toNat (tabs != 0) mode.toNat failAt.toNat
  let rendered := writes.map fun part => String.intercalate "," (part.map toString)
  return s!"{code}|{writes.length}|{String.intercalate ";" rendered}"
