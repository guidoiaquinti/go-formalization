import GoLean.Math.Big.Mantissa
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.Mantissa

def main : IO Unit := runTuple fun row => do
  let [w,n,x,b] := row | throw (IO.userError "expected mantissa words and accuracy sign")
  let width := w.toNat
  let length := n.toNat
  let (normalized,shift) := if length == 0 then (0,0) else fnorm width length x.toNat
  return s!"{normalized}:{shift}:{msb32 width length normalized}:{msb64 width length normalized}:{makeAcc (b != 0)}"
