import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.NodeQueueSwap

open GoLean.Go.Types.NodeQueueSwap

def main : IO Unit := runTuple fun row => do
  let i :: j :: raw := row | throw (IO.userError "expected two indices and node identities")
  let before : State := ⟨fun k => (raw[k]?.getD 0).toNat, fun k => 30 + k⟩
  let after := swap before i.toNat j.toNat
  let slots := (List.range raw.length).map (toString ∘ after.slot)
  let indices := (List.range 3).map (toString ∘ after.index)
  return String.intercalate "," slots ++ ":" ++ String.intercalate "," indices
