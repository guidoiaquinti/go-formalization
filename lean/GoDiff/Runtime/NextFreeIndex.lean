import GoLean.Runtime.NextFreeIndex
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.NextFreeIndex

def main : IO Unit := runTuple fun row => do
  let first :: limit :: cache :: contents := row
    | throw (IO.userError "invalid next-free-index fixture")
  let bytes := contents.toArray.map (fun b => b.toNat.toUInt8)
  match nextFreeIndex (fun i => bytes[i]?.getD 0) first.toNat.toUInt16 limit.toNat.toUInt16 cache.toNat.toUInt64 with
  | .returned value index cache => return s!"{value} {index} {cache}"
  | .fatal => return "fatal error: s.freeindex > s.nelems"
  | .exhausted => throw (IO.userError "allocation cache model exhausted")
