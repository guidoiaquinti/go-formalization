import GoLean.Runtime.PageGeometry
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.PageGeometry

def main : IO Unit := runTuple fun row => do
  match row with
  | [offset, address, index] =>
    let o := offset.toNat.toUInt64
    let p := address.toNat.toUInt64
    let i := index.toNat.toUInt64
    return s!"{chunkIndex o p} {chunkBase o i} {chunkPageIndex p} {chunkL1 i} {chunkL2 i} {arenaIndex o p} {arenaBase o i} {arenaL1 i} {arenaL2 i}"
  | _ => throw (IO.userError "invalid page geometry row")
