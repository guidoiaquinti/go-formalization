import GoDiff.Math.Bits.Tuple
import GoLean.Sync.PoolDequeuePushHead

def main : IO Unit := runTuple fun row => do
  let [head, tail, capacity, occupied, value] := row
    | throw (IO.userError "expected head, tail, capacity, occupancy and value")
  match GoLean.Sync.poolDequeuePushHead head.toNat tail.toNat capacity.toNat
      (occupied == 1) value.toNat with
  | none => return "rejected"
  | some (next, index, stored) => return s!"{next} {index} {stored}"
