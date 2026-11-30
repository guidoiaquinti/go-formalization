import GoLean.Math.Big.WordExponent
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.WordExponent

def main : IO Unit := runTuple fun row => do
  let [wordBits, x, y, base, exponent, logModulus] := row
    | throw (IO.userError "expected word and windowed exponent fixtures")
  let residue := match expNNWindowed wordBits.toNat base.toNat exponent.toNat logModulus.toNat with
    | .value value => toString value
    | .misuse => "misuse"
    | .emptyBase => "empty base"
  return s!"{expWW x.toNat y.toNat}|{residue}"
