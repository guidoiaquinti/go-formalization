import GoDiff.Math.Bits.Tuple
import GoLean.Internal.ABI.DescriptorLayout

open GoLean.Internal.ABI

private def pairText (p : Nat × Nat) : String := s!"{p.1} {p.2}"

def main : IO Unit := runTuple fun row => do
  match row with
  | [0,width] => return pairText (arrayDescriptorSizes width.toNat)
  | [1,width] => return pairText (chanDescriptorSizes width.toNat)
  | [2,width,ni,no] => return pairText (funcDescriptorSizes ⟨width.toNat,false,ni.toNat,no.toNat,[]⟩)
  | [3,width,count,implemented] => return toString (itabSize width.toNat count.toNat (implemented == 1))
  | [4,width] => return toString (itabTypeOff width.toNat)
  | _ => throw (IO.userError "incomplete descriptor layout case")
