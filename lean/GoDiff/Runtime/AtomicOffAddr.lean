import GoLean.Runtime.AtomicOffAddr
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.AtomicOffAddr

def main : IO Unit := runTuple fun row => do
  match row with
  | [offset, old, delta, expectedDelta] =>
    let o := offset.toNat.toUInt64
    let raw := old.toNat.toUInt64
    let a := o + delta.toNat.toUInt64
    let expected := o + expectedDelta.toNat.toUInt64
    let (loaded, marked) := load o raw
    return s!"{clear raw} {storeMin o raw a} {storeUnmark o raw expected a} {storeMarked o a} {loaded} {marked}"
  | _ => throw (IO.userError "invalid atomic offset address fixture")
