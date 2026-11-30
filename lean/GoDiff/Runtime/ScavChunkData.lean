import GoLean.Runtime.ScavChunkData
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.ScavChunkData

private def fields (d : Chunk) : String := s!"{d.inUse}:{d.lastInUse}:{d.generation}:{d.flags}"

def main : IO Unit := runTuple fun row => do
  match row with
  | [0, raw, a, b, g, flags, current, force, more, less] =>
    let w := raw.toNat.toUInt64
    let d : Chunk := ⟨a.toNat.toUInt64, b.toNat.toUInt64, g.toNat.toUInt64, flags.toNat.toUInt64⟩
    let now := current.toNat.toUInt64
    let result := fun r : Option Chunk => (r.map fields).getD "fatal"
    return s!"{pack d}|{fields (unpack w)}|{fields (load w)}|{store d}|{isEmpty d.flags}|{setEmpty d.flags}|{setNonEmpty d.flags}|{shouldScavenge d now (force != 0)}|{result (alloc d more.toNat.toUInt64 now)}|{result (free d less.toNat.toUInt64 now)}"
  | [1] => return if (alloc ⟨512,0,0,0⟩ 1 0).isNone then "too many pages allocated in chunk?" else "returned"
  | [2] => return if (free ⟨0,0,0,0⟩ 1 0).isNone then "allocated pages below zero?" else "returned"
  | _ => throw (IO.userError "invalid scavenger chunk state fixture")
