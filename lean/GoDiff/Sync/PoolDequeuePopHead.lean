import GoDiff.Math.Bits.Tuple
import GoLean.Sync.PoolDequeuePopHead

def main : IO Unit := runTuple fun row => do
  let [head, tail, capacity, stored] := row
    | throw (IO.userError "expected head, tail, capacity and stored value")
  let render : Option (Nat × Nat × Nat) → String
    | none => "empty"
    | some (next, index, value) => s!"{next} {index} {value}"
  let headResult := GoLean.Sync.poolDequeuePopHead head.toNat tail.toNat capacity.toNat stored.toNat
  let tailResult := GoLean.Sync.poolDequeuePopTail head.toNat tail.toNat capacity.toNat stored.toNat
  return s!"{render headResult} | {render tailResult}"
