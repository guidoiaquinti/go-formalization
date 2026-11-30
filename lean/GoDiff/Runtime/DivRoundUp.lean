import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.DivRoundUp

open GoLean.Runtime

private def observe (width : Nat) (n a : Int) : String :=
  match divRoundUp (BitVec.ofInt width n) (BitVec.ofInt width a) with
  | none => "divide-by-zero"
  | some value => toString value

def main : IO Unit := runTuple fun row => do
  match row with
  | [32, n, a] => return observe 32 n a
  | [64, n, a] => return observe 64 n a
  | _ => throw (IO.userError "expected native word width, numerator and divisor")
