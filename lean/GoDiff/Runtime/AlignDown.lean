import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.AlignDown

private def observe (width : Nat) (n a : Int) : String :=
  toString (GoLean.Runtime.alignDown (BitVec.ofInt width n) (BitVec.ofInt width a)).toNat

def main : IO Unit := runTuple fun row => do
  match row with
  | [32, n, a] => return observe 32 n a
  | [64, n, a] => return observe 64 n a
  | _ => throw (IO.userError "expected native word width and two operands")
