import GoLean.Index.Suffixarray.IndexRead
import GoDiff.Math.Bits.Tuple

open GoLean.Index.Suffixarray

def main : IO Unit := runTuple fun row => do
  let capacity :: threshold :: profile :: raw := row |
    throw (IO.userError "expected capacity, width threshold, width profile and serialized index")
  let width := if profile == 0 then .empty else if profile == 1 then .narrow else .wide
  let input ← raw.mapM (wordInput 8)
  match indexRead capacity.toNat threshold.toNat width input with
  | none => throw (IO.userError "incomplete index in canonical fixture")
  | some result =>
    let width : Nat := match result.width with
      | .empty => 0
      | .narrow => 1
      | .wide => 2
    let reuse : Nat := if result.reused then 1 else 0
    let data := String.intercalate "," (result.data.map (toString ∘ BitVec.toNat))
    let offsets := String.intercalate "," (result.offsets.map toString)
    return s!"{reuse}/{width}/{result.unread}/{data}/{offsets}"
