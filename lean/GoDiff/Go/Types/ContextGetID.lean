import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.ContextGetID

open GoLean.Go.Types.ContextGetID

private def run : Context → Context → List Int → IO (List Nat × Context × Context)
  | left, right, [] => pure ([], left, right)
  | left, right, 0 :: key :: raw => do
    let (id, left) := getID left key.toNat
    let (remaining, left, right) ← run left right raw
    return (id :: remaining, left, right)
  | left, right, 1 :: key :: raw => do
    let (id, right) := getID right key.toNat
    let (remaining, left, right) ← run left right raw
    return (id :: remaining, left, right)
  | _, _, _ => throw (IO.userError "incomplete context action")

private def render (context : Context) : String :=
  let ids := (List.range 5).map fun key => context.ids key |>.map toString |>.getD "-"
  s!"{context.nextID}:{String.intercalate "," ids}"

def main : IO Unit := runTuple fun row => do
  let count :: raw := row | throw (IO.userError "missing action count")
  if raw.length != count.toNat * 2 then throw (IO.userError "incorrect action count")
  let (results, left, right) ← run initial initial raw
  return s!"{String.intercalate "," (results.map toString)};{render left};{render right}"
