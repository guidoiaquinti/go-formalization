import GoDiff.Math.Bits.Tuple
import GoLean.Internal.ABI.BoundsLayout

open GoLean.Internal.ABI

private def bit (b : Bool) : Nat := if b then 1 else 0

def main : IO Unit := runTuple fun row => do
  match row with
  | [0,width] => return toString (commonSize width.toNat)
  | [1,code,signed,xReg,yReg,x,y] =>
    return match boundsEncode ⟨code.toNat,signed != 0,xReg != 0,yReg != 0,x,y⟩ with
      | .ok encoded => toString encoded
      | .error panicText => panicText
  | [2,encoded] =>
    return match boundsDecode encoded.toNat with
      | .ok b => s!"{b.code} {bit b.signed} {bit b.xIsReg} {bit b.yIsReg} {b.xVal} {b.yVal}"
      | .error panicText => panicText
  | _ => throw (IO.userError "incomplete ABI case")
