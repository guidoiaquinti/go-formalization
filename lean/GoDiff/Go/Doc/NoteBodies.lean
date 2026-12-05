import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.NoteBodies

open GoLean.Go.Doc

private def parseBodies : List Int → IO (List (Option (List Nat)))
  | [] => pure []
  | -1 :: rest => (none :: ·) <$> parseBodies rest
  | size :: rest => do
    if size < 0 || rest.length < size.toNat then throw (IO.userError "invalid note body profile")
    let bytes ← (rest.take size.toNat).mapM (wordInput 8)
    let bodies ← parseBodies (rest.drop size.toNat)
    return some (bytes.map BitVec.toNat) :: bodies
  termination_by row => row.length
  decreasing_by all_goals (simp_wf <;> (try simp) <;> omega)

def main : IO Unit := runTuple fun row => do
  let kind :: tail := row | throw (IO.userError "missing slice tag")
  let entries ← parseBodies tail
  match noteBodies (if kind == 0 then none else some entries) with
  | .error () => return "panic"
  | .ok none => return "nil"
  | .ok (some bodies) => return String.intercalate "|" (bodies.map fun bytes =>
    toString bytes.length ++ ":" ++ String.intercalate "," (bytes.map toString))
