import GoLean.Math.Big.FloatDecimalFormat
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.FloatDecimalFormat

private def wire (bytes : List Nat) : String :=
  String.intercalate "," (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let exponent :: prec :: marker :: prefixLength :: rest := row
    | throw (IO.userError "expected decimal formatting fixture")
  let bytes := rest.map Int.toNat
  let prefixBytes := bytes.take prefixLength.toNat
  let d := bytes.drop prefixLength.toNat
  let number := ⟨d, d.length, exponent⟩
  return wire (fmtE prefixBytes marker.toNat prec number) ++ "|" ++
    wire (fmtF prefixBytes prec number)
