import GoLean.Math.Big.DecimalConvert
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.DecimalConvert

private def wire (d : Decimal) : String :=
  s!"{d.exponent}:{String.ofList (d.digits.map (fun n => Char.ofNat (48 + n)))}"

def main : IO Unit := runTuple fun row => do
  let width :: mantissa :: shift :: oldExponent :: right :: digits := row
    | throw (IO.userError "expected binary and decimal shift fixture")
  return wire (init width.toNat mantissa.toNat shift) ++ "|" ++
    wire (rsh ⟨digits.map Int.toNat, oldExponent⟩ right.toNat)
