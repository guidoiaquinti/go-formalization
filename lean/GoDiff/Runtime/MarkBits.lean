import GoLean.Runtime.MarkBits
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.MarkBits

def main : IO Unit := runTuple fun row => do
  match row with
  | [byte, mask, index] =>
    let b := byte.toNat.toUInt8
    let m := mask.toNat.toUInt8
    let cursor := advance ⟨0, m, index.toNat.toUInt64⟩
    return s!"{isMarked b m} {setMarked b m} {setMarkedNonAtomic b m} {clearMarked b m} {cursor.offset} {cursor.mask} {cursor.index}"
  | _ => throw (IO.userError "invalid mark bits fixture")
