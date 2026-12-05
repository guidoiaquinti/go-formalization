import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.NodeQueuePop

open GoLean.Go.Types.NodeQueuePop

private def trace : Nat → State → List String
  | 0, _ => []
  | n+1, before =>
    let (node, after) := pop before
    let fields := [toString node, toString after.live, toString after.capacity]
    let backing := (List.range after.capacity).map (toString ∘ after.backing)
    let cached := (List.range 3).map (toString ∘ after.cachedIndex)
    String.intercalate "," (fields ++ backing ++ cached) :: trace n after

def main : IO Unit := runTuple fun row => do
  let live :: raw := row | throw (IO.userError "expected queue length and backing slots")
  let before : State := ⟨live.toNat, raw.length, fun k => (raw[k]?.getD 0).toNat, fun k => 30 + Int.ofNat k⟩
  return String.intercalate "/" (trace live.toNat before)
