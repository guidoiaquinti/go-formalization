import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.ContextUpdate

open GoLean.Go.Types.ContextUpdate

private def decode : Nat → List Int → IO (List (Nat × Entry))
  | _, [] => pure []
  | fuel + 1, hash :: origin :: id :: typeClass :: size :: rest => do
    let tail ← decode fuel (rest.drop size.toNat)
    return (hash.toNat, ⟨origin.toNat, (rest.take size.toNat).map Int.toNat, ⟨id.toNat, typeClass.toNat⟩⟩) :: tail
  | _, _ => throw (IO.userError "incomplete entry")

private def encode (entry : Entry) : String :=
  let args := String.intercalate "." (entry.args.map toString)
  s!"{entry.origin},{entry.instanceType.identity},{entry.instanceType.typeClass},{args}"

def main : IO Unit := runTuple fun row => do
  let hash :: id :: typeClass :: origin :: size :: raw := row |
    throw (IO.userError "missing update key")
  let remaining := raw.drop size.toNat
  let entries ← decode remaining.length remaining
  let buckets : Buckets := fun h =>
    (entries.filter fun entry => entry.1 == h).map Prod.snd
  let candidate := if id < 0 then none else
    some ⟨origin.toNat, (raw.take size.toNat).map Int.toNat, ⟨id.toNat, typeClass.toNat⟩⟩
  let (updated, result) := update buckets hash.toNat candidate
  let outcome := match result with
    | .error () => "panic"
    | .ok identity => toString identity
  let renderBucket := fun h => String.intercalate ";" ((updated h).map encode)
  return s!"{outcome}:{renderBucket 0}:{renderBucket 1}"
