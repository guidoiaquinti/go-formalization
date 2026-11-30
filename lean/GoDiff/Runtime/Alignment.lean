import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.Alignment

private def observe (width : Nat) (n a : Int) : String :=
  let word := BitVec.ofInt width n
  let alignment := BitVec.ofInt width a
  s!"{(GoLean.Runtime.alignUp word alignment).toNat}|{GoLean.Runtime.isPowerOfTwo alignment}"

def main : IO Unit := runTuple fun row => do
  match row with
  | [32, n, a] => return observe 32 n a
  | [64, n, a] => return observe 64 n a
  | _ => throw (IO.userError "expected word width, input and alignment")
