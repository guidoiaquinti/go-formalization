import GoLean.Runtime.AddressRange
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.AddressRange

def main : IO Unit := runTuple fun row => do
  match row with
  | [offset, x, y, z] =>
    let a : OffAddr := ⟨x.toNat.toUInt64⟩
    let b : OffAddr := ⟨y.toNat.toUInt64⟩
    let arenaOffset := offset.toNat.toUInt64
    let word := z.toNat.toUInt64
    let r : Range := ⟨a, b⟩
    return s!"{addr (add a word)} {addr (sub a word)} {diff a b} {lessThan arenaOffset a b} {lessEqual arenaOffset a b} {equal a b} {addr a} {size arenaOffset r} {contains arenaOffset r word}"
  | _ => throw (IO.userError "invalid address range row")
