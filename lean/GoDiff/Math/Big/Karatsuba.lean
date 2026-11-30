import GoLean.Math.Big.Karatsuba
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.Karatsuba
open GoLean.Math.Big.NatMul (words pack)

def main : IO Unit := runTuple fun row => do
  let [width,x,n,y,m,productSize,squareSize] := row | throw (IO.userError "expected Karatsuba windows")
  let w := width.toNat
  let a := words w n.toNat x.toNat
  let b := words w m.toNat y.toNat
  let wire := fun (result : Except String (List (BitVec w))) =>
    match result with
    | .error e => "panic:" ++ e
    | .ok v => toString (pack v)
  return wire (karatsuba w productSize.toNat a b) ++ "|" ++ wire (karatsubaSqr w squareSize.toNat a)
