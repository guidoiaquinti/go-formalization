import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.ContextInstanceHash

open GoLean.Go.Types.ContextInstanceHash
open GoLean.Go.Types.ContextGetID (Context initial getID)

private def partList : Nat → List Int → IO (Descriptor × List Int)
  | 0, raw => pure ([], raw)
  | count + 1, 0 :: size :: raw => do
    let text := String.ofList ((raw.take size.toNat).map fun c => Char.ofNat c.toNat)
    let (tail, rest) ← partList count (raw.drop size.toNat)
    return (.literal text :: tail, rest)
  | count + 1, 1 :: key :: raw => do
    let (tail, rest) ← partList count raw
    return (.reference key.toNat :: tail, rest)
  | _, _ => throw (IO.userError "incomplete descriptor part")

private def descriptor (raw : List Int) : IO (Descriptor × List Int) :=
  match raw with
  | count :: tail => partList count.toNat tail
  | _ => throw (IO.userError "missing descriptor count")

private def argumentList : Nat → List Int → IO (List Descriptor)
  | 0, [] => pure []
  | count + 1, raw => do
    let (head, after) ← descriptor raw
    return head :: (← argumentList count after)
  | _, _ => throw (IO.userError "unexpected argument data")

def main : IO Unit := runTuple fun row => do
  let present :: key :: totalKeys :: seedCount :: raw := row |
    throw (IO.userError "missing instance hash header")
  let seed := (raw.take seedCount.toNat).foldl (fun state id => (getID state id.toNat).2) initial
  let (originParts, tail) ← descriptor (raw.drop seedCount.toNat)
  let count :: payload := tail | throw (IO.userError "missing argument count")
  let args ← argumentList count.toNat payload
  let result := instanceHash (if present == 1 then some seed else none)
    (if key < 0 then none else some ⟨key.toNat, originParts⟩) args
  let (state, outcome) := match result with
    | .error msg => (seed, "!" ++ msg)
    | .ok (state, hash) => (state, hash)
  let values := (List.range totalKeys.toNat).map fun id => (state.ids id).map toString |>.getD "-"
  return s!"{outcome};{state.nextID}:{String.intercalate "," values}"
