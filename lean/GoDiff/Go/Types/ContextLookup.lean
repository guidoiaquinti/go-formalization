import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.ContextLookup

open GoLean.Go.Types.ContextLookup

private def decode : Nat → List Int → IO (List (Nat × Entry))
  | _, [] => pure []
  | fuel + 1, hash :: origin :: id :: size :: rest => do
    let tail ← decode fuel (rest.drop size.toNat)
    return (hash.toNat, ⟨origin.toNat, (rest.take size.toNat).map Int.toNat, id.toNat⟩) :: tail
  | _, _ => throw (IO.userError "incomplete entry")

def main : IO Unit := runTuple fun row => do
  let hash :: origin :: size :: raw := row |
    throw (IO.userError "missing lookup key")
  let remaining := raw.drop size.toNat
  let entries ← decode remaining.length remaining
  let buckets : Buckets := fun h =>
    (entries.filter fun entry => entry.1 == h).map Prod.snd
  let result := lookup buckets hash.toNat origin.toNat ((raw.take size.toNat).map Int.toNat)
  return result.map toString |>.getD "nil"
